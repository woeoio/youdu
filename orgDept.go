package youdu

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"youdu/model"
)

const (
	API_PATH_DEPT_CREATE string = "/cgi/dept/create"
	API_PATH_DEPT_UPDATE string = "/cgi/dept/update"
	API_PATH_DEPT_DELETE string = "/cgi/dept/delete"
	API_PATH_DEPT_LIST   string = "/cgi/dept/list"
	API_PATH_DEPT_GETID  string = "/cgi/dept/getid"
	API_PATH_DEPT_SORT   string = "/cgi/dept/sort"
)

// 创建部门
func (c *Org) DepartmentCreate(data model.DepartmentInfo) (int, error) {
	api := API_PATH_DEPT_CREATE

	GetGlobalRateLimiter().Wait()
	resp, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data)
	if err != nil {
		return 0, err
	}

	var result struct {
		Id int `json:"id"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return 0, err
	}

	return result.Id, nil
}

// DepartmentCreateWithRetry 带重试机制的创建部门（同步版本）
func (c *Org) DepartmentCreateWithRetry(data model.DepartmentInfo, config RetryConfig) (int, error) {
	api := API_PATH_DEPT_CREATE

	GetGlobalRateLimiter().Wait()
	resp, err := Tools.ApiRequestWithRetry(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data, config)
	if err != nil {
		return 0, err
	}

	var result struct {
		Id int `json:"id"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return 0, err
	}

	return result.Id, nil
}

// DepartmentCreateAsync 异步创建部门（带重试机制）
// 返回结果通道，调用者可以通过通道获取创建结果和部门ID
func (c *Org) DepartmentCreateAsync(ctx context.Context, data model.DepartmentInfo, config RetryConfig) <-chan DepartmentCreateResult {
	resultChan := make(chan DepartmentCreateResult, 1)

	go func() {
		defer close(resultChan)

		api := API_PATH_DEPT_CREATE
		apiResultChan := Tools.ApiRequestAsyncWithRetry(ctx, c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data, config)

		result := <-apiResultChan
		if result.Success {
			var createResult struct {
				Id int `json:"id"`
			}
			if err := json.Unmarshal(result.Data, &createResult); err != nil {
				resultChan <- DepartmentCreateResult{
					Success:      false,
					Id:           0,
					AttemptCount: result.AttemptCount,
					Err:          err,
				}
				return
			}
			resultChan <- DepartmentCreateResult{
				Success:      true,
				Id:           createResult.Id,
				AttemptCount: result.AttemptCount,
				Err:          nil,
			}
		} else {
			resultChan <- DepartmentCreateResult{
				Success:      false,
				Id:           0,
				AttemptCount: result.AttemptCount,
				Err:          result.Err,
			}
		}
	}()

	return resultChan
}

// DepartmentCreateResult 部门创建结果
type DepartmentCreateResult struct {
	Success      bool   // 是否成功
	Id           int    // 部门ID
	AttemptCount int    // 尝试次数
	Err          error  // 错误信息
}

// 修改部门
func (c *Org) DepartmentUpdate(data model.DepartmentInfo) error {
	api := API_PATH_DEPT_UPDATE
	// 检查部门ID是否大于0
	if data.Id <= 0 {
		return fmt.Errorf("部门ID必须大于0")
	}
	// 检查部门名称是否为空
	if data.Name == "" {
		return fmt.Errorf("部门名称不能为空")
	}
	GetGlobalRateLimiter().Wait()
	_, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data)
	return err
}

// DepartmentUpdateWithRetry 带重试机制的修改部门（同步版本）
func (c *Org) DepartmentUpdateWithRetry(data model.DepartmentInfo, config RetryConfig) error {
	api := API_PATH_DEPT_UPDATE
	// 检查部门ID是否大于0
	if data.Id <= 0 {
		return fmt.Errorf("部门ID必须大于0")
	}
	// 检查部门名称是否为空
	if data.Name == "" {
		return fmt.Errorf("部门名称不能为空")
	}
	GetGlobalRateLimiter().Wait()
	_, err := Tools.ApiRequestWithRetry(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data, config)
	return err
}

