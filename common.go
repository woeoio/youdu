package youdu

import (
	"context"
	"io"
	"strings"
	"sync"
	"time"
)

const (
	// 默认最大重试次数
	DefaultMaxRetries = 3
	// 默认初始重试间隔
	DefaultInitialRetryInterval = 1 * time.Second
	// 默认最大重试间隔
	DefaultMaxRetryInterval = 10 * time.Second
	// 默认API调用速率限制：每秒最多调用5次
	DefaultRateLimit = 5
	// 默认速率限制的时间窗口：1秒
	DefaultRateLimitWindow = time.Second
	// 默认请求超时时间
	DefaultTimeout = 30 * time.Second
)

// RetryConfig 重试配置
type RetryConfig struct {
	MaxRetries           int           // 最大重试次数
	InitialRetryInterval time.Duration // 初始重试间隔
	MaxRetryInterval     time.Duration // 最大重试间隔
	EnableRetry          bool          // 是否启用重试
}

// DefaultRetryConfig 返回默认重试配置
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:           DefaultMaxRetries,
		InitialRetryInterval: DefaultInitialRetryInterval,
		MaxRetryInterval:     DefaultMaxRetryInterval,
		EnableRetry:          true,
	}
}

// isRetryableError 判断错误是否可以重试
func isRetryableError(err error) bool {
	if err == nil {
		return false
	}
	// token 失效在 send 内部单独处理一次（刷新后重试），这里不重复重试
	if apiErr, ok := AsAPIError(err); ok && apiErr.IsTokenInvalid() {
		return false
	}
	errMsg := strings.ToLower(err.Error())
	retryableErrors := []string{
		"system busy",
		"系统繁忙",
		"timeout",
		"连接超时",
		"connection timed out",
		"temporary failure",
		"service unavailable",
		"connection reset",
		"connection refused",
		"eof",
		"http 500",
		"http 502",
		"http 503",
		"http 504",
	}
	for _, retryableErr := range retryableErrors {
		if strings.Contains(errMsg, strings.ToLower(retryableErr)) {
			return true
		}
	}
	return false
}

// calculateRetryDelay 计算下一次重试的延迟时间（指数退避）
func calculateRetryDelay(retryCount int, config RetryConfig) time.Duration {
	if retryCount < 1 {
		retryCount = 1
	}
	delay := config.InitialRetryInterval * time.Duration(1<<uint(retryCount-1))
	if delay <= 0 {
		delay = DefaultInitialRetryInterval
	}
	if config.MaxRetryInterval > 0 && delay > config.MaxRetryInterval {
		delay = config.MaxRetryInterval
	}
	return delay
}

// ApiRequestWithRetry 带重试的API请求（同步版本，兼容旧入口）
func (o *tools) ApiRequestWithRetry(
	apiServer string,
	buin int,
	appId string,
	encodedAesKey string,
	apiPath string,
	data interface{},
	config RetryConfig,
) ([]byte, error) {
	var lastErr error
	for i := 0; i <= config.MaxRetries; i++ {
		resp, err := o.ApiRequest(apiServer, buin, appId, encodedAesKey, apiPath, data)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if i < config.MaxRetries && config.EnableRetry && isRetryableError(err) {
			time.Sleep(calculateRetryDelay(i+1, config))
			continue
		}
		break
	}
	return nil, lastErr
}

// ApiRequestAsyncWithRetry 带重试的异步API请求（兼容旧入口）
func (o *tools) ApiRequestAsyncWithRetry(
	ctx context.Context,
	apiServer string,
	buin int,
	appId string,
	encodedAesKey string,
	apiPath string,
	data interface{},
	config RetryConfig,
) <-chan RetryResult {
	resultChan := make(chan RetryResult, 1)
	go func() {
		defer close(resultChan)

		var lastErr error
		var attemptCount int
		for i := 0; i <= config.MaxRetries; i++ {
			attemptCount++
			select {
			case <-ctx.Done():
				resultChan <- RetryResult{Success: false, AttemptCount: attemptCount, Err: ctx.Err()}
				return
			default:
			}

			resp, err := o.ApiRequest(apiServer, buin, appId, encodedAesKey, apiPath, data)
			if err == nil {
				resultChan <- RetryResult{Success: true, Data: resp, AttemptCount: attemptCount}
				return
			}
			lastErr = err
			if i < config.MaxRetries && config.EnableRetry && isRetryableError(err) {
				if err := sleepWithContext(ctx, calculateRetryDelay(i+1, config)); err != nil {
					resultChan <- RetryResult{Success: false, AttemptCount: attemptCount, Err: err}
					return
				}
				continue
			}
			break
		}
		resultChan <- RetryResult{Success: false, AttemptCount: attemptCount, Err: lastErr}
	}()
	return resultChan
}

