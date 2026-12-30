package youdu

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"github.com/woeoio/youdu/model"
)

const (
	API_PATH_USER_CREATE         string = "/cgi/user/create"
	API_PATH_USER_UPDATE         string = "/cgi/user/update"
	API_PATH_USER_UPDATE_POS     string = "/cgi/user/positionupdate"
	API_PATH_USER_UPDATE_STATE   string = "/cgi/user/enable/stateupdate" //修改用户激活状态
	API_PATH_USER_GET_STATE      string = "/cgi/user/enable/state"       //查询用户激活状态
	API_PATH_USER_UPDATE_QUIT    string = "/cgi/user/quit"               //用户离职
	API_PATH_USER_UPDATE_RESTORE string = "/cgi/user/restore"            //用户复职
	API_PATH_USER_QUIT_SEARCH    string = "/cgi/user/quit/search"        //离职人员查询
	API_PATH_USER_DELETE         string = "/cgi/user/delete"
	API_PATH_USER_BATCH_DELETE   string = "/cgi/user/batchdelete" //批量删除用户
	API_PATH_USER_INFO           string = "/cgi/user/get"
	API_PATH_DEPT_USERS          string = "/cgi/user/simplelist"  //获取部门用户(简单)
	API_PATH_DEPT_USERS_DETAIL   string = "/cgi/user/list"        //获取部门用户(详细)
	API_PATH_USER_EXTEND_UPDATE  string = "/cgi/user/extend/update" //更新用户扩展属性
)

// 创建用户(好像有bug: userid 如果已经存在,会被覆盖,但名字没覆盖掉)
func (c *Org) UserCreate(data model.UserInfo) error {
	api := API_PATH_USER_CREATE

	_, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data)

	return err
}

// 修改用户资料，model.UserInfo 中的 EnableState 不能用
func (c *Org) UserUpdate(data model.UserInfo) error {
	api := API_PATH_USER_UPDATE
	// 检查用户Id是否为空
	if data.UserId == "" {
		return fmt.Errorf("用户ID不能为空")
	}
	_, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data)
	return err
}

// 更新用户部门职务信息
func (c *Org) UserUpdatePos(data model.UserInfoPos) error {
	api := API_PATH_USER_UPDATE_POS
	// 检查用户Id是否为空
	if data.UserID == "" {
		return fmt.Errorf("用户ID不能为空")
	}
	_, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data)
	return err
}

// 删除用户
func (c *Org) UserDelete(id string) error {
	api := fmt.Sprintf("%s?userId=%s", API_PATH_USER_DELETE, id)
	// 检查部门ID是否大于0
	if id == "" {
		return fmt.Errorf("用户ID不能为空")
	}
	_, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, nil)
	return err
}

// UserDeleteWithRetry 带重试机制的删除用户（同步版本）
func (c *Org) UserDeleteWithRetry(id string, config RetryConfig) error {
	api := fmt.Sprintf("%s?userId=%s", API_PATH_USER_DELETE, id)
	// 检查部门ID是否大于0
	if id == "" {
		return fmt.Errorf("用户ID不能为空")
	}
	_, err := Tools.ApiRequestWithRetry(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, nil, config)
	return err
}

// UserDeleteAsync 异步删除用户（带重试机制）
// 返回结果通道，调用者可以通过通道获取删除结果
func (c *Org) UserDeleteAsync(ctx context.Context, id string, config RetryConfig) <-chan RetryResult {
	api := fmt.Sprintf("%s?userId=%s", API_PATH_USER_DELETE, id)

	resultChan := make(chan RetryResult, 1)

	go func() {
		defer close(resultChan)

		// 参数校验
		if id == "" {
			resultChan <- RetryResult{
				Success: false,
				Err:     fmt.Errorf("用户ID不能为空"),
			}
			return
		}

		// 调用异步API请求
		apiResultChan := Tools.ApiRequestAsyncWithRetry(ctx, c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, nil, config)

		// 等待并转发结果
		result := <-apiResultChan
		resultChan <- result
	}()

	return resultChan
}

// 获取用户资料
func (c *Org) UserInfoGet(id string) (*model.UserInfo, error) {
	api := fmt.Sprintf("%s?userId=%s", API_PATH_USER_INFO, id)
	var userInfo model.UserInfo

	resp, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, nil)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(resp, &userInfo); err != nil {
		return nil, err
	}

	return &userInfo, nil
}

