package youdu

import (
	"errors"
	"fmt"
	"strings"
)

// 有度全局状态码（摘自官方《全局状态码》文档中 SDK 常用部分）。
const (
	ErrCodeOK                       = 0
	ErrCodeInternalErr              = -1
	ErrCodeFalse                    = 2
	ErrCodeNoRight                  = 3
	ErrCodeIllegalAccess            = 4
	ErrCodeInvalidRequest           = 5
	ErrCodeMissAccessToken          = 100000
	ErrCodeAccessTokenNotExist      = 100001
	ErrCodeAccessTokenExpired       = 100002
	ErrCodeInvalidFormatJSON        = 100004
	ErrCodeInvalidAppID             = 100005
	ErrCodeInvalidEncrypt           = 100006
	ErrCodeAccountNotExist          = 300001
	ErrCodeAccountAuthFailed        = 300002
	ErrCodeDeptRootForbidden        = 300101
	ErrCodeExistDept                = 300112
	ErrCodeExistDeptSortID          = 300113
	ErrCodeDeptNotExist             = 300114
	ErrCodeDeptHasSubDept           = 300115
	ErrCodeDeptHasUsers             = 300116
	ErrCodeUserExist                = 300224
	ErrCodeUserNotExist             = 300225
	ErrCodeNotExistDept             = 300307
	ErrCodeNotExistParentDept       = 300308
	ErrCodeExistEntReplaceAll       = 300312
	ErrCodeGroupNotExist            = 500004
	ErrCodeToUserOverLimit          = 200001
	ErrCodeInvalidToUser            = 200007
	ErrCodeInvalidMultipart         = 200008
	ErrCodeFileNotExist             = 200010
)

// APIError 有度服务端返回的带错误码错误。
// 业务代码可通过 errors.As 获取，或使用 ErrorCode / IsUserNotFound 等辅助函数判断。
type APIError struct {
	Op   string // SDK 内部操作名（例如 "cgi/user/get"）
	Code int    // 全局状态码
	Msg  string // 服务端 errmsg
}

func (e *APIError) Error() string {
	if e.Op != "" {
		return fmt.Sprintf("有度接口 %s 返回失败（errcode=%d）：%s", e.Op, e.Code, e.Msg)
	}
	return fmt.Sprintf("有度接口返回失败（errcode=%d）：%s", e.Code, e.Msg)
}

// IsTokenInvalid 判断是否为 accessToken 失效类错误（100001/100002）。
func (e *APIError) IsTokenInvalid() bool {
	return e != nil && (e.Code == ErrCodeAccessTokenNotExist || e.Code == ErrCodeAccessTokenExpired)
}

// ErrorCode 从错误链中提取有度错误码；非 APIError 返回 0 和 false。
func ErrorCode(err error) (int, bool) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code, true
	}
	return 0, false
}

// AsAPIError 尝试将错误转为 *APIError。
func AsAPIError(err error) (*APIError, bool) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr, true
	}
	return nil, false
}

// 兼容不同服务端版本/文案的用户不存在判断。
func errMsgContainsAny(err error, substrings ...string) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, s := range substrings {
		if strings.Contains(msg, strings.ToLower(s)) {
			return true
		}
	}
	return false
}

// IsUserNotFound 判断错误是否为"用户不存在"（错误码 300225/300001，或兼容旧服务端文案）。
func IsUserNotFound(err error) bool {
	if err == nil {
		return false
	}
	if code, ok := ErrorCode(err); ok {
		if code == ErrCodeUserNotExist || code == ErrCodeAccountNotExist {
			return true
		}
	}
	return errMsgContainsAny(err,
		"用户不存在", "账号不存在", "userId not found", "user not exist",
		"user does not exist", "userId not exist",
	)
}

// IsUserExists 判断错误是否为"用户已存在"。
func IsUserExists(err error) bool {
	if err == nil {
		return false
	}
	if code, ok := ErrorCode(err); ok && code == ErrCodeUserExist {
		return true
	}
	return errMsgContainsAny(err, "用户已存在", "userId already exists", "user already exist", "用户已经存在")
}

// IsDeptExists 判断错误是否为"部门已存在"。
func IsDeptExists(err error) bool {
	if err == nil {
		return false
	}
	if code, ok := ErrorCode(err); ok && code == ErrCodeExistDept {
		return true
	}
	return errMsgContainsAny(err, "the dept-id already exists", "部门已存在", "dept already exists")
}
