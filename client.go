package youdu

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/woeoio/youdu/model"
)

// Config 创建 Client 的配置。
// Server / Buin / AppId / EncodedAesKey 为必填项：有度服务器地址（如 https://youdu.example.com:7443）、
// 企业号、应用 ID、管理后台应用配置里的 EncodingAESKey。
type Config struct {
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string

	// Timeout 单次 HTTP 请求超时，<=0 时使用 DefaultTimeout（30s）。HTTPClient 非空时忽略。
	Timeout time.Duration
	// HTTPClient 自定义 HTTP 客户端，适合需要代理/连接池定制/自定义超时的场景。非空时优先使用。
	HTTPClient *http.Client
	// TLSConfig 自定义 TLS 配置，为空时默认跳过证书校验（兼容有度私有化常见的自签名证书）。
	// 需要严格校验证书时传入 &tls.Config{MinVersion: tls.VersionTLS12} 或自定义 RootCAs。
	TLSConfig *tls.Config

	// RateLimit 每秒最大请求数，<=0 时默认 5；RateLimitWindow 时间窗口，<=0 时默认 1s。
	RateLimit       int
	RateLimitWindow time.Duration
	// DisableRateLimit 关闭客户端级限速（不建议，有度服务端高频调用会返回系统繁忙）。
	DisableRateLimit bool

	// Retry 重试配置，nil 时使用 DefaultRetryConfig()。仅对网络错误与 5xx / 系统繁忙生效；
	// token 失效（100001/100002）始终会自动刷新重试一次。
	Retry *RetryConfig

	// RawBinary 为 true 时，Media.Download / Avatar.Get / MsgExport.DownloadZip 返回服务端原始密文；
	// 默认 false，SDK 自动解密成真实文件字节。
	RawBinary bool

	// Secret 单点登录（Sso）使用的反向登录密钥，供 Client.SSO() 使用；其他接口不需要。
	Secret string
}

// Client 有度 SDK 客户端：封装配置、HTTP 客户端、token 缓存、限速与重试，按应用隔离，可并发安全使用。
// 使用完毕后如不再使用可调用 Close 释放限速器资源（NewClient 创建的限速器才有需要释放的 goroutine）。
type Client struct {
	cfg        Config
	aesKey     []byte
	httpClient *http.Client
	retry      RetryConfig

	ownLimiter *RateLimiter
	ownTokens  *tokenCache
}

// NewClient 创建独立的有度客户端（拥有独立的 token 缓存与限速器，多企业/多应用互不影响）。
func NewClient(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.Server) == "" {
		return nil, fmt.Errorf("Config.Server 不能为空")
	}
	if cfg.Buin == 0 {
		return nil, fmt.Errorf("Config.Buin 不能为空")
	}
	if strings.TrimSpace(cfg.AppId) == "" {
		return nil, fmt.Errorf("Config.AppId 不能为空")
	}
	if strings.TrimSpace(cfg.EncodedAesKey) == "" {
		return nil, fmt.Errorf("Config.EncodedAesKey 不能为空")
	}
	aesKey, err := Tools.DecodeAESKey(cfg.EncodedAesKey)
	if err != nil {
		return nil, fmt.Errorf("Config.EncodedAesKey 无效: %w", err)
	}
	if len(aesKey) != 16 && len(aesKey) != 24 && len(aesKey) != 32 {
		return nil, fmt.Errorf("Config.EncodedAesKey 解码后长度为 %d，AES 密钥需为 16/24/32 字节", len(aesKey))
	}

	c := &Client{
		cfg:    cfg,
		aesKey: aesKey,
	}

	// HTTP 客户端
	if cfg.HTTPClient != nil {
		c.httpClient = cfg.HTTPClient
	} else {
		timeout := cfg.Timeout
		if timeout <= 0 {
			timeout = DefaultTimeout
		}
		tlsCfg := cfg.TLSConfig
		if tlsCfg == nil {
			tlsCfg = &tls.Config{InsecureSkipVerify: true} // 兼容有度私有化自签证书
		}
		c.httpClient = &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				TLSClientConfig:     tlsCfg,
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		}
	}

	// 重试
	if cfg.Retry != nil {
		c.retry = *cfg.Retry
	} else {
		c.retry = DefaultRetryConfig()
	}

	// 限速器与 token 缓存（独立）
	if !cfg.DisableRateLimit {
		rate := cfg.RateLimit
		if rate <= 0 {
			rate = DefaultRateLimit
		}
		window := cfg.RateLimitWindow
		if window <= 0 {
			window = DefaultRateLimitWindow
		}
		c.ownLimiter = NewRateLimiter(rate, window)
	}
	c.ownTokens = &tokenCache{tokens: make(map[string]*tokenInfo)}

	return c, nil
}