// 获取用户资料
func (c *Org) DeptUsersListGet(deptId string) (*model.DepartmentUserList, error) {
	api := fmt.Sprintf("%s?deptId=%s", API_PATH_DEPT_USERS, deptId)
	var userList model.DepartmentUserList

	resp, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, nil)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(resp, &userList); err != nil {
		return nil, err
	}

	return &userList, nil
}

// 获取部门用户详细信息（/cgi/user/list，返回含手机、邮箱、职务等完整信息）
func (c *Org) DeptUsersDetailListGet(deptId string) (*model.DeptUserDetailList, error) {
	api := fmt.Sprintf("%s?deptId=%s", API_PATH_DEPT_USERS_DETAIL, deptId)
	var userList model.DeptUserDetailList

	resp, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, nil)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(resp, &userList); err != nil {
		return nil, err
	}

	return &userList, nil
}

// 批量删除用户，最多支持200个
func (c *Org) UserBatchDelete(userIds []string) error {
	api := API_PATH_USER_BATCH_DELETE
	if len(userIds) == 0 {
		return fmt.Errorf("用户ID列表不能为空")
	}
	if len(userIds) > 200 {
		return fmt.Errorf("批量删除用户最多支持200个")
	}
	data := model.UserBatchDeleteReq{
		DelList: userIds,
	}
	_, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data)
	return err
}

// 更新用户扩展属性字段，目前支持 key: "needchangepwd"(下次登录必须修改密码)，value: "0"关闭/"1"开启
func (c *Org) UserExtendUpdate(userId string, key string, value string) error {
	api := API_PATH_USER_EXTEND_UPDATE
	if userId == "" {
		return fmt.Errorf("用户ID不能为空")
	}
	data := model.UserExtendUpdate{
		UserId: userId,
		Key:    key,
		Value:  value,
	}
	_, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data)
	return err
}

// 查询用户激活状态，返回 -1:禁用，1:已授权，0:未激活
func (c *Org) UserGetEnableState(userId string) (int, error) {
	api := fmt.Sprintf("%s?userId=%s", API_PATH_USER_GET_STATE, userId)
	if userId == "" {
		return 0, fmt.Errorf("用户ID不能为空")
	}
	resp, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, nil)
	if err != nil {
		return 0, err
	}
	var result model.UserEnableState
	if err := json.Unmarshal(resp, &result); err != nil {
		return 0, err
	}
	return result.EnableState, nil
}

// 离职人员查询（服务端版本 >=v2023.2.5）
// account 为空时查询全部离职人员
func (c *Org) UserQuitSearch(buin int, account string) ([]byte, error) {
	api := API_PATH_USER_QUIT_SEARCH
	data := model.UserQuitSearchReq{
		Buin:    buin,
		Account: account,
	}
	resp, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// 更新用户激活状态,支持多个用户,用户状态（-1：禁用，1：已授权，0：未激活）
func (c *Org) UserUpdateState(state int, userIds ...string) error {
	api := API_PATH_USER_UPDATE_STATE
	// 检查用户Id是否为空
	if len(userIds) == 0 {
		return fmt.Errorf("用户ID不能为空")
	}
	/*
		{
			"userIdList": ["user1", "user2"],
			"enableState": -1
		}
	*/
	//使用上面的数据,参考,创建 data 数据结构
	data := struct {
		UserIdList  []string `json:"userIdList"`
		EnableState int      `json:"enableState"`
	}{
		UserIdList:  userIds,
		EnableState: state,
	}

	_, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data)
	return err
}

// 用户离职,支持多个用户 ,最多支持1000个
func (c *Org) UserQuit(buin int, userIds ...string) error {
	api := API_PATH_USER_UPDATE_QUIT
	// 检查用户Id是否为空
	if len(userIds) == 0 {
		return fmt.Errorf("用户ID不能为空")
	}
	data := struct {
		AccList []string `json:"accList"`
		Buin    int      `json:"buin"`
	}{
		AccList: userIds,
		Buin:    buin,
	}

	_, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data)
	return err
}

// 用户复职,成员账号, 与 gid 二选一 （服务端版本要求 >=v2023.3.1，低版本请联系技术支持
func (c *Org) UserRestore(buin int, gid int, userId string) error {
	api := API_PATH_USER_UPDATE_RESTORE
	// 检查用户Id是否为空
	if userId == "" && gid == 0 {
		return fmt.Errorf("用户ID和Gid不能同时为空")
	}
	data := struct {
		Buin    int    `json:"buin"`
		Account string `json:"account,omitempty"`
		Gid     int    `json:"gid,omitempty"`
	}{
		Buin: buin,
	}
	if gid == 0 {
		data.Account = userId
	} else {
		data.Gid = gid
	}
	_, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data)
	return err
}

