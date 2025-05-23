package youdu

import (
	"fmt"
	"testing"
)

func TestGroupManagement(t *testing.T) {
	// 初始化Org实例
	org := Org{
		Buin:          16119803,
		Server:        "https://192.168.2.40:7443",
		AppId:         "sysOrgAssistant",
		EncodedAesKey: "+OdFq9XE88dqowIXmKWj7sebL9LxHCRPhHnO8GPo/jo=",
	}

	// 测试创建群
	groupName := "测试群"
	groupId, err := org.GroupCreate(groupName)
	if err != nil {
		t.Fatalf("创建群失败: %v", err)
	}
	fmt.Printf("创建群成功，群ID: %s\n", groupId)

	// 测试获取群信息
	groupInfo, err := org.GroupInfoGet(groupId)
	if err != nil {
		t.Fatalf("获取群信息失败: %v", err)
	}
	fmt.Printf("群信息: %+v\n", groupInfo)

	// 测试修改群名称
	newGroupName := "新群名称"
	err = org.GroupUpdate(groupId, newGroupName)
	if err != nil {
		t.Fatalf("修改群名称失败: %v", err)
	}
	fmt.Println("修改群名称成功")

	// 测试添加群成员
	userList := []string{"test2", "test3"}
	err = org.GroupAddMember(groupId, userList)
	if err != nil {
		t.Fatalf("添加群成员失败: %v", err)
	}
	fmt.Println("添加群成员成功")

	// 测试查询用户是否为群成员
	isMember, err := org.GroupIsMember(groupId, "test2")
	if err != nil {
		t.Fatalf("查询群成员失败: %v", err)
	}
	fmt.Printf("用户是否为群成员: %v\n", isMember)

	// 测试获取群列表
	groupList, err := org.GroupListGet("")
	if err != nil {
		t.Fatalf("获取群列表失败: %v", err)
	}
	fmt.Printf("群列表: %+v\n", groupList)

	// 测试删除群成员
	err = org.GroupDelMember(groupId, userList)
	if err != nil {
		t.Fatalf("删除群成员失败: %v", err)
	}
	fmt.Println("删除群成员成功")

	// 测试删除群
	err = org.GroupDelete(groupId)
	if err != nil {
		t.Fatalf("删除群失败: %v", err)
	}
	fmt.Println("删除群成功")
}