// DepartmentUpdateAsync 异步修改部门（带重试机制）
// 返回结果通道，调用者可以通过通道获取更新结果
func (c *Org) DepartmentUpdateAsync(ctx context.Context, data model.DepartmentInfo, config RetryConfig) <-chan RetryResult {
	resultChan := make(chan RetryResult, 1)

	go func() {
		defer close(resultChan)

		// 参数校验
		if data.Id <= 0 {
			resultChan <- RetryResult{
				Success: false,
				Err:     fmt.Errorf("部门ID必须大于0"),
			}
			return
		}
		if data.Name == "" {
			resultChan <- RetryResult{
				Success: false,
				Err:     fmt.Errorf("部门名称不能为空"),
			}
			return
		}

		api := API_PATH_DEPT_UPDATE
		apiResultChan := Tools.ApiRequestAsyncWithRetry(ctx, c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data, config)

		result := <-apiResultChan
		resultChan <- result
	}()

	return resultChan
}

// 删除部门
func (c *Org) DepartmentDelete(id int) error {
	api := fmt.Sprintf("%s?id=%d", API_PATH_DEPT_DELETE, id)
	// 检查部门ID是否大于0
	if id <= 0 {
		return fmt.Errorf("部门ID必须大于0")
	}
	GetGlobalRateLimiter().Wait()
	_, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, nil)
	return err
}

// DepartmentDeleteWithRetry 带重试机制的删除部门（同步版本）
func (c *Org) DepartmentDeleteWithRetry(id int, config RetryConfig) error {
	api := fmt.Sprintf("%s?id=%d", API_PATH_DEPT_DELETE, id)
	// 检查部门ID是否大于0
	if id <= 0 {
		return fmt.Errorf("部门ID必须大于0")
	}
	GetGlobalRateLimiter().Wait()
	_, err := Tools.ApiRequestWithRetry(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, nil, config)
	return err
}

// DepartmentDeleteAsync 异步删除部门（带重试机制）
// 返回结果通道，调用者可以通过通道获取删除结果
func (c *Org) DepartmentDeleteAsync(ctx context.Context, id int, config RetryConfig) <-chan RetryResult {
	resultChan := make(chan RetryResult, 1)

	go func() {
		defer close(resultChan)

		// 参数校验
		if id <= 0 {
			resultChan <- RetryResult{
				Success: false,
				Err:     fmt.Errorf("部门ID必须大于0"),
			}
			return
		}

		api := fmt.Sprintf("%s?id=%d", API_PATH_DEPT_DELETE, id)
		apiResultChan := Tools.ApiRequestAsyncWithRetry(ctx, c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, nil, config)

		result := <-apiResultChan
		resultChan <- result
	}()

	return resultChan
}

// 获取部门列表
func (c *Org) DepartmentListGet(id int) (*model.DepartmentList, error) {
	api := fmt.Sprintf("%s?id=%d", API_PATH_DEPT_LIST, id)
	var deptList model.DepartmentList

	GetGlobalRateLimiter().Wait()
	resp, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, nil)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(resp, &deptList); err != nil {
		return nil, err
	}

	return &deptList, nil
}

// DepartmentListGetWithRetry 带重试机制的获取部门列表（同步版本）
func (c *Org) DepartmentListGetWithRetry(id int, config RetryConfig) (*model.DepartmentList, error) {
	api := fmt.Sprintf("%s?id=%d", API_PATH_DEPT_LIST, id)
	var deptList model.DepartmentList

	GetGlobalRateLimiter().Wait()
	resp, err := Tools.ApiRequestWithRetry(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, nil, config)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(resp, &deptList); err != nil {
		return nil, err
	}

	return &deptList, nil
}