// MustNewClient 与 NewClient 相同，但配置无效时 panic，适合启动期初始化。
func MustNewClient(cfg Config) *Client {
	c, err := NewClient(cfg)
	if err != nil {
		panic(err)
	}
	return c
}

// clientFromLegacy 由旧式模块结构体字段构造客户端：共享全局 token 缓存与全局限速器、全局 HTTP 客户端，
// 不启用自动重试（保持旧行为）。
func clientFromLegacy(server string, buin int, appId, encodedAesKey string) *Client {
	c := &Client{
		cfg: Config{Server: server, Buin: buin, AppId: appId, EncodedAesKey: encodedAesKey},
	}
	if key, err := Tools.DecodeAESKey(encodedAesKey); err == nil {
		c.aesKey = key
	}
	c.httpClient = getHTTPClient()
	c.retry = RetryConfig{} // 旧入口默认不自动重试
	return c
}

// Close 释放客户端持有的限速器 goroutine（幂等）。使用全局共享状态（旧式结构体）时无需调用。
func (c *Client) Close() {
	if c == nil || c.ownLimiter == nil {
		return
	}
	c.ownLimiter.Close()
}

// Config 返回客户端当前配置的副本。
func (c *Client) Config() Config {
	return c.cfg
}

func (c *Client) limiter() *RateLimiter {
	if c.ownLimiter != nil {
		return c.ownLimiter
	}
	return GetGlobalRateLimiter()
}

func (c *Client) tokens() *tokenCache {
	if c.ownTokens != nil {
		return c.ownTokens
	}
	return tokenStore
}

func (c *Client) http() *http.Client {
	if c.httpClient != nil {
		return c.httpClient
	}
	return getHTTPClient()
}

// key 返回 AES 原始密钥（旧式结构体构造的客户端按需解码）。
func (c *Client) key() ([]byte, error) {
	if c.aesKey != nil {
		return c.aesKey, nil
	}
	return Tools.DecodeAESKey(c.cfg.EncodedAesKey)
}

func (c *Client) encryptString(plain []byte) (string, error) {
	key, err := c.key()
	if err != nil {
		return "", err
	}
	return Tools.AesEncrypt(plain, key, c.cfg.AppId)
}

func (c *Client) decryptString(enc string) ([]byte, error) {
	key, err := c.key()
	if err != nil {
		return nil, err
	}
	msg, err := Tools.AesDecrypt(enc, key, c.cfg.AppId)
	if err != nil {
		return nil, err
	}
	return msg.Data, nil
}

func (c *Client) decryptBinary(data []byte) ([]byte, error) {
	key, err := c.key()
	if err != nil {
		return nil, err
	}
	return DecryptBinary(data, key, c.cfg.AppId)
}

// httpResult 一次 HTTP 请求的原始结果。
type httpResult struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// normalizeAPIPath 确保路径以 / 开头。
func normalizeAPIPath(p string) string {
	if p == "" {
		return "/"
	}
	if !strings.HasPrefix(p, "/") {
		return "/" + p
	}
	return p
}

// opName 取接口操作名（去掉前导斜杠与查询串），用于 APIError.Op。
func opName(apiPath string) string {
	p := strings.SplitN(normalizeAPIPath(apiPath), "?", 2)[0]
	return strings.TrimPrefix(p, "/")
}

