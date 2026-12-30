package youdu

import (
	"sync"
	"time"
)

type tools struct {
	Desc string
}

type Sso struct {
	Desc            string
	Server          string
	Buin            int
	Secret          string
	YouduDBServer   string
	YouduDBPort     string
	YouduDBUser     string
	YouduDBPassword string
}
type Appmsg struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string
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
}

type ThirdAuth struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string
}

type SessionMsg struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string
}

type OrgReplace struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string
}

type Media struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string
}

type Avatar struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string
}

type PopWindowMsg struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string
}

type Badge struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string
}

type MsgExport struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string
}

// 实例

var Tools = tools{"youdu tools"}

// var AppMsg = appmsg{"youdu appmsg"}
// var Org = org{"youdu org", orgDept{"youdu org dept"}, orgUser{"youdu org user"}}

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

// SetGlobalRateLimiter 设置全局速率限制器（支持动态修改）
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

	// 确保已初始化
	rlInitOnce.Do(func() {})
}

// InitGlobalRateLimiter 初始化全局速率限制器（兼容旧接口）
// rate: 每秒最大请求数
// window: 时间窗口，默认为1秒
func InitGlobalRateLimiter(rate int, window time.Duration) {
	SetGlobalRateLimiter(rate, window)
}
