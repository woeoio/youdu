package youdu

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type tokenInfo struct {
	accessToken string
	expireTime  time.Time
}

type tokenCache struct {
	tokens map[string]*tokenInfo
	mutex  sync.RWMutex
}

type tokenRequest struct {
	Buin    int    `json:"buin"`
	AppId   string `json:"appId"`
	Encrypt string `json:"encrypt"`
}

type tokenResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
	Encrypt string `json:"encrypt"`
}

type tokenData struct {
	AccessToken string `json:"accessToken"`
	ExpireIn    int    `json:"expireIn"`
}

var (
	// tokenStore 旧式结构体与 Tools 入口共享的全局 token 缓存
	tokenStore = &tokenCache{
		tokens: make(map[string]*tokenInfo),
	}
)

// generateCacheKey 生成缓存 key
func generateCacheKey(server string, buin int, appId string) string {
	return fmt.Sprintf("%s_%d_%s", strings.TrimRight(server, "/"), buin, appId)
}

func (t *tokenCache) get(key string) (string, bool) {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	if info, exists := t.tokens[key]; exists && info.accessToken != "" && time.Now().Before(info.expireTime) {
		return info.accessToken, true
	}
	return "", false
}

func (t *tokenCache) invalidate(key string) {
	t.mutex.Lock()
	delete(t.tokens, key)
	t.mutex.Unlock()
}

// tokenCacheTTL 计算缓存有效期：提前 300 秒过期；有效期本身很短时按 80% 计算，避免缓存立即过期反复取 token。
func tokenCacheTTL(expireIn int) time.Duration {
	if expireIn <= 0 {
		return 60 * time.Second
	}
	ttl := time.Duration(expireIn) * time.Second
	const advance = 300 * time.Second
	if ttl > 2*advance {
		return ttl - advance
	}
	ttl = ttl * 4 / 5
	if ttl < 5*time.Second {
		ttl = 5 * time.Second
	}
	return ttl
}

func (c *Client) cacheKey() string {
	return generateCacheKey(c.cfg.Server, c.cfg.Buin, c.cfg.AppId)
}

// invalidateToken 使当前客户端的 token 缓存失效。
func (c *Client) invalidateToken() {
	c.tokens().invalidate(c.cacheKey())
}

// waitLimiter 按客户端模式等待限速令牌（独立客户端使用自己的限速器；旧式客户端走全局限速器）。
func (c *Client) waitLimiter(ctx context.Context) error {
	if c.ownLimiter != nil || c.ownTokens == nil {
		return c.limiter().WaitContext(ctx)
	}
	return nil
}

// accessToken 获取有效 accessToken（带缓存、并发去重、限速与 context 支持）。
func (c *Client) accessToken(ctx context.Context) (string, error) {
	ctx = contextOrBackground(ctx)
	store := c.tokens()
	cacheKey := c.cacheKey()

	if token, ok := store.get(cacheKey); ok {
		return token, nil
	}

	store.mutex.Lock()
	defer store.mutex.Unlock()

	// 双重检查，防止在等待锁期间其他 goroutine 已更新 token
	if info, exists := store.tokens[cacheKey]; exists && info.accessToken != "" && time.Now().Before(info.expireTime) {
		return info.accessToken, nil
	}

	aesKey, err := c.key()
	if err != nil {
		return "", err
	}

	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	encrypt, err := Tools.AesEncrypt([]byte(timestamp), aesKey, c.cfg.AppId)
	if err != nil {
		return "", fmt.Errorf("加密请求数据失败: %w", err)
	}
	reqData, err := json.Marshal(tokenRequest{Buin: c.cfg.Buin, AppId: c.cfg.AppId, Encrypt: encrypt})
	if err != nil {
		return "", fmt.Errorf("序列化请求数据失败: %w", err)
	}

	if err := c.waitLimiter(ctx); err != nil {
		return "", err
	}

	url := strings.TrimRight(c.cfg.Server, "/") + "/cgi/gettoken"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(string(reqData)))
	if err != nil {
		return "", fmt.Errorf("构造获取access_token请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http().Do(req)
	if err != nil {
		return "", fmt.Errorf("请求access_token失败: %w", err)
	}
	defer drainAndClose(resp.Body)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应body失败: %w", err)
	}

	var result tokenResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析响应数据失败: %w", err)
	}
	if result.ErrCode != 0 {
		return "", &APIError{Op: "cgi/gettoken", Code: result.ErrCode, Msg: result.ErrMsg}
	}
	if result.Encrypt == "" {
		return "", errors.New("获取access_token失败: 响应缺少 encrypt 字段")
	}

	decrypted, err := Tools.AesDecrypt(result.Encrypt, aesKey, c.cfg.AppId)
	if err != nil {
		return "", fmt.Errorf("解密响应数据失败: %w", err)
	}

	var tokenResp tokenData
	if err := json.Unmarshal(decrypted.Data, &tokenResp); err != nil {
		return "", fmt.Errorf("解析token数据失败: %w", err)
	}
	if tokenResp.AccessToken == "" {
		return "", errors.New("获取access_token失败: 服务端返回空 token")
	}

	store.tokens[cacheKey] = &tokenInfo{
		accessToken: tokenResp.AccessToken,
		expireTime:  time.Now().Add(tokenCacheTTL(tokenResp.ExpireIn)),
	}
	return tokenResp.AccessToken, nil
}

// GetAccessToken 获取有度服务器访问凭证（兼容旧入口，共享全局 token 缓存与全局限速器）
func (o *tools) GetAccessToken(apiServer string, buin int, appId string, encodedAesKey string) (string, error) {
	return clientFromLegacy(apiServer, buin, appId, encodedAesKey).accessToken(context.Background())
}
