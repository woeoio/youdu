package main

import (
	"fmt"
	"os"

	"github.com/woeoio/youdu"
)

// 安全示例：只在显式提供环境变量时查询根部门列表，不执行任何写操作。
// 运行：
//
//	set YOUDU_SERVER=https://youdu.example.com:7443
//	set YOUDU_BUIN=12345
//	set YOUDU_APP_ID=yourAppId
//	set YOUDU_AES_KEY=yourEncodedAesKey
//	go run ./cmd
func main() {
	server := os.Getenv("YOUDU_SERVER")
	buin := os.Getenv("YOUDU_BUIN")
	appID := os.Getenv("YOUDU_APP_ID")
	aesKey := os.Getenv("YOUDU_AES_KEY")
	if server == "" || buin == "" || appID == "" || aesKey == "" {
		fmt.Println("请先设置环境变量 YOUDU_SERVER / YOUDU_BUIN / YOUDU_APP_ID / YOUDU_AES_KEY 后再运行。")
		fmt.Println("示例只做只读查询（获取根部门列表），不会修改任何数据。")
		return
	}
	var buinInt int
	if _, err := fmt.Sscanf(buin, "%d", &buinInt); err != nil {
		fmt.Println("YOUDU_BUIN 必须是整数:", err)
		os.Exit(1)
	}
	org := youdu.Org{
		Server:        server,
		Buin:          buinInt,
		AppId:         appID,
		EncodedAesKey: aesKey,
	}
	list, err := org.DepartmentListGet(0)
	if err != nil {
		fmt.Println("查询部门列表失败:", err)
		os.Exit(1)
	}
	fmt.Printf("根部门及子部门数量: %d\n", len(list.DeptList))
}