/************************************************************/
func (c *Org) UserSave(user model.UserInfo) error {
	// 尝试查询用户是否存在
	userInfo, err := c.UserInfoGet(user.UserId)
	if err == nil && userInfo != nil {
		// 用户存在，更新
		if err := c.UserUpdate(user); err != nil {
			return fmt.Errorf("更新用户资料失败：%s", err.Error())
		}
		// resState := "(状态已更新)"
		if err := c.UserUpdateState(user.EnableState, user.UserId); err != nil {
			// resState = "(状态未更新)"
		}
		// vidii.ResponsePack(c, 0, "更新用户成功："+ydUser.UserId+resState)
		return nil
	}

	// UserInfoGet 失败，无法确定用户是否存在
	// 策略：先尝试更新，如果失败且是"用户不存在"，再创建
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}

	// 如果错误消息明确表示用户不存在，直接创建
	if strings.Contains(errMsg, "用户不存在") ||
		strings.Contains(errMsg, "userId not found") ||
		strings.Contains(errMsg, "user not exist") ||
		strings.Contains(errMsg, "user does not exist") ||  // 添加这个
		strings.Contains(errMsg, "userId not exist") ||  // 添加这个
		strings.Contains(errMsg, "账号不存在") {
		// 明确的用户不存在错误，创建用户
		if err := c.UserCreate(user); err != nil {
			return fmt.Errorf("创建用户失败: %s", err.Error())
		}
		return nil
	}

	// 错误不明确（如解析错误、网络错误等），尝试直接更新
	updateErr := c.UserUpdate(user)
	if updateErr == nil {
		// 更新成功，说明用户存在
		if err := c.UserUpdateState(user.EnableState, user.UserId); err != nil {
			// resState = "(状态未更新)"
		}
		return nil
	}

	// 更新失败，检查是否是"用户不存在"
	updateErrMsg := updateErr.Error()
	if strings.Contains(updateErrMsg, "userId not exist") ||
		strings.Contains(updateErrMsg, "用户不存在") ||
		strings.Contains(updateErrMsg, "user not exist") ||
		strings.Contains(updateErrMsg, "user does not exist") {  // 添加这个
		// 用户确实不存在，创建用户
		if err := c.UserCreate(user); err != nil {
			return fmt.Errorf("创建用户失败: %s", err.Error())
		}
		return nil
	}

	// 更新失败且不是"用户不存在"错误，可能是其他问题
	return fmt.Errorf("保存用户失败（查询错误: %s，更新错误: %s）", errMsg, updateErrMsg)
}

// DeptClear 递归清空部门及其子部门下的所有成员，并删除部门
func (c *Org) DeptClear(deptId int) error {
	// 获取部门列表
	deptList, err := c.DepartmentListGet(deptId)
	if err != nil {
		return fmt.Errorf("获取部门列表失败: %v", err)
	}

	// 使用默认重试配置
	config := DefaultRetryConfig()

	// 遍历部门列表
	for _, dept := range deptList.DeptList {
		// 递归处理子部门，除了id为0的根部门，和当前部门
		// 先处理子部门，确保子部门及其用户都被清理
		if dept.Id != 0 {
			if dept.Id == deptId {
				fmt.Printf("等待删除部门[%d]\n", dept.Id)
				continue
			}
			if err := c.DeptClear(dept.Id); err != nil {
				return err
			}
		}

		// 获取当前部门下的用户列表
		userList, err := c.DeptUsersListGet(fmt.Sprintf("%d", dept.Id))
		if err != nil {
			return fmt.Errorf("获取部门[%d]用户列表失败: %v", dept.Id, err)
		}

		// 删除当前部门下的所有用户
		for _, user := range userList.UserList {
			// 使用异步删除，支持重试，并控制速率
			ctx := context.Background()
			resultChan := c.UserDeleteAsync(ctx, user.UserID, config)

			// 等待结果
			result := <-resultChan
			if result.Success {
				fmt.Printf("删除用户[%s]成功（重试次数：%d）\n", user.UserID, result.AttemptCount-1)
			} else {
				return fmt.Errorf("删除用户[%s]失败（尝试次数：%d）: %v", user.UserID, result.AttemptCount, result.Err)
			}
		}

		// 删除当前部门，除了id为0的根部门
		if deptId != 0 {
			if err := c.DepartmentDeleteWithRetry(dept.Id, config); err != nil {
				return fmt.Errorf("删除部门[%d]失败: %v", dept.Id, err)
			}
			fmt.Printf("删除部门[%d]成功\n", dept.Id)
		}

	}

	return nil
}

