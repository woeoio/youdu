// 示例：单点登录（反向登录链接 + identify 获取用户信息）。
//
// 环境变量：
//
//	YOUDU_SERVER       有度服务器地址
//	YOUDU_BUIN         企业号
//	YOUDU_APP_ID       应用 AppId
//	YOUDU_AES_KEY      应用 EncodingAESKey
//	YOUDU_SSO_SECRET   有度管理后台配置的 SSO 密钥
//
// 用法：
//
//	go run ./examples/sso login <账号>       生成反向登录链接
//	go run ./examples/sso identify <token>   identify token 换取用户信息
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
	buin, _ := strconv.Atoi(env("YOUDU_BUIN", "0"))
	client, err := youdu.NewClient(youdu.Config{
		Server:        env("YOUDU_SERVER", ""),
		Buin:          buin,
		AppId:         env("YOUDU_APP_ID", ""),
		EncodedAesKey: env("YOUDU_AES_KEY", ""),
		Secret:        env("YOUDU_SSO_SECRET", ""),
	})
	if err != nil {
		log.Fatalf("配置无效（请设置 YOUDU_SERVER/YOUDU_BUIN/YOUDU_APP_ID/YOUDU_AES_KEY/YOUDU_SSO_SECRET）: %v", err)
	}
	defer client.Close()

	if len(os.Args) < 3 {
		log.Fatalf("用法: %s login <账号> | identify <token>", os.Args[0])
	}
	switch os.Args[1] {
	case "login":
		link, err := client.SSO().GetLoginLink(os.Args[2])
		if err != nil {
			log.Fatalf("生成登录链接失败: %v", err)
		}
		fmt.Println(link)
	case "identify":
		info, err := client.SSO().GetUserInfoByToken(os.Args[2])
		if err != nil {
			log.Fatalf("获取用户信息失败: %v", err)
		}
		fmt.Printf("账号: %s 姓名: %s 手机: %s 邮箱: %s\n", info.Account, info.ChsName, info.Mobile, info.Email)
	default:
		log.Fatalf("未知命令 %q，支持 login / identify", os.Args[1])
	}
}
