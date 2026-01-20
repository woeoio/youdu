# 通讯录模块开发日志

## 2026-01-20 - 添加 API 请求重试机制（部门接口）

### 背景
在清理有度端数据时，频繁遇到 `system busy` 错误：
```
删除用户[pengkx]失败: 有度已返回：API请求失败: system busy
```

### 解决方案
在 SDK 层实现带指数退避的异步重试机制，而非在调用者端处理。

### 实现内容

#### 1. `common.go` 新增功能

**重试配置：**
```go
type RetryConfig struct {
    MaxRetries           int           // 最大重试次数
    InitialRetryInterval time.Duration // 初始重试间隔
    MaxRetryInterval     time.Duration // 最大重试间隔
    EnableRetry          bool          // 是否启用重试
}
```

**核心方法：**
- `DefaultRetryConfig()` - 返回默认配置（3次重试，1秒起，最大10秒）
- `isRetryableError()` - 判断是否可重试（system busy、timeout等）
- `calculateRetryDelay()` - 指数退避计算
- `ApiRequestWithRetry()` - 同步重试版本
- `ApiRequestAsyncWithRetry()` - 异步重试版本

**重试策略：**
- 指数退避：`delay = initial × 2^(retry-1)`
- 默认延迟序列：1s → 2s → 4s（最大10秒）
- 只对临时性错误重试（系统繁忙、超时等）
- 业务错误（如"用户不存在"）不重试

#### 2. `orgUser.go` 新增方法

- `UserDeleteWithRetry()` - 带重试的同步删除用户
- `UserDeleteAsync()` - 带重试的异步删除用户，返回 `RetryResult` 通道
- `DeptClearAsync()` - 带重试的异步清理部门，支持并发删除用户

**更新 `DeptClear()`：**
使用异步重试机制，每个用户独立并发删除，自动处理 `system busy` 错误。

#### 3. `orgDept.go` 新增方法

**部门创建：**
- `DepartmentCreateWithRetry()` - 带重试的同步创建部门
- `DepartmentCreateAsync()` - 带重试的异步创建部门，返回 `DepartmentCreateResult`

**部门更新：**
- `DepartmentUpdateWithRetry()` - 带重试的同步更新部门
- `DepartmentUpdateAsync()` - 带重试的异步更新部门

**部门删除：**
- `DepartmentDeleteWithRetry()` - 带重试的同步删除部门
- `DepartmentDeleteAsync()` - 带重试的异步删除部门

**部门列表：**
- `DepartmentListGetWithRetry()` - 带重试的同步获取部门列表
- `DepartmentListGetAsync()` - 带重试的异步获取部门列表，返回 `DepartmentListResult`

**部门排序：**
- `DepartmentSortUpdateWithRetry()` - 带重试的同步更新部门排序
- `DepartmentSortUpdateAsync()` - 带重试的异步更新部门排序

**更新 `DeptClear()` 和 `DeptClearAsync()`：**
部门删除操作也使用带重试机制的方法。

### 使用示例

```go
// 同步重试删除用户
config := DefaultRetryConfig()
err := org.UserDeleteWithRetry("pengkx", config)

// 异步重试删除用户
ctx := context.Background()
resultChan := org.UserDeleteAsync(ctx, "pengkx", config)
result := <-resultChan
if result.Success {
    fmt.Printf("删除成功，尝试次数：%d\n", result.AttemptCount)
}

// 同步重试删除部门
err := org.DepartmentDeleteWithRetry(123, config)

// 异步重试创建部门
dept := model.DepartmentInfo{Name: "技术部", ParentId: 0}
createResultChan := org.DepartmentCreateAsync(ctx, dept, config)
createResult := <-createResultChan
if createResult.Success {
    fmt.Printf("创建部门成功，ID：%d，尝试次数：%d\n", createResult.Id, createResult.AttemptCount)
}

// 自定义重试配置
customConfig := RetryConfig{
    MaxRetries:           5,
    InitialRetryInterval: 2 * time.Second,
    MaxRetryInterval:     30 * time.Second,
    EnableRetry:          true,
}
```

### 设计决策

**为什么在 SDK 层重试？**
1. **封装职责**：SDK 应对外提供可靠服务，处理临时性错误是其职责
2. **减少重复**：避免每个调用者都实现重试逻辑
3. **一致性**：统一重试策略，便于维护和优化

**可重试错误类型：**
- `system busy` / `系统繁忙`
- `timeout` / `连接超时` / `connection timed out`
- `temporary failure`
- `service unavailable`

### 接口覆盖

**用户接口：**
- ✓ `UserDeleteWithRetry` - 删除用户（同步）
- ✓ `UserDeleteAsync` - 删除用户（异步）

**部门接口：**
- ✓ `DepartmentCreateWithRetry` - 创建部门（同步）
- ✓ `DepartmentCreateAsync` - 创建部门（异步）
- ✓ `DepartmentUpdateWithRetry` - 更新部门（同步）
- ✓ `DepartmentUpdateAsync` - 更新部门（异步）
- ✓ `DepartmentDeleteWithRetry` - 删除部门（同步）
- ✓ `DepartmentDeleteAsync` - 删除部门（异步）
- ✓ `DepartmentListGetWithRetry` - 获取部门列表（同步）
- ✓ `DepartmentListGetAsync` - 获取部门列表（异步）
- ✓ `DepartmentSortUpdateWithRetry` - 更新部门排序（同步）
- ✓ `DepartmentSortUpdateAsync` - 更新部门排序（异步）

**复合操作：**
- ✓ `DeptClear` - 清理部门（已更新使用重试）
- ✓ `DeptClearAsync` - 异步清理部门（已更新使用重试）