// RetryResult 重试结果
type RetryResult struct {
	Success      bool   // 是否成功
	Data         []byte // 响应数据
	AttemptCount int    // 尝试次数
	Err          error  // 错误信息
}

// RateLimiter 速率限制器，用于控制API调用频率
type RateLimiter struct {
	mu        sync.Mutex
	tokens    chan struct{}
	ticker    *time.Ticker
	rate      int
	window    time.Duration
	done      chan struct{}
	closeOnce sync.Once
}

// NewRateLimiter 创建一个新的速率限制器
// rate: 时间窗口内允许的最大请求数
// window: 时间窗口长度
func NewRateLimiter(rate int, window time.Duration) *RateLimiter {
	if rate <= 0 {
		rate = DefaultRateLimit
	}
	if window <= 0 {
		window = DefaultRateLimitWindow
	}
	interval := window / time.Duration(rate)
	if interval <= 0 {
		interval = time.Nanosecond
	}
	rl := &RateLimiter{
		rate:   rate,
		window: window,
		tokens: make(chan struct{}, rate),
		ticker: time.NewTicker(interval),
		done:   make(chan struct{}),
	}
	for i := 0; i < rate; i++ {
		rl.tokens <- struct{}{}
	}
	go rl.refillTokens()
	return rl
}

// refillTokens 定期补充令牌
func (rl *RateLimiter) refillTokens() {
	for {
		select {
		case <-rl.done:
			return
		case <-rl.ticker.C:
			select {
			case rl.tokens <- struct{}{}:
			default:
			}
		}
	}
}

// Wait 等待获取令牌，阻塞直到有可用令牌
func (rl *RateLimiter) Wait() {
	<-rl.tokens
}

// WaitContext 等待获取令牌，支持 context 取消
func (rl *RateLimiter) WaitContext(ctx context.Context) error {
	if ctx == nil {
		<-rl.tokens
		return nil
	}
	select {
	case <-rl.tokens:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// TryWait 尝试获取令牌，不阻塞
func (rl *RateLimiter) TryWait() bool {
	select {
	case <-rl.tokens:
		return true
	default:
		return false
	}
}

// Close 关闭速率限制器（幂等）
func (rl *RateLimiter) Close() {
	if rl == nil {
		return
	}
	rl.closeOnce.Do(func() {
		rl.ticker.Stop()
		close(rl.done)
	})
}

// DefaultRateLimiter 返回默认的速率限制器
func DefaultRateLimiter() *RateLimiter {
	return NewRateLimiter(DefaultRateLimit, DefaultRateLimitWindow)
}

// ApiRequest 通用的有度API请求函数（兼容旧入口：共享全局 token 缓存与限速器）
func (o *tools) ApiRequest(
	apiServer string,
	buin int,
	appId string,
	encodedAesKey string,
	apiPath string,
	data interface{},
) ([]byte, error) {
	return clientFromLegacy(apiServer, buin, appId, encodedAesKey).apiCall(context.Background(), apiPath, data)
}

// drainAndClose 读尽并关闭响应体，保证连接可复用
func drainAndClose(rc io.ReadCloser) {
	if rc == nil {
		return
	}
	_, _ = io.Copy(io.Discard, rc)
	_ = rc.Close()
}

// truncateForLog 截断错误日志中的响应片段，避免把大面积/敏感内容写入日志
func truncateForLog(b []byte, n int) string {
	if len(b) <= n {
		return string(b)
	}
	return string(b[:n]) + "...(truncated)"
}
