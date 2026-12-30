package youdu

import (
	"fmt"
	"os"
	"strconv"
	"testing"
)

// TestGroupManagement 是对真实有度服务器的集成测试，默认跳过；
// 仅当设置 YOUDU_TEST_SERVER、YOUDU_TEST_BUIN、YOUDU_TEST_APP_ID、YOUDU_TEST_AES_KEY 时运行。
// 注意：该测试会创建并删除测试群，请勿指向生产环境。
func TestGroupManagement(t *testing.T) {
	server := os.Getenv("YOUDU_TEST_SERVER")
	appID := os.Getenv("YOUDU_TEST_APP_ID")
	aesKey := os.Getenv("YOUDU_TEST_AES_KEY")
	buinStr := os.Getenv("YOUDU_TEST_BUIN")
	if server == "" || buinStr == "" || appID == "" || aesKey == "" {
		t.Skip("未设置 YOUDU_TEST_* 环境变量，跳过真实服务器集成测试")
	}
	buin, err := strconv.Atoi(buinStr)
	if err != nil {
		t.Fatalf("YOUDU_TEST_BUIN 不是整数: %v", err)
	}

	org := Org{
		Buin:          buin,
		Server:        server,
		AppId:         appID,
		EncodedAesKey: aesKey,
	}

	groupId, err := org.GroupCreate("sdk-test-group")
	if err != nil {
		t.Fatalf("创建群失败: %v", err)
	}
	defer func() { _ = org.GroupDelete(groupId) }()
	fmt.Printf("创建群成功，群ID: %s\n", groupId)

	groupInfo, err := org.GroupInfoGet(groupId)
	if err != nil {
		t.Fatalf("获取群信息失败: %v", err)
	}
	fmt.Printf("群信息: %+v\n", groupInfo)

	if err := org.GroupUpdate(groupId, "sdk-test-group-renamed"); err != nil {
		t.Fatalf("修改群名称失败: %v", err)
	}
	if err := org.GroupUpdate(groupId, "sdk-test-group"); err != nil {
		t.Fatalf("恢复群名称失败: %v", err)
	}

	userList := []string{"test2", "test3"}
	if err := org.GroupAddMember(groupId, userList); err != nil {
		t.Fatalf("添加群成员失败: %v", err)
	}
	if _, err := org.GroupIsMember(groupId, "test2"); err != nil {
		t.Fatalf("查询群成员失败: %v", err)
	}
	if _, err := org.GroupListGet(""); err != nil {
		t.Fatalf("获取群列表失败: %v", err)
	}
	if err := org.GroupDelMember(groupId, userList); err != nil {
		t.Fatalf("删除群成员失败: %v", err)
	}
}