// DeptClearAsync 异步递归清空部门及其子部门下的所有成员，并删除部门
// 返回结果通道，调用者可以通过通道获取清理结果
func (c *Org) DeptClearAsync(ctx context.Context, deptId int, config RetryConfig) <-chan RetryResult {
	resultChan := make(chan RetryResult, 1)

	go func() {
		defer close(resultChan)

		// 获取部门列表
		deptList, err := c.DepartmentListGet(deptId)
		if err != nil {
			resultChan <- RetryResult{
				Success: false,
				Err:     fmt.Errorf("获取部门列表失败: %v", err),
			}
			return
		}

		// 收集所有用户的删除结果
		var allSuccess = true
		var totalUsers = 0
		var successUsers = 0

		// 使用 WaitGroup 等待所有 goroutine 完成
		var wg sync.WaitGroup

		// 遍历部门列表
		for _, dept := range deptList.DeptList {
			// 检查上下文是否已取消
			select {
			case <-ctx.Done():
				resultChan <- RetryResult{
					Success: false,
					Err:     ctx.Err(),
				}
				return
			default:
			}

			// 递归处理子部门（先处理子部门，确保子部门及其用户都被清理）
			if dept.Id != 0 && dept.Id != deptId {
				subResultChan := c.DeptClearAsync(ctx, dept.Id, config)
				subResult := <-subResultChan
				if !subResult.Success {
					allSuccess = false
				}
			}

			// 获取当前部门下的用户列表
			userList, err := c.DeptUsersListGet(fmt.Sprintf("%d", dept.Id))
			if err != nil {
				resultChan <- RetryResult{
					Success: false,
					Err:     fmt.Errorf("获取部门[%d]用户列表失败: %v", dept.Id, err),
				}
				return
			}

			totalUsers += len(userList.UserList)

			// 为每个用户启动异步删除
			for _, user := range userList.UserList {
				wg.Add(1)

				go func(userID string) {
					defer wg.Done()
					userResultChan := c.UserDeleteAsync(ctx, userID, config)
					result := <-userResultChan
					if result.Success {
						fmt.Printf("删除用户[%s]成功（重试次数：%d）\n", userID, result.AttemptCount-1)
						successUsers++
					} else {
						fmt.Printf("删除用户[%s]失败（尝试次数：%d）: %v\n", userID, result.AttemptCount, result.Err)
						allSuccess = false
					}
				}(user.UserID)
			}
		}

		// 等待所有用户删除完成（关键：必须在删除部门之前等待）
		wg.Wait()

		// 再次获取部门列表，确认所有子部门已删除
		// 避免因子部门未删除完导致父部门删除失败
		deptListCheck, err := c.DepartmentListGet(deptId)
		if err != nil {
			resultChan <- RetryResult{
				Success: false,
				Err:     fmt.Errorf("再次获取部门列表失败: %v", err),
			}
			return
		}

		// 遍历部门列表删除部门（确保所有用户和子部门都已清理）
		for _, dept := range deptListCheck.DeptList {
			// 检查上下文是否已取消
			select {
			case <-ctx.Done():
				resultChan <- RetryResult{
					Success: false,
					Err:     ctx.Err(),
				}
				return
			default:
			}

			// 删除当前部门（除了根部门）
			if deptId != 0 {
				deptResultChan := c.DepartmentDeleteAsync(ctx, dept.Id, config)
				deptResult := <-deptResultChan
				if !deptResult.Success {
					fmt.Printf("删除部门[%d]失败（尝试次数：%d）: %v\n", dept.Id, deptResult.AttemptCount, deptResult.Err)
					allSuccess = false
				} else {
					fmt.Printf("删除部门[%d]成功（重试次数：%d）\n", dept.Id, deptResult.AttemptCount-1)
				}
			}
		}

		resultChan <- RetryResult{
			Success: allSuccess,
			Err:     nil,
		}
	}()

	return resultChan
}
