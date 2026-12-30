package youdu

import (
	"encoding/json"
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
	tokenStore = &tokenCache{
		tokens: make(map[string]*tokenInfo),
	}
)

// generateCacheKey 生成缓存key
func generateCacheKey(server string, buin int, appId string) string {
	return fmt.Sprintf("%s_%d_%s", strings.TrimRight(server, "/"), buin, appId)
}

// get 读取有效缓存
func (t *tokenCache) get(key string) (string, bool) {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	if info, exists := t.tokens[key]; exists && info.accessToken != "" && time.Now().Before(info.expireTime) {
		return info.accessToken, true
	}
	return "", false
}

// set 写入缓存
func (t *tokenCache) set(key string, token string, ttl time.Duration) {
	t.mutex.Lock()
	t.tokens[key] = &tokenInfo{accessToken: token, expireTime: time.Now().Add(ttl)}
	t.mutex.Unlock()
}

// invalidate 使某个应用的 token 失效（用于 100001/100002 错误后重试）
func (t *tokenCache) invalidate(key string) {
	t.mutex.Lock()
	delete(t.tokens, key)
	t.mutex.Unlock()
}

// invalidateAccessToken 按请求参数失效全局缓存中的 token
func invalidateAccessToken(server string, buin int, appId string) {
	tokenStore.invalidate(generateCacheKey(server, buin, appId))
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

// GetAccessToken 获取有度服务器访问凭证
// 如果凭证在有效期内，直接返回缓存的凭证
// 如果凭证过期或未缓存，则重新获取
func (o *tools) GetAccessToken(apiServer string, buin int, appId string, encodedAesKey string) (string, error) {
	cacheKey := generateCacheKey(apiServer, buin, appId)

	if token, ok := tokenStore.get(cacheKey); ok {
		return token, nil
	}

	// 需要重新获取 token（加写锁防并发重复取）
	tokenStore.mutex.Lock()
	defer tokenStore.mutex.Unlock()

	// 双重检查
	if info, exists := tokenStore.tokens[cacheKey]; exists && info.accessToken != "" && time.Now().Before(info.expireTime) {
		return info.accessToken, nil
	}

	aesKey, err := o.DecodeAESKey(encodedAesKey)
	if err != nil {
		return "", err
	}

	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	encrypt, err := o.AesEncrypt([]byte(timestamp), aesKey, appId)
	if err != nil {
		return "", fmt.Errorf("加密请求数据失败: %w", err)
	}

	reqData, err := json.Marshal(tokenRequest{Buin: buin, AppId: appId, Encrypt: encrypt})
	if err != nil {
		return "", fmt.Errorf("序列化请求数据失败: %w", err)
	}

	// 解码、限速
	GetGlobalRateLimiter().Wait()

	client := getHTTPClient()
	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/cgi/gettoken", strings.TrimRight(apiServer, "/")), strings.NewReader(string(reqData)))
	if err != nil {
		return "", fmt.Errorf("构造获取access_token请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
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

	decrypted, err := o.AesDecrypt(result.Encrypt, aesKey, appId)
	if err != nil {
		return "", fmt.Errorf("解密响应数据失败: %w", err)
	}

	var tokenResp tokenData
	if err := json.Unmarshal(decrypted.Data, &tokenResp); err != nil {
		return "", fmt.Errorf("解析token数据失败: %w", err)
	}
	if tokenResp.AccessToken == "" {
		return "", fmt.Errorf("获取access_token失败: 服务端返回空 token")
	}

	ttl := tokenCacheTTL(tokenResp.ExpireIn)
	tokenStore.tokens[cacheKey] = &tokenInfo{
		accessToken: tokenResp.AccessToken,
		expireTime:  time.Now().Add(ttl),
	}
	return tokenResp.AccessToken, nil
}
