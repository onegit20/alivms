# alivms

阿里云语音服务，文本转语音，拔打指定电话接口

## 使用方法

构建，我的环境vscode，默认终端是powershell，如果是linux一样，设置以下三个环境变量再build

```
$env:CGO_ENABLED=0
$env:GOOS="linux"
$env:GOARCH="amd64"
go build .
```

linux上运行，变量PORT可设置端口，默认8080端口，第一次运行会在当前目录生成与程序文件名相同 + `.log`的日志文件

```
ALIBABA_CLOUD_ACCESS_KEY_ID=123456 ALIBABA_CLOUD_ACCESS_KEY_SECRET=123456789 nohup ./alivms &
```

或添加到服务运行

sudo vi /etc/systemd/system/alivms.service

```
[Unit]
Description=alivms service
After=network.target

[Service]
Type=simple
Restart=always
Environment="ALIBABA_CLOUD_ACCESS_KEY_ID=123456"
Environment="ALIBABA_CLOUD_ACCESS_KEY_SECRET=123456789"
WorkingDirectory=/home/user/ali
ExecStart=/home/user/ali/alivms
ExecStop=/bin/kill -s QUIT "$MAINPID"
RestartSec=10s
User=user
Group=user

[Install]
WantedBy=multi-user.target
```

```
sudo systemctl daemon-reload
sudo systemctl start alivms
sudo systemctl enable alivms
```

接口地址如下

```
IP:8080/call/tts
```

调用接口

* `called_show_number` 专属模式可以传入来电号码，公共模式不用传，系统会在公共号码池随机分配来电号码
* `called_number` 被叫号码
* `tts_cdoe` 文本转语音模板，在语音控制台设置
* `tts_param` 模板中的参数变量`info`，是自定义设置，你也可设置成其它的key
* `out_id` 没设置回调地址，可以不传

```
curl 'IP:8080/call/tts' \
--header 'Content-Type: application/json' \
--data '{
    "called_show_number": "02112345678",
    "called_number": "13812345678",
    "tts_code": "TTS_123456789",
    "tts_param": "{\"info\": \"告警信息\"}"
}'
```

[阿里云文档](https://help.aliyun.com/zh/vms/developer-reference/api-dyvmsapi-2017-05-25-singlecallbytts?spm=a2c4g.11186623.0.0.396c77cfHA6Eo9)