// buildURL 拼接带 accessToken 的请求地址。
func (c *Client) buildURL(apiPath, accessToken string) string {
	base := strings.TrimRight(c.cfg.Server, "/")
	sep := "?"
	if strings.Contains(apiPath, "?") {
		sep = "&"
	}
	return base + apiPath + sep + "accessToken=" + url.QueryEscape(accessToken)
}

// doHTTP 执行单次 HTTP 请求并读取完整响应体。
func (c *Client) doHTTP(ctx context.Context, method, fullURL string, body []byte, contentType string) (*httpResult, error) {
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, fullURL, rdr)
	if err != nil {
		return nil, fmt.Errorf("构造请求失败: %w", err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, fmt.Errorf("发送API请求失败: %w", err)
	}
	defer drainAndClose(resp.Body)
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应body失败: %w", err)
	}
	return &httpResult{StatusCode: resp.StatusCode, Header: resp.Header, Body: data}, nil
}

// looksLikeJSON 粗略判断响应是否为 JSON 对象（有度错误响应/正常响应均以此开头）。
func looksLikeJSON(res *httpResult) bool {
	ct := strings.ToLower(res.Header.Get("Content-Type"))
	if strings.Contains(ct, "application/json") {
		return true
	}
	b := bytes.TrimSpace(res.Body)
	return len(b) > 0 && b[0] == '{'
}

// parseAPIErrorFromResult 尝试把响应体解析为有度错误响应；需要时返回 *APIError。
func parseAPIErrorFromResult(res *httpResult, op string) *APIError {
	if res == nil || len(res.Body) == 0 || !looksLikeJSON(res) {
		return nil
	}
	var env model.UniApiResponse
	if err := json.Unmarshal(bytes.TrimSpace(res.Body), &env); err != nil {
		return nil
	}
	if env.ErrCode != 0 {
		return &APIError{Op: op, Code: env.ErrCode, Msg: env.ErrMsg}
	}
	return nil
}

// sendOnce 带上下文、限速与（可选）瞬态重试的单轮请求，不含 token 失效重试。
func (c *Client) sendTransientRetry(ctx context.Context, method, apiPath string, body []byte, contentType string) (*httpResult, error) {
	apiPath = normalizeAPIPath(apiPath)
	op := opName(apiPath)
	retry := c.retry
	var lastErr error

	for attempt := 0; ; attempt++ {
		token, err := c.accessToken(ctx)
		if err != nil {
			return nil, err
		}
		if err := c.waitLimiter(ctx); err != nil {
			return nil, err
		}

		res, err := c.doHTTP(ctx, method, c.buildURL(apiPath, token), body, contentType)
		if err != nil {
			lastErr = err
		} else if res.StatusCode >= 500 {
			lastErr = fmt.Errorf("有度接口 %s 返回 HTTP %d: %s", op, res.StatusCode, truncateForLog(res.Body, 200))
		} else if apiErr := parseAPIErrorFromResult(res, op); apiErr != nil && isRetryableError(apiErr) {
			lastErr = apiErr
		} else {
			return res, nil
		}

		if attempt < retry.MaxRetries && retry.EnableRetry && ctx.Err() == nil && isRetryableError(lastErr) {
			if err := sleepWithContext(ctx, calculateRetryDelay(attempt+1, retry)); err != nil {
				return nil, err
			}
			continue
		}
		return nil, lastErr
	}
}

// send 执行带 accessToken 的请求：自动限速、按配置重试，并在 token 失效（100001/100002）时清缓存重试一次。
func (c *Client) send(ctx context.Context, method, apiPath string, body []byte, contentType string) (*httpResult, error) {
	ctx = contextOrBackground(ctx)
	apiPath = normalizeAPIPath(apiPath)
	op := opName(apiPath)

	for tokenAttempt := 0; tokenAttempt < 2; tokenAttempt++ {
		res, err := c.sendTransientRetry(ctx, method, apiPath, body, contentType)
		if err != nil {
			return nil, err
		}
		if tokenAttempt == 0 {
			if apiErr := parseAPIErrorFromResult(res, op); apiErr != nil && apiErr.IsTokenInvalid() {
				c.invalidateToken()
				continue
			}
		}
		return res, nil
	}
	return nil, &APIError{Op: op, Code: ErrCodeAccessTokenNotExist, Msg: "accessToken 失效且刷新重试后仍失败"}
}

