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

## 2026-01-20 - 优化部门清理逻辑，修复并发问题

### 背景
在部门清理过程中，偶发出现"部分部门依然存在用户或子部门导致没有清理到"的问题，主要表现为删除部门操作失败。

### 问题分析

#### 1. **子部门处理顺序不当**
原代码在 `DeptClear` 和 `DeptClearAsync` 中的处理顺序：
```
删除用户 → 递归子部门 → 删除部门
```
问题：在处理子部门时，子部门内部又会递归处理其子部门，导致清理顺序混乱，无法保证"从叶子节点开始清理"的原则。

#### 2. **异步版本中的严重并发问题**（DeptClearAsync）
```go
// 为每个用户启动异步删除
for _, user := range userList.UserList {
    wg.Add(1)
    go func(userID string) {
        defer wg.Done()
        // ... 删除用户
    }(user.UserID)
}

// 递归处理子部门（在用户删除还未完成时就执行了！）
if dept.Id != 0 && dept.Id != deptId {
    subResultChan := c.DeptClearAsync(ctx, dept.Id, config)
    subResult := <-subResultChan
}

// 删除当前部门（可能在用户还没删完时就执行！）
if deptId != 0 {
    deptResultChan := c.DepartmentDeleteAsync(ctx, dept.Id, config)
}
```

**关键问题**：
- 删除部门操作在 `wg.Wait()` **之前**执行
- 这意味着在用户删除操作还在进行时，就可能开始删除部门
- 如果部门删除时还有用户或子部门未清理完，删除就会失败

#### 3. **删除失败后不会重新检查部门状态**
当删除部门因用户或子部门未清理完而失败后，代码直接返回错误，不会重新检查部门状态并重试。

### 解决方案

#### 1. **调整处理顺序**（DeptClear 和 DeptClearAsync）
```
新顺序：递归子部门 → 删除用户 → 删除部门
```
这样可以确保子部门及其用户先被清理，再处理当前部门，实现"从叶子节点开始清理"。

#### 2. **确保删除部门前等待所有操作完成**（DeptClearAsync）
```go
// 递归处理子部门（先处理）
if dept.Id != 0 && dept.Id != deptId {
    subResultChan := c.DeptClearAsync(ctx, dept.Id, config)
    subResult := <-subResultChan
}

// 删除用户
for _, user := range userList.UserList {
    wg.Add(1)
    go func(userID string) {
        defer wg.Done()
        result := <-userResultChan
        // ...
    }(user.UserID)
}

// 等待所有用户删除完成（关键：在删除部门之前）
wg.Wait()

// 再次获取部门列表，确认所有子部门已删除
deptListCheck, err := c.DepartmentListGet(deptId)

// 最后删除部门
for _, dept := range deptListCheck.DeptList {
    deptResultChan := c.DepartmentDeleteAsync(ctx, dept.Id, config)
}
```

#### 3. **添加二次检查机制**
在删除部门之前重新获取部门列表，确认所有子部门已被清理，避免因删除顺序问题导致父部门删除失败。

### 预期效果

优化后的逻辑：
1. ✅ **从叶子节点开始清理**（先子部门后父部门）
2. ✅ **确保每个部门的用户都删除完成后再删除该部门**
3. ✅ **通过二次检查避免竞态条件**
4. ✅ **减少"部分部门依然存在用户或子部门导致没有清理到"的情况**

### 代码变更

**修改文件**：`orgUser.go`

**修改方法**：
- `DeptClear()` - 调整处理顺序，先递归子部门再删除用户
- `DeptClearAsync()` - 调整处理顺序，确保 `wg.Wait()` 在删除部门之前执行，添加二次检查机制


