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

// 实例

var Tools = tools{"youdu tools"}

// var AppMsg = appmsg{"youdu appmsg"}
// var Org = org{"youdu org", orgDept{"youdu org dept"}, orgUser{"youdu org user"}}

// 全局速率限制器
var (
	globalRateLimiter *RateLimiter
	rlInitOnce       sync.Once
)

// GetGlobalRateLimiter 获取全局速率限制器
func GetGlobalRateLimiter() *RateLimiter {
	rlInitOnce.Do(func() {
		globalRateLimiter = DefaultRateLimiter()
	})
	return globalRateLimiter
}

// InitGlobalRateLimiter 初始化全局速率限制器
// rate: 每秒最大请求数
// window: 时间窗口，默认为1秒
func InitGlobalRateLimiter(rate int, window time.Duration) {
	if rate <= 0 {
		rate = DefaultRateLimit
	}
	if window == 0 {
		window = DefaultRateLimitWindow
	}
	rlInitOnce.Do(func() {
		globalRateLimiter = NewRateLimiter(rate, window)
	})
}
