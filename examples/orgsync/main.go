// 示例：组织架构同步高阶封装。
//
// 默认只拉取当前组织快照并打印数量；设置 YOUDU_ORG_DESIRED_JSON 指向期望快照 JSON 文件后
// 会计算差异并同步，默认 DryRun 只输出差异，设置 YOUDU_ORG_DRY_RUN=0 才会真正写入。
//
// 环境变量：YOUDU_SERVER / YOUDU_BUIN / YOUDU_APP_ID / YOUDU_AES_KEY，
// 可选 YOUDU_ORG_DESIRED_JSON、YOUDU_ORG_DRY_RUN、YOUDU_ORG_CONCURRENCY。
package main

import (
	"context"
	"encoding/json"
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
	concurrency, _ := strconv.Atoi(env("YOUDU_ORG_CONCURRENCY", "4"))
	client, err := youdu.NewClient(youdu.Config{
		Server:        env("YOUDU_SERVER", ""),
		Buin:          buin,
		AppId:         env("YOUDU_APP_ID", ""),
		EncodedAesKey: env("YOUDU_AES_KEY", ""),
	})
	if err != nil {
		log.Fatalf("配置无效（请设置 YOUDU_SERVER/YOUDU_BUIN/YOUDU_APP_ID/YOUDU_AES_KEY）: %v", err)
	}
	defer client.Close()

	opts := youdu.OrgSyncOptions{
		Concurrency: concurrency,
		OnProgress: func(p youdu.OrgSyncProgress) {
			fmt.Printf("[进度] %-12s %d/%d\n", p.Phase, p.Done, p.Total)
		},
	}
	ctx := context.Background()
	desiredPath := env("YOUDU_ORG_DESIRED_JSON", "")
	if desiredPath == "" {
		snap, err := youdu.FetchOrgSnapshot(ctx, client.Org(), opts)
		if err != nil {
			log.Fatalf("拉取组织快照失败: %v", err)
		}
		fmt.Printf("当前部门 %d 个，用户 %d 个\n", len(snap.Depts), len(snap.Users))
		return
	}

	raw, err := os.ReadFile(desiredPath)
	if err != nil {
		log.Fatalf("读取期望快照失败: %v", err)
	}
	var desired youdu.OrgSnapshot
	if err := json.Unmarshal(raw, &desired); err != nil {
		log.Fatalf("解析期望快照失败: %v", err)
	}
	opts.DryRun = env("YOUDU_ORG_DRY_RUN", "1") != "0"
	diff, err := youdu.SyncOrg(ctx, client.Org(), &desired, opts)
	if diff != nil {
		fmt.Println("差异:", diff.Summary())
	}
	if err != nil {
		log.Fatalf("组织同步失败: %v", err)
	}
	if opts.DryRun {
		fmt.Println("当前为 DryRun 模式，未写入任何数据（设置 YOUDU_ORG_DRY_RUN=0 执行写入）")
	} else {
		fmt.Println("组织同步完成")
	}
}
