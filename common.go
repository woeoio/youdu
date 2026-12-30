package youdu

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
	"github.com/woeoio/youdu/model"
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
	errMsg := err.Error()

	// 系统繁忙错误
	retryableErrors := []string{
		"system busy",
		"系统繁忙",
		"timeout",
		"连接超时",
		"connection timed out",
		"temporary failure",
		"service unavailable",
	}

	for _, retryableErr := range retryableErrors {
		if strings.Contains(strings.ToLower(errMsg), strings.ToLower(retryableErr)) {
			return true
		}
	}

	return false
}

// calculateRetryDelay 计算下一次重试的延迟时间（指数退避）
func calculateRetryDelay(retryCount int, config RetryConfig) time.Duration {
	// 指数退避: delay = initial * (2 ^ (retryCount - 1))
	delay := config.InitialRetryInterval * time.Duration(1<<uint(retryCount-1))

	// 限制最大延迟
	if delay > config.MaxRetryInterval {
		delay = config.MaxRetryInterval
	}

	return delay
}

// ApiRequestWithRetry 带重试的API请求（同步版本）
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

		// 如果成功，直接返回
		if err == nil {
			return resp, nil
		}

		lastErr = err

		// 如果不是最后一次尝试，且错误可重试，则延迟后重试
		if i < config.MaxRetries && config.EnableRetry && isRetryableError(err) {
			delay := calculateRetryDelay(i+1, config)
			time.Sleep(delay)
			continue
		}

		// 不可重试的错误或已达到最大重试次数
		break
	}

	return nil, lastErr
}

// ApiRequestAsyncWithRetry 带重试的异步API请求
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
		var resp []byte
		var attemptCount int

		for i := 0; i <= config.MaxRetries; i++ {
			attemptCount++

			// 检查上下文是否已取消
			select {
			case <-ctx.Done():
				resultChan <- RetryResult{
					Success:      false,
					AttemptCount: attemptCount,
					Err:          ctx.Err(),
				}
				return
			default:
			}

			resp, lastErr = o.ApiRequest(apiServer, buin, appId, encodedAesKey, apiPath, data)

			// 如果成功，返回结果
			if lastErr == nil {
				resultChan <- RetryResult{
					Success:      true,
					Data:         resp,
					AttemptCount: attemptCount,
					Err:          nil,
				}
				return
			}

			// 如果不是最后一次尝试，且错误可重试，则延迟后重试
			if i < config.MaxRetries && config.EnableRetry && isRetryableError(lastErr) {
				delay := calculateRetryDelay(i+1, config)

				select {
				case <-time.After(delay):
					// 继续重试
				case <-ctx.Done():
					resultChan <- RetryResult{
						Success:      false,
						AttemptCount: attemptCount,
						Err:          ctx.Err(),
					}
					return
				}
				continue
			}

			// 不可重试的错误或已达到最大重试次数
			break
		}

		resultChan <- RetryResult{
			Success:      false,
			Data:         nil,
			AttemptCount: attemptCount,
			Err:          lastErr,
		}
	}()

	return resultChan
}

// RetryResult 重试结果
type RetryResult struct {
	Success      bool        // 是否成功
	Data         []byte      // 响应数据
	AttemptCount int         // 尝试次数
	Err          error       // 错误信息
}

// RateLimiter 速率限制器，用于控制API调用频率
type RateLimiter struct {
	mu         sync.Mutex
	tokens     chan struct{}
	ticker     *time.Ticker
	rate       int
	window     time.Duration
}

// NewRateLimiter 创建一个新的速率限制器
// rate: 时间窗口内允许的最大请求数
// window: 时间窗口长度
func NewRateLimiter(rate int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		rate:   rate,
		window: window,
		tokens: make(chan struct{}, rate),
		ticker: time.NewTicker(window / time.Duration(rate)),
	}

	// 预填充所有令牌
	for i := 0; i < rate; i++ {
		rl.tokens <- struct{}{}
	}

	// 启动令牌补充协程
	go rl.refillTokens()

	return rl
}

// refillTokens 定期补充令牌
func (rl *RateLimiter) refillTokens() {
	for range rl.ticker.C {
		select {
		case rl.tokens <- struct{}{}:
			// 成功补充令牌
		default:
			// 令牌桶已满，无需补充
		}
	}
}

