// 示例：使用统一 Client 发送应用消息（文本），支持按接收者自动分批。
//
// 运行前设置环境变量：
//
//	YOUDU_SERVER   有度服务器地址，例如 https://youdu.example.com:7080
//	YOUDU_BUIN     企业号
//	YOUDU_APP_ID   应用 AppId
//	YOUDU_AES_KEY  应用 EncodingAESKey
//	YOUDU_TO_USER  接收者账号（多个用英文逗号分隔），默认 demo-user
package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/woeoio/youdu"
)

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func main() {
	buin, err := strconv.Atoi(env("YOUDU_BUIN", "0"))
	if err != nil {
		log.Fatalf("YOUDU_BUIN 不是有效数字: %v", err)
	}
	cfg := youdu.Config{
		Server:        env("YOUDU_SERVER", ""),
		Buin:          buin,
		AppId:         env("YOUDU_APP_ID", ""),
		EncodedAesKey: env("YOUDU_AES_KEY", ""),
	}
	client, err := youdu.NewClient(cfg)
	if err != nil {
		log.Fatalf("配置无效（请设置 YOUDU_SERVER/YOUDU_BUIN/YOUDU_APP_ID/YOUDU_AES_KEY）: %v", err)
	}
	defer client.Close()

	toUsers := strings.Split(env("YOUDU_TO_USER", "demo-user"), ",")
	receiver := youdu.Receiver{Users: toUsers}
	if err := client.AppMsg().SendTextMsgTo(receiver, "来自 youdu SDK 示例的问候"); err != nil {
		log.Fatalf("发送文本消息失败: %v", err)
	}
	fmt.Println("发送文本消息成功")
}