// DepartmentListGetAsync 异步获取部门列表（带重试机制）
// 返回结果通道，调用者可以通过通道获取列表结果
func (c *Org) DepartmentListGetAsync(ctx context.Context, id int, config RetryConfig) <-chan DepartmentListResult {
	resultChan := make(chan DepartmentListResult, 1)

	go func() {
		defer close(resultChan)

		api := fmt.Sprintf("%s?id=%d", API_PATH_DEPT_LIST, id)
		apiResultChan := Tools.ApiRequestAsyncWithRetry(ctx, c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, nil, config)

		result := <-apiResultChan
		if result.Success {
			var deptList model.DepartmentList
			if err := json.Unmarshal(result.Data, &deptList); err != nil {
				resultChan <- DepartmentListResult{
					Success:      false,
					Data:         nil,
					AttemptCount: result.AttemptCount,
					Err:          err,
				}
				return
			}
			resultChan <- DepartmentListResult{
				Success:      true,
				Data:         &deptList,
				AttemptCount: result.AttemptCount,
				Err:          nil,
			}
		} else {
			resultChan <- DepartmentListResult{
				Success:      false,
				Data:         nil,
				AttemptCount: result.AttemptCount,
				Err:          result.Err,
			}
		}
	}()

	return resultChan
}

// DepartmentListResult 部门列表结果
type DepartmentListResult struct {
	Success      bool                  // 是否成功
	Data         *model.DepartmentList // 部门列表数据
	AttemptCount int                   // 尝试次数
	Err          error                 // 错误信息
}

// 获取携带别名的部门ID列表
// 参数： alias 部门alias。携带时查询该alias对应的部门id。不带alias参数时查询全部映射关系。
func (c *Org) DepartmentAliasListGet(alias string) (*model.DepartmentAliasList, error) {
	api := API_PATH_DEPT_GETID
	if alias == "" {
		api = fmt.Sprintf("%s?alias=%s", api, alias)
	}

	GetGlobalRateLimiter().Wait()
	resp, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, nil)
	if err != nil {
		return nil, err
	}

	var deptInfo model.DepartmentAliasList
	if err := json.Unmarshal(resp, &deptInfo); err != nil {
		return nil, err
	}

	return &deptInfo, nil
}

// 修改部门排序
func (c *Org) DepartmentSortUpdate(data model.DepartmentSort) error {
	api := API_PATH_DEPT_SORT

	GetGlobalRateLimiter().Wait()
	_, err := Tools.ApiRequest(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data)
	return err
}

// DepartmentSortUpdateWithRetry 带重试机制的修改部门排序（同步版本）
func (c *Org) DepartmentSortUpdateWithRetry(data model.DepartmentSort, config RetryConfig) error {
	api := API_PATH_DEPT_SORT

	GetGlobalRateLimiter().Wait()
	_, err := Tools.ApiRequestWithRetry(c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data, config)
	return err
}

// DepartmentSortUpdateAsync 异步修改部门排序（带重试机制）
// 返回结果通道，调用者可以通过通道获取更新结果
func (c *Org) DepartmentSortUpdateAsync(ctx context.Context, data model.DepartmentSort, config RetryConfig) <-chan RetryResult {
	resultChan := make(chan RetryResult, 1)

	go func() {
		defer close(resultChan)

		api := API_PATH_DEPT_SORT
		apiResultChan := Tools.ApiRequestAsyncWithRetry(ctx, c.Server, c.Buin, c.AppId, c.EncodedAesKey, api, data, config)

		result := <-apiResultChan
		resultChan <- result
	}()

	return resultChan
}

/************************************************************/

func (c *Org) DepartmentSave(dept model.DepartmentInfo) error {
	// // 查询部门是否已经存在
	_, err := c.DepartmentCreate(dept)
	// 如果包含 the dept-id already exists 字符就调用更新接口
	if err != nil {
		if strings.Contains(err.Error(), "the dept-id already exists") {
			err = c.DepartmentUpdate(dept)
			// fmt.Println("更新部门资料成功")
		}
	}
	return err
}
