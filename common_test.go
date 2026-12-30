package youdu

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/woeoio/youdu/model"
)

const (
	testAppID   = "test-app"
	testBuin    = 10086
	testAESKeyS = "MTIzNDU2Nzg5MDEyMzQ1Ng==" // base64("1234567890123456")
)

func testKey(t *testing.T) []byte {
	t.Helper()
	key, err := Tools.DecodeAESKey(testAESKeyS)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func resetTestState() {
	tokenStore.mutex.Lock()
	tokenStore.tokens = make(map[string]*tokenInfo)
	tokenStore.mutex.Unlock()
	SetGlobalRateLimiter(1000, time.Second)
}

type mockAPI struct {
	t          *testing.T
	key        []byte
	appID      string
	server     *httptest.Server
	tokenSeq   int64
	tokenCalls int64
	apiCalls   int64
	mu         sync.Mutex
	handler    func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request)
}

func newMockAPI(t *testing.T, handler func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request)) *mockAPI {
	m := &mockAPI{t: t, key: testKey(t), appID: testAppID, handler: handler}
	m.server = httptest.NewServer(http.HandlerFunc(m.serveHTTP))
	t.Cleanup(m.server.Close)
	return m
}

func (m *mockAPI) serveHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	path := r.URL.Path

	var req model.UniApiRequest
	if len(body) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
	}

	if path == "/cgi/gettoken" {
		self := atomic.AddInt64(&m.tokenSeq, 1)
		atomic.AddInt64(&m.tokenCalls, 1)
		raw, err := Tools.AesDecrypt(req.Encrypt, m.key, m.appID)
		if err != nil {
			m.t.Logf("gettoken decrypt error: %v", err)
			writeJSON(w, map[string]any{"errcode": 100006, "errmsg": "invalid encrypt"})
			return
		}
		// 校验加密内容为时间戳
		var ts int64
		if _, err := fmt.Sscanf(string(raw.Data), "%d", &ts); err != nil {
			m.t.Logf("unexpected token plaintext: %q", raw.Data)
		}
		resp, _ := Tools.AesEncrypt([]byte(fmt.Sprintf(`{"accessToken":"token-%d","expireIn":7200}`, self)), m.key, m.appID)
		writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok", "encrypt": resp})
		return
	}

	call := atomic.AddInt64(&m.apiCalls, 1)
	var plaintext []byte
	if req.Encrypt != "" {
		raw, err := Tools.AesDecrypt(req.Encrypt, m.key, m.appID)
		if err != nil {
			writeJSON(w, map[string]any{"errcode": 100006, "errmsg": "invalid encrypt"})
			return
		}
		plaintext = raw.Data
	}
	m.handler(call, path, r.URL.Query().Get("accessToken"), plaintext, w, r)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (m *mockAPI) writeEncrypted(w http.ResponseWriter, v any) {
	data, _ := json.Marshal(v)
	enc, err := Tools.AesEncrypt(data, m.key, m.appID)
	if err != nil {
		m.t.Fatal(err)
	}
	writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok", "encrypt": enc})
}

func (m *mockAPI) writeAPIError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, map[string]any{"errcode": code, "errmsg": msg})
}

func newTestAppmsg(server string) *Appmsg {
	return &Appmsg{Server: server, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS}
}

func newTestOrg(server string) *Org {
	return &Org{Server: server, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS}
}

func TestAPIRequestSuccessAndDecryptResponse(t *testing.T) {
	resetTestState()
	var gotPlain map[string]any
	var m *mockAPI
	m = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		if path != API_PATH_APP_MSG {
			t.Errorf("unexpected path %s", path)
		}
		if accessToken != "token-1" {
			t.Errorf("unexpected accessToken %q", accessToken)
		}
		if err := json.Unmarshal(plaintext, &gotPlain); err != nil {
			t.Errorf("plaintext not JSON: %v", err)
		}
		m.writeEncrypted(w, map[string]any{"mediaId": "m1"})
	})

	app := newTestAppmsg(m.server.URL)
	if err := app.SendTextMsg("u1|u2", "", "你好"); err != nil {
		t.Fatalf("SendTextMsg: %v", err)
	}
	if gotPlain["msgType"] != "text" || gotPlain["toUser"] != "u1|u2" {
		t.Fatalf("unexpected request plaintext: %#v", gotPlain)
	}
	if got := atomic.LoadInt64(&m.tokenCalls); got != 1 {
		t.Fatalf("token calls = %d, want 1", got)
	}
}

