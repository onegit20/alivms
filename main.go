package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	dyvmsapi20170525 "github.com/alibabacloud-go/dyvmsapi-20170525/v5/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	credential "github.com/aliyun/credentials-go/credentials"
	"github.com/gin-gonic/gin"
)

type callRequest struct {
	CalledShowNumber string `json:"called_show_number"`
	CalledNumber     string `json:"called_number" binding:"required"`
	TtsCode          string `json:"tts_code" binding:"required"`
	TtsParam         string `json:"tts_param" binding:"required"`
	OutId            string `json:"out_id"`
}

var logger *log.Logger

func InitLogger() {
	name := filepath.Base(os.Args[0])
	f, err := os.OpenFile(name+".log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		panic(fmt.Sprintf("Failed to open log file: %v", err))
	}
	gin.DefaultWriter = io.MultiWriter(f)
	gin.DefaultErrorWriter = io.MultiWriter(f, os.Stderr)

	logger = log.New(io.MultiWriter(f), "[SDK] ", log.LstdFlags)
}

func CreateClient() (*dyvmsapi20170525.Client, error) {
	akConfig := new(credential.Config).
		SetType("access_key").
		SetAccessKeyId(os.Getenv("ALIBABA_CLOUD_ACCESS_KEY_ID")).
		SetAccessKeySecret(os.Getenv("ALIBABA_CLOUD_ACCESS_KEY_SECRET"))
	credential, err := credential.NewCredential(akConfig)
	if err != nil {
		return nil, err
	}

	clientConfig := &openapi.Config{
		Credential: credential,
		Endpoint:   tea.String("dyvmsapi.aliyuncs.com"),
	}

	return dyvmsapi20170525.NewClient(clientConfig)
}

func Call(req callRequest) (res interface{}, _err error) {
	client, err := CreateClient()
	if err != nil {
		return nil, err
	}

	singleCallByTtsRequest := &dyvmsapi20170525.SingleCallByTtsRequest{
		CalledShowNumber: tea.String(req.CalledShowNumber),
		CalledNumber:     tea.String(req.CalledNumber),
		TtsCode:          tea.String(req.TtsCode),
		TtsParam:         tea.String(req.TtsParam),
		OutId:            tea.String(req.OutId),
	}
	runtime := &util.RuntimeOptions{}
	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()
		result, err := client.SingleCallByTtsWithOptions(singleCallByTtsRequest, runtime)
		if err != nil {
			return err
		}

		logger.Println(tea.StringValue(util.ToJSONString(result)))
		res = result

		return nil
	}()

	if tryErr != nil {
		var error = &tea.SDKError{}
		if _t, ok := tryErr.(*tea.SDKError); ok {
			error = _t
		} else {
			error.Message = tea.String(tryErr.Error())
		}
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		// 错误 message
		logger.Println(tea.StringValue(error.Message))
		// 诊断地址
		var data interface{}
		d := json.NewDecoder(strings.NewReader(tea.StringValue(error.Data)))
		d.Decode(&data)
		if m, ok := data.(map[string]interface{}); ok {
			recommend, _ := m["Recommend"]
			logger.Println(recommend)
		}
		_, err = util.AssertAsString(error.Message)
		if err != nil {
			return nil, err
		}
	}
	return res, nil
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	InitLogger()

	router := gin.Default()
	router.POST("/call/tts", func(c *gin.Context) {
		var req callRequest
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		logger.Println(req)
		if res, err := Call(req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		} else {
			c.JSON(http.StatusOK, res)
		}
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	router.Run(":" + port)
}
