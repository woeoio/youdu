package youdu

import "time"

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
	RateLimiter   *RateLimiter // API调用速率限制器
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

// InitRateLimiter 初始化速率限制器
// rate: 每秒最大请求数
// window: 时间窗口，默认为1秒
func (c *Org) InitRateLimiter(rate int, window time.Duration) {
	if rate <= 0 {
		rate = DefaultRateLimit
	}
	if window == 0 {
		window = DefaultRateLimitWindow
	}
	c.RateLimiter = NewRateLimiter(rate, window)
}

// EnsureRateLimiter 确保速率限制器已初始化
func (c *Org) EnsureRateLimiter() {
	if c.RateLimiter == nil {
		c.RateLimiter = DefaultRateLimiter()
	}
}