func TestAPIRequestRetryOnInvalidToken(t *testing.T) {
	resetTestState()
	var m *mockAPI
	m = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		if accessToken == "token-1" || call == 1 {
			m.writeAPIError(w, ErrCodeAccessTokenNotExist, "ACCESS_TOKEN不存在")
			return
		}
		if accessToken != "token-2" {
			t.Errorf("second attempt token = %q, want token-2", accessToken)
		}
		m.writeEncrypted(w, map[string]any{"ok": true})
	})
	app := newTestAppmsg(m.server.URL)
	if err := app.SendTextMsg("u1", "", "hi"); err != nil {
		t.Fatalf("expected success after token refresh, got %v", err)
	}
	if tc, ac := atomic.LoadInt64(&m.tokenCalls), atomic.LoadInt64(&m.apiCalls); tc != 2 || ac != 2 {
		t.Fatalf("tokenCalls=%d apiCalls=%d, want 2 and 2", tc, ac)
	}
	// 刷新后的新 token 已缓存：后续调用复用 token-2，不再取 token
	if err := app.SendTextMsg("u1", "", "again"); err != nil {
		t.Fatalf("second send: %v", err)
	}
	if tc := atomic.LoadInt64(&m.tokenCalls); tc != 2 {
		t.Fatalf("expected cached token reuse, tokenCalls=%d", tc)
	}
}

func TestAPIRequestTypedError(t *testing.T) {
	resetTestState()
	var m *mockAPI
	m = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		m.writeAPIError(w, ErrCodeUserNotExist, "用户不存在")
	})
	org := newTestOrg(m.server.URL)
	_, err := org.UserInfoGet("u-missing")
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := AsAPIError(err)
	if !ok {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.Code != ErrCodeUserNotExist || apiErr.Op != "cgi/user/get" {
		t.Fatalf("unexpected APIError: %+v", apiErr)
	}
	if !IsUserNotFound(err) {
		t.Fatal("IsUserNotFound should be true")
	}
	if strings.Contains(err.Error(), plaintextMarker) {
		t.Fatal("error message should not contain request plaintext")
	}
}

const plaintextMarker = "toUser"

func TestUserSaveCreatesWhenNotExist(t *testing.T) {
	resetTestState()
	var created int64
	var m *mockAPI
	m = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		switch path {
		case API_PATH_USER_INFO:
			m.writeAPIError(w, ErrCodeUserNotExist, "用户不存在")
		case API_PATH_USER_CREATE:
			atomic.AddInt64(&created, 1)
			writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok"})
		case API_PATH_USER_UPDATE:
			t.Errorf("should not call update when user does not exist")
			writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok"})
		default:
			t.Errorf("unexpected path %s", path)
			writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok"})
		}
	})
	org := newTestOrg(m.server.URL)
	err := org.UserSave(model.UserInfo{UserId: "new-user", Name: "新人", Dept: []int{1}})
	if err != nil {
		t.Fatalf("UserSave: %v", err)
	}
	if atomic.LoadInt64(&created) != 1 {
		t.Fatalf("create called %d times", created)
	}
}

func TestUserSaveDoesNotSwallowAmbiguousError(t *testing.T) {
	resetTestState()
	var m *mockAPI
	m = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		if path == API_PATH_USER_INFO {
			m.writeAPIError(w, ErrCodeInternalErr, "internal error")
			return
		}
		t.Errorf("should not call %s on ambiguous query error", path)
		writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok"})
	})
	org := newTestOrg(m.server.URL)
	if err := org.UserSave(model.UserInfo{UserId: "u1", Dept: []int{1}}); err == nil {
		t.Fatal("expected error for ambiguous query failure")
	}
}

func TestTokenCacheTTL(t *testing.T) {
	cases := []struct {
		expireIn int
		want     time.Duration
	}{
		{7200, 6900 * time.Second},
		{300, 240 * time.Second},
		{0, 60 * time.Second},
		{1, 5 * time.Second},
	}
	for _, c := range cases {
		if got := tokenCacheTTL(c.expireIn); got != c.want {
			t.Errorf("tokenCacheTTL(%d) = %v, want %v", c.expireIn, got, c.want)
		}
	}
}

func TestRateLimiterContextCancelAndClose(t *testing.T) {
	rl := NewRateLimiter(1, time.Hour) // 令牌很快耗尽
	defer rl.Close()
	if !rl.TryWait() {
		t.Fatal("expected first TryWait to succeed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := rl.WaitContext(ctx); err == nil {
		t.Fatal("expected context deadline error")
	}
	// Close 幂等
	rl.Close()
	rl.Close()
}