// publicSend 发送不需要 accessToken 的公开接口请求（如 SSO 反向登录、identify），仅限速 + 瞬态重试。
func (c *Client) publicSend(ctx context.Context, method, apiPath string, body []byte, contentType string) (*httpResult, error) {
	ctx = contextOrBackground(ctx)
	apiPath = normalizeAPIPath(apiPath)
	fullURL := strings.TrimRight(c.cfg.Server, "/") + apiPath

	var lastErr error
	for attempt := 0; ; attempt++ {
		if err := c.waitLimiter(ctx); err != nil {
			return nil, err
		}
		res, err := c.doHTTP(ctx, method, fullURL, body, contentType)
		if err != nil {
			lastErr = err
		} else if res.StatusCode >= 500 {
			lastErr = fmt.Errorf("有度接口 %s 返回 HTTP %d: %s", opName(apiPath), res.StatusCode, truncateForLog(res.Body, 200))
		} else {
			return res, nil
		}
		if attempt < c.retry.MaxRetries && c.retry.EnableRetry && ctx.Err() == nil && isRetryableError(lastErr) {
			if err := sleepWithContext(ctx, calculateRetryDelay(attempt+1, c.retry)); err != nil {
				return nil, err
			}
			continue
		}
		return nil, lastErr
	}
}

// standardBody 构造标准有度请求体 {buin, appId, encrypt}。
func (c *Client) standardBody(data any) ([]byte, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("请求数据序列化失败: %w", err)
	}
	enc, err := c.encryptString(raw)
	if err != nil {
		return nil, fmt.Errorf("加密请求数据失败: %w", err)
	}
	body, err := json.Marshal(model.UniApiRequest{Buin: c.cfg.Buin, AppId: c.cfg.AppId, Encrypt: enc})
	if err != nil {
		return nil, fmt.Errorf("请求数据序列化失败: %w", err)
	}
	return body, nil
}

// decodeAPIResult 解析标准响应外层并解密业务数据；无业务数据时返回 nil, nil。
func (c *Client) decodeAPIResult(res *httpResult, op string) ([]byte, error) {
	body := bytes.TrimSpace(res.Body)
	if len(body) == 0 {
		if res.StatusCode >= 400 {
			return nil, fmt.Errorf("有度接口 %s 返回 HTTP %d（空响应）", op, res.StatusCode)
		}
		return nil, nil
	}
	var env model.UniApiResponse
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("解析响应数据失败（HTTP %d，body=%s）: %w", res.StatusCode, truncateForLog(body, 256), err)
	}
	if env.ErrCode != 0 {
		return nil, &APIError{Op: op, Code: env.ErrCode, Msg: env.ErrMsg}
	}
	if env.Encrypt == "" {
		if res.StatusCode >= 400 {
			return nil, fmt.Errorf("有度接口 %s 返回 HTTP %d", op, res.StatusCode)
		}
		return nil, nil
	}
	data, err := c.decryptString(env.Encrypt)
	if err != nil {
		return nil, fmt.Errorf("解密响应密文失败（%s）: %w", op, err)
	}
	return data, nil
}

// apiCall 调用标准有度 API（data == nil 为 GET，否则 POST JSON 并加密），返回解密后的业务数据。
func (c *Client) apiCall(ctx context.Context, apiPath string, data any) ([]byte, error) {
	ctx = contextOrBackground(ctx)
	apiPath = normalizeAPIPath(apiPath)
	op := opName(apiPath)

	var body []byte
	method := http.MethodGet
	if data != nil {
		var err error
		body, err = c.standardBody(data)
		if err != nil {
			return nil, err
		}
		method = http.MethodPost
	}
	res, err := c.send(ctx, method, apiPath, body, "application/json")
	if err != nil {
		return nil, err
	}
	return c.decodeAPIResult(res, op)
}

