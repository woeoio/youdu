package youdu

import (
	"context"
	"sync"
	"time"
)

type tools struct {
	Desc string
}

// Sso 单点登录相关接口配置。
// Deprecated: YouduDBServer/YouduDBPort/YouduDBUser/YouduDBPassword 与 SaveSecret 仅为兼容旧调用保留，
// 新代码请使用 Server/Buin/Secret 的 GetLoginLink / GetUserInfoByToken，密钥写入请由业务侧自行处理。
type Sso struct {
	Desc            string
	Server          string
	Buin            int
	Secret          string
	YouduDBServer   string
	YouduDBPort     string
	YouduDBUser     string
	YouduDBPassword string

	bound  *Client
	ctx    context.Context
}

type Appmsg struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string

	bound  *Client
	ctx    context.Context
}

type orgDept struct {
	Desc string
}
type orgUser struct {
	Desc string
}

type Org struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string
	Dept          orgDept
	User          orgUser

	bound  *Client
	ctx    context.Context
}

type ThirdAuth struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string

	bound  *Client
	ctx    context.Context
}

type SessionMsg struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string

	bound  *Client
	ctx    context.Context
}

type OrgReplace struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string

	bound  *Client
	ctx    context.Context
}

type Media struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string

	bound  *Client
	ctx    context.Context
}

type Avatar struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string

	bound  *Client
	ctx    context.Context
}

type PopWindowMsg struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string

	bound  *Client
	ctx    context.Context
}

type Badge struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string

	bound  *Client
	ctx    context.Context
}

type MsgExport struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string

	bound  *Client
	ctx    context.Context
}

// 实例

var Tools = tools{"youdu tools"}

// 全局速率限制器
var (
	globalRateLimiter *RateLimiter
	rlInitOnce       sync.Once
	rlMutex          sync.RWMutex
)

// GetGlobalRateLimiter 获取全局速率限制器
func GetGlobalRateLimiter() *RateLimiter {
	rlInitOnce.Do(func() {
		globalRateLimiter = DefaultRateLimiter()
	})
	rlMutex.RLock()
	defer rlMutex.RUnlock()
	return globalRateLimiter
}

// SetGlobalRateLimiter 设置全局速率限制器（支持动态修改，旧限制器会被关闭）
// rate: 每秒最大请求数
// window: 时间窗口，默认为1秒
func SetGlobalRateLimiter(rate int, window time.Duration) {
	if rate <= 0 {
		rate = DefaultRateLimit
	}
	if window == 0 {
		window = DefaultRateLimitWindow
	}
	newLimiter := NewRateLimiter(rate, window)

	rlMutex.Lock()
	old := globalRateLimiter
	globalRateLimiter = newLimiter
	rlMutex.Unlock()
	if old != nil {
		old.Close()
	}

	// 确保已初始化（避免 GetGlobalRateLimiter 的 Once 覆盖刚设置的值）
	rlInitOnce.Do(func() {})
}

// InitGlobalRateLimiter 初始化全局速率限制器（兼容旧接口）
func InitGlobalRateLimiter(rate int, window time.Duration) {
	SetGlobalRateLimiter(rate, window)
}