// Wait 等待获取令牌，阻塞直到有可用令牌
func (rl *RateLimiter) Wait() {
	<-rl.tokens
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

// Close 关闭速率限制器
func (rl *RateLimiter) Close() {
	rl.ticker.Stop()
}

// DefaultRateLimiter 返回默认的速率限制器
func DefaultRateLimiter() *RateLimiter {
	return NewRateLimiter(DefaultRateLimit, DefaultRateLimitWindow)
}

var (
	httpClient     *http.Client
	httpClientOnce sync.Once
)

// getHTTPClient 获取全局复用的HTTP客户端
func getHTTPClient() *http.Client {
	httpClientOnce.Do(func() {
		tr := &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			// 连接池配置
			MaxIdleConns:        100,              // 最大空闲连接数
			MaxIdleConnsPerHost: 10,               // 每个主机的最大空闲连接数
			IdleConnTimeout:     90 * time.Second, // 空闲连接超时时间
			DisableKeepAlives:   false,            // 启用连接复用
		}
		httpClient = &http.Client{
			Transport: tr,
			Timeout:   30 * time.Second, // 请求超时时间
		}
	})
	return httpClient
}

// YouduApiRequest 通用的有度API请求函数
func (o *tools) ApiRequest(
	apiServer string,
	buin int,
	appId string,
	encodedAesKey string,
	apiPath string,
	data interface{}) ([]byte, error) {

	// 应用全局速率限制
	GetGlobalRateLimiter().Wait()

	// 解码AES密钥
	aesKey, err := Tools.DecodeAESKey(encodedAesKey)
	if err != nil {
		return nil, err
	}

	// 获取访问令牌
	accessToken, err := Tools.GetAccessToken(apiServer, buin, appId, encodedAesKey)
	if err != nil {
		return nil, fmt.Errorf("获取access_token失败: %v", err)
	}

	// 如果 apiPath 包含 ? 就用 & 连接
	var span string = "?"
	if strings.Contains(apiPath, "?") {
		span = "&"
	}
	// 使用全局复用的HTTP客户端
	client := getHTTPClient()
	// 构造请求地址
	url := fmt.Sprintf("%s%s%saccessToken=%s", apiServer, apiPath, span, accessToken)
	var resp *http.Response
	var respErr error
	var postBody string
	// 如果 data 是 nil 就用 GET 请求
	if data == nil {
		resp, respErr = client.Get(url)
		postBody = fmt.Sprintf("GET %s", url)
	} else {
		// 将消息转换为JSON
		msgJSON, err := json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("消息序列化失败: %v", err)
		}

		// 加密消息内容
		encrypt, err := Tools.AesEncrypt(msgJSON, aesKey, appId)
		if err != nil {
			return nil, fmt.Errorf("加密消息内容失败: %v", err)
		}

		// 构造请求体
		reqBody := model.UniApiRequest{
			Buin:    buin,
			AppId:   appId,
			Encrypt: encrypt,
		}

		reqData, err := json.Marshal(reqBody)
		if err != nil {
			return nil, fmt.Errorf("请求数据序列化失败: %v", err)
		}
		resp, respErr = client.Post(
			url,
			"application/json",
			strings.NewReader(string(reqData)),
		)

		//
		postBody = fmt.Sprintf("%s | %s", string(reqData), string(msgJSON))
	}
	if respErr != nil {
		return nil, fmt.Errorf("发送API请求失败: %v", respErr)
	}
	// 确保响应体被完全读取，即使出错也要读取，保证连接可以复用
	defer func() {
		if resp != nil {
			io.Copy(io.Discard, resp.Body) // 读取并丢弃剩余数据
			resp.Body.Close()
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("有度已返回：读取响应body失败: %v", err)
	}

	// 记录原始响应体用于调试（仅在响应为空或解析失败时）
	if len(body) == 0 {
		// 响应体为空，但 HTTP 状态码是 200，可能是服务器返回空响应
		// 这种情况下，认为操作成功
		return nil, nil
	}

	var result model.UniApiResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("有度已返回：解析响应数据失败: %v | %s | %s", err, string(body), postBody)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("有度已返回：API请求失败: %s | %s", result.ErrMsg, postBody)
	}
	// 判断是否有返回的密文字段
	if result.Encrypt != "" {
		// 解密返回的密文
		decrypt, err := Tools.AesDecrypt(result.Encrypt, aesKey, appId)
		if err != nil {
			return nil, fmt.Errorf("有度已返回：解密返回的密文失败: %v", err)
		}
		// 返回解密后的数据
		return decrypt.Data, nil

	}
	// 如果没有密文，直接返回响应数据
	return nil, nil
}