// withRetryDisabled 返回共享连接与状态的浅拷贝客户端，禁用客户端内置瞬态重试（由调用方控制重试循环）。
func (c *Client) withRetryDisabled() *Client {
	clone := *c
	clone.retry = RetryConfig{}
	return &clone
}

// apiCallWithRetry 按显式 RetryConfig 重试调用标准 API，返回业务数据与实际尝试次数。
// 客户端内置重试被关闭，避免与配置重试叠加；token 失效刷新仍由 send 处理。
func (c *Client) apiCallWithRetry(ctx context.Context, apiPath string, data any, config RetryConfig) ([]byte, int, error) {
	ctx = contextOrBackground(ctx)
	base := c.withRetryDisabled()
	attempts := 0
	var lastErr error
	for i := 0; i <= config.MaxRetries; i++ {
		attempts++
		resp, err := base.apiCall(ctx, apiPath, data)
		if err == nil {
			return resp, attempts, nil
		}
		lastErr = err
		if i < config.MaxRetries && config.EnableRetry && isRetryableError(err) {
			if err := sleepWithContext(ctx, calculateRetryDelay(i+1, config)); err != nil {
				return nil, attempts, err
			}
			continue
		}
		break
	}
	return nil, attempts, lastErr
}

// postJSON 发送自定义 JSON 请求体（如 app_id + msg_encrypt 格式），返回响应外层解析结果。
func (c *Client) postJSON(ctx context.Context, apiPath string, payload any) (*httpResult, string, error) {
	ctx = contextOrBackground(ctx)
	apiPath = normalizeAPIPath(apiPath)
	op := opName(apiPath)
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, op, fmt.Errorf("请求数据序列化失败: %w", err)
	}
	res, err := c.send(ctx, http.MethodPost, apiPath, raw, "application/json")
	if err != nil {
		return nil, op, err
	}
	return res, op, nil
}

// decodeBinaryResponse 处理下载类接口响应：识别 JSON 错误响应；默认自动解密二进制密文。
func (c *Client) decodeBinaryResponse(res *httpResult, op string) ([]byte, error) {
	if looksLikeJSON(res) {
		if apiErr := parseAPIErrorFromResult(res, op); apiErr != nil {
			return nil, apiErr
		}
		body := bytes.TrimSpace(res.Body)
		var env model.UniApiResponse
		if err := json.Unmarshal(body, &env); err == nil && env.ErrCode == 0 {
			return nil, fmt.Errorf("有度接口 %s 返回了 JSON 而不是文件数据", op)
		}
		return nil, fmt.Errorf("有度接口 %s 返回了无法识别的 JSON 响应（HTTP %d）", op, res.StatusCode)
	}
	if len(res.Body) == 0 {
		return nil, fmt.Errorf("有度接口 %s 返回空响应（HTTP %d）", op, res.StatusCode)
	}
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("有度接口 %s 返回 HTTP %d: %s", op, res.StatusCode, truncateForLog(res.Body, 200))
	}
	if c.cfg.RawBinary {
		return res.Body, nil
	}
	plain, err := c.decryptBinary(res.Body)
	if err != nil {
		return nil, fmt.Errorf("解密有度接口 %s 返回的二进制数据失败: %w", op, err)
	}
	return plain, nil
}

// getHTTPClient 获取全局复用的默认 HTTP 客户端（旧式结构体 与 Tools 入口使用）。
var (
	httpClient     *http.Client
	httpClientOnce sync.Once
)

func getHTTPClient() *http.Client {
	httpClientOnce.Do(func() {
		tr := &http.Transport{
			TLSClientConfig:     &tls.Config{InsecureSkipVerify: true},
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
			DisableKeepAlives:   false,
		}
		httpClient = &http.Client{
			Transport: tr,
			Timeout:   DefaultTimeout,
		}
	})
	return httpClient
}

