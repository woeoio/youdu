// 示例：有度回调服务（应用消息回调 / 会话消息回调 / 短信 / 第三方认证 / 全量覆盖通知）。
//
// 运行前设置环境变量：
//
//	YOUDU_SERVER          有度服务器地址（可选，回调本身不需要主动调用接口）
//	YOUDU_BUIN            企业号（可选，设置后校验回调 toBuin）
//	YOUDU_APP_ID          应用 AppId
//	YOUDU_AES_KEY         应用 EncodingAESKey
//	YOUDU_CALLBACK_TOKEN  管理后台配置回调时生成的签名 token
//	YOUDU_CALLBACK_ADDR   监听地址，默认 :8080
package main

import (
	"fmt"
	"log"
	"net/http"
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
	buin, _ := strconv.Atoi(env("YOUDU_BUIN", "0"))
	handler, err := youdu.NewCallbackHandler(youdu.CallbackConfig{
		Token:         env("YOUDU_CALLBACK_TOKEN", ""),
		EncodedAesKey: env("YOUDU_AES_KEY", ""),
		AppId:         env("YOUDU_APP_ID", ""),
		Buin:          buin,
	})
	if err != nil {
		log.Fatalf("回调配置无效（请设置 YOUDU_APP_ID/YOUDU_AES_KEY/YOUDU_CALLBACK_TOKEN）: %v", err)
	}

	handler.OnMessage(func(msg *youdu.CallbackMessage) *youdu.CallbackReply {
		switch msg.MsgType {
		case youdu.CallbackMsgTypeText:
			fmt.Printf("[应用文本] %s: %s (packageId=%s)\n", msg.FromUser, msg.Text.Content, msg.PackageId)
			// 应用消息可在此调用 client.AppMsg().SendTextMsgTo 回复用户
			return youdu.OKReply()

		case youdu.CallbackMsgTypeImage:
			fmt.Printf("[应用图片] %s: media_id=%s\n", msg.FromUser, msg.Image.MediaId)
			// 可通过 client.Media().Download(msg.Image.MediaId) 下载解密后的图片
			return youdu.OKReply()

		case youdu.CallbackMsgTypeSms:
			fmt.Printf("[短信] %s: %s -> %v\n", msg.FromUser, msg.Sms.Content, msg.Sms.Mobiles)
			// 实际业务中把短信发给短信平台后，将成功/失败号码分别放进 success/fail 回写
			return youdu.SmsReply(msg.Sms.Mobiles, nil)

		case youdu.CallbackMsgTypeAuth:
			// 第三方认证：校验账号密码（此处仅演示），返回 0 成功 / 300002 认证失败 / 300001 账号不存在 / -1 内部错误
			if msg.Passwd == "your-password" {
				return youdu.OKReply()
			}
			return youdu.NewReply(youdu.ErrCodeAccountAuthFailed, "用户名或密码错误")

		case youdu.CallbackMsgTypeEvent:
			if msg.Event != nil && msg.Event.Type == youdu.CallbackEventOrgReplaceAll {
				fmt.Printf("[全量覆盖完成] jobId=%s errcode=%d %s\n", msg.Event.JobId, msg.Event.ErrCode, msg.Event.ErrMsg)
			}
			// Handler 会自动在应答中回写明文 packageId，表示已成功接收
			return youdu.OKReply()

		case youdu.CallbackMsgTypeSessionCreate:
			fmt.Printf("[创建会话] %s 创建了 %s: %v\n", msg.FromUser, msg.SessionCreate.Title, msg.SessionCreate.Member)
			return youdu.OKReply()

		case youdu.CallbackMsgTypeSessionUpdate:
			fmt.Printf("[修改会话] %s 修改了会话 %s\n", msg.FromUser, msg.SessionId)
			return youdu.OKReply()

		case youdu.CallbackMsgTypeComplex:
			if msg.Complex != nil && msg.Complex.Image != nil {
				fmt.Printf("[会话图片] %s: image_id=%s\n", msg.FromUser, msg.Complex.Image.ImageId)
			} else if msg.Complex != nil {
				fmt.Printf("[会话混合消息] %s: %d 个片段\n", msg.FromUser, len(msg.Complex.Items))
			}
			return youdu.OKReply()

		default:
			fmt.Printf("[未处理类型] msgType=%s raw=%s\n", msg.MsgType, string(msg.Raw))
			return youdu.OKReply()
		}
	})

	addr := env("YOUDU_CALLBACK_ADDR", ":8080")
	fmt.Println("回调服务监听", addr, "（如 /youdu/callback，可由反向代理转发）")
	server := &http.Server{Addr: addr, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.Handle(w, r)
	})}
	log.Fatal(server.ListenAndServe())
}