// sleepWithContext 可被 context 取消的等待。
func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func contextOrBackground(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

/* ---------------- Client 的子模块入口（绑定到该 Client 的独立状态） ---------------- */

// Org 返回绑定当前 Client 的组织架构模块。
func (c *Client) Org() *Org {
	return &Org{Desc: "youdu org", Server: c.cfg.Server, Buin: c.cfg.Buin, AppId: c.cfg.AppId, EncodedAesKey: c.cfg.EncodedAesKey, bound: c}
}

// AppMsg 返回绑定当前 Client 的应用消息模块。
func (c *Client) AppMsg() *Appmsg {
	return &Appmsg{Desc: "youdu appmsg", Server: c.cfg.Server, Buin: c.cfg.Buin, AppId: c.cfg.AppId, EncodedAesKey: c.cfg.EncodedAesKey, bound: c}
}

// Session 返回绑定当前 Client 的会话模块。
func (c *Client) Session() *SessionMsg {
	return &SessionMsg{Desc: "youdu session", Server: c.cfg.Server, Buin: c.cfg.Buin, AppId: c.cfg.AppId, EncodedAesKey: c.cfg.EncodedAesKey, bound: c}
}

// Media 返回绑定当前 Client 的素材模块。
func (c *Client) Media() *Media {
	return &Media{Desc: "youdu media", Server: c.cfg.Server, Buin: c.cfg.Buin, AppId: c.cfg.AppId, EncodedAesKey: c.cfg.EncodedAesKey, bound: c}
}

// Avatar 返回绑定当前 Client 的头像模块。
func (c *Client) Avatar() *Avatar {
	return &Avatar{Desc: "youdu avatar", Server: c.cfg.Server, Buin: c.cfg.Buin, AppId: c.cfg.AppId, EncodedAesKey: c.cfg.EncodedAesKey, bound: c}
}

// PopWindow 返回绑定当前 Client 的弹窗模块。
func (c *Client) PopWindow() *PopWindowMsg {
	return &PopWindowMsg{Desc: "youdu popwindow", Server: c.cfg.Server, Buin: c.cfg.Buin, AppId: c.cfg.AppId, EncodedAesKey: c.cfg.EncodedAesKey, bound: c}
}

// Badge 返回绑定当前 Client 的角标模块。
func (c *Client) Badge() *Badge {
	return &Badge{Desc: "youdu badge", Server: c.cfg.Server, Buin: c.cfg.Buin, AppId: c.cfg.AppId, EncodedAesKey: c.cfg.EncodedAesKey, bound: c}
}

// MsgExport 返回绑定当前 Client 的消息导出模块。
func (c *Client) MsgExport() *MsgExport {
	return &MsgExport{Desc: "youdu msgExport", Server: c.cfg.Server, Buin: c.cfg.Buin, AppId: c.cfg.AppId, EncodedAesKey: c.cfg.EncodedAesKey, bound: c}
}

// ThirdAuth 返回绑定当前 Client 的第三方认证模块。
func (c *Client) ThirdAuth() *ThirdAuth {
	return &ThirdAuth{Desc: "youdu thirdAuth", Server: c.cfg.Server, Buin: c.cfg.Buin, AppId: c.cfg.AppId, EncodedAesKey: c.cfg.EncodedAesKey, bound: c}
}

// OrgReplace 返回绑定当前 Client 的全量覆盖模块。
func (c *Client) OrgReplace() *OrgReplace {
	return &OrgReplace{Desc: "youdu orgReplace", Server: c.cfg.Server, Buin: c.cfg.Buin, AppId: c.cfg.AppId, EncodedAesKey: c.cfg.EncodedAesKey, bound: c}
}

// SSO 返回绑定当前 Client 的单点登录模块。
func (c *Client) SSO() *Sso {
	return &Sso{Desc: "youdu sso", Server: c.cfg.Server, Buin: c.cfg.Buin, Secret: c.cfg.Secret, bound: c}
}
