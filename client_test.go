package youdu

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/woeoio/youdu/model"
)

func TestNewClientValidation(t *testing.T) {
	valid := Config{
		Server:           "https://youdu.example.com",
		Buin:             testBuin,
		AppId:            testAppID,
		EncodedAesKey:    testAESKeyS,
		DisableRateLimit: true,
	}
	cases := []struct {
		name    string
		mutate  func(*Config)
		wantErr bool
	}{
		{"valid", func(c *Config) {}, false},
		{"empty server", func(c *Config) { c.Server = "  " }, true},
		{"zero buin", func(c *Config) { c.Buin = 0 }, true},
		{"empty appId", func(c *Config) { c.AppId = "" }, true},
		{"empty key", func(c *Config) { c.EncodedAesKey = "" }, true},
		{"invalid base64 key", func(c *Config) { c.EncodedAesKey = "!!!notbase64!!!" }, true},
		{"key too short", func(c *Config) { c.EncodedAesKey = "MTIzNDU2Nzg=" }, true}, // "12345678"
	}
	for _, tc := range cases {
		cfg := valid
		tc.mutate(&cfg)
		c, err := NewClient(cfg)
		if tc.wantErr {
			if err == nil {
				t.Errorf("%s: expected error, got nil", tc.name)
				c.Close()
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", tc.name, err)
		}
		if c.Config().Server != valid.Server || c.Config().Buin != testBuin {
			t.Errorf("%s: Config() mismatch: %+v", tc.name, c.Config())
		}
		c.Close()
		c.Close() // 幂等
	}
}

func TestClientIsolation(t *testing.T) {
	resetTestState()
	var m1, m2 *mockAPI
	m1 = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		m1.writeEncrypted(w, map[string]any{"ok": true})
	})
	m2 = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		m2.writeEncrypted(w, map[string]any{"ok": true})
	})
	makeClient := func(server string) *Client {
		c, err := NewClient(Config{
			Server: server, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS,
			DisableRateLimit: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	c1, c2 := makeClient(m1.server.URL), makeClient(m2.server.URL)
	defer c1.Close()

	if err := c1.AppMsg().SendTextMsg("u1", "", "hi"); err != nil {
		t.Fatalf("c1 send: %v", err)
	}
	if err := c2.AppMsg().SendTextMsg("u1", "", "hi"); err != nil {
		t.Fatalf("c2 send: %v", err)
	}
	// 两个独立客户端各自取了一次 token，互不共享
	if tc1, tc2 := atomic.LoadInt64(&m1.tokenCalls), atomic.LoadInt64(&m2.tokenCalls); tc1 != 1 || tc2 != 1 {
		t.Fatalf("token calls m1=%d m2=%d, want 1 and 1", tc1, tc2)
	}
	c1.Close()
	// c1 关闭不影响 c2
	if err := c2.AppMsg().SendTextMsg("u1", "", "again"); err != nil {
		t.Fatalf("c2 send after c1.Close: %v", err)
	}
	if tc2 := atomic.LoadInt64(&m2.tokenCalls); tc2 != 1 {
		t.Fatalf("c2 should reuse its own cached token, tokenCalls=%d", tc2)
	}
	c2.Close()
}

func TestClientModulesSendAndDecode(t *testing.T) {
	resetTestState()
	var sentPlain []byte
	var deptCreatePlain []byte
	var m *mockAPI
	m = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		switch path {
		case API_PATH_APP_MSG:
			sentPlain = append([]byte(nil), plaintext...)
			m.writeEncrypted(w, map[string]any{"ok": true})
		case API_PATH_DEPT_CREATE:
			deptCreatePlain = append([]byte(nil), plaintext...)
			m.writeEncrypted(w, map[string]any{"id": 42})
		case API_PATH_USER_INFO:
			m.writeAPIError(w, ErrCodeUserNotExist, "用户不存在")
		default:
			t.Errorf("unexpected path %s", path)
			writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok"})
		}
	})
	c, err := NewClient(Config{
		Server: m.server.URL, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS,
		DisableRateLimit: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if err := c.AppMsg().SendTextMsg("u1|u2", "", "hello"); err != nil {
		t.Fatalf("SendTextMsg: %v", err)
	}
	var gotMsg map[string]any
	if err := json.Unmarshal(sentPlain, &gotMsg); err != nil {
		t.Fatalf("request plaintext not JSON: %v", err)
	}
	if gotMsg["msgType"] != "text" || gotMsg["toUser"] != "u1|u2" {
		t.Fatalf("unexpected app msg plaintext: %s", sentPlain)
	}

	id, err := c.Org().DepartmentCreate(model.DepartmentInfo{Name: "研发部", ParentId: 1})
	if err != nil {
		t.Fatalf("DepartmentCreate: %v", err)
	}
	if id != 42 {
		t.Fatalf("DepartmentCreate id = %d, want 42", id)
	}
	if !strings.Contains(string(deptCreatePlain), "研发部") {
		t.Fatalf("unexpected dept create plaintext: %s", deptCreatePlain)
	}

	_, err = c.Org().UserInfoGet("u-missing")
	if !IsUserNotFound(err) {
		t.Fatalf("expected IsUserNotFound, got %v", err)
	}
}

func encryptBinaryAsFile(t *testing.T, plain, key []byte, appID string) []byte {
	t.Helper()
	for i := 0; i < 1000; i++ {
		enc, err := EncryptBinary(plain, key, appID)
		if err != nil {
			t.Fatal(err)
		}
		// decodeBinaryResponse 以首个字节 '{' 粗略判断 JSON 错误响应，避免密文偶然撞上
		if len(enc) > 0 && enc[0] != '{' {
			return enc
		}
	}
	t.Fatal("failed to produce non-JSON-looking binary ciphertext")
	return nil
}

func TestClientBinaryDownloadsAutoDecryptAndRawBinary(t *testing.T) {
	resetTestState()
	fileData := []byte("hello-media-file-bytes")
	avatarData := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3}
	zipData := []byte("PK\x03\x04fake-zip-content")

	var m *mockAPI
	m = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		switch path {
		case API_PATH_MEDIA_GET:
			var req struct {
				MediaId string `json:"mediaId"`
			}
			if err := json.Unmarshal(plaintext, &req); err != nil || req.MediaId != "m1" {
				t.Errorf("unexpected media/get plaintext: %s", plaintext)
			}
			infoEnc, _ := Tools.AesEncrypt([]byte(`{"name":"a.txt","size":21}`), m.key, m.appID)
			w.Header().Set("encrypt", infoEnc)
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(encryptBinaryAsFile(t, fileData, m.key, m.appID))
		case API_PATH_AVATAR_GET:
			if r.URL.Query().Get("userId") != "u1" || r.URL.Query().Get("size") != "1" {
				t.Errorf("unexpected avatar/get query: %s", r.URL.RawQuery)
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(encryptBinaryAsFile(t, avatarData, m.key, m.appID))
		case API_PATH_MSG_DOWNLOAD_ZIP:
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(encryptBinaryAsFile(t, zipData, m.key, m.appID))
		default:
			t.Errorf("unexpected path %s", path)
		}
	})

	cfg := Config{
		Server: m.server.URL, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS,
		DisableRateLimit: true,
	}
	c, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	got, info, err := c.Media().Download("m1")
	if err != nil {
		t.Fatalf("Media.Download: %v", err)
	}
	if !bytes.Equal(got, fileData) {
		t.Fatalf("Media.Download bytes mismatch: %q", got)
	}
	if info.Name != "a.txt" || info.Size != 21 {
		t.Fatalf("unexpected media info: %+v", info)
	}

	av, err := c.Avatar().Get("u1", 1)
	if err != nil {
		t.Fatalf("Avatar.Get: %v", err)
	}
	if !bytes.Equal(av, avatarData) {
		t.Fatalf("Avatar.Get bytes mismatch: %v", av)
	}

	zipBytes, err := c.MsgExport().DownloadZip("f1")
	if err != nil {
		t.Fatalf("MsgExport.DownloadZip: %v", err)
	}
	if !bytes.Equal(zipBytes, zipData) {
		t.Fatalf("DownloadZip bytes mismatch: %q", zipBytes)
	}

	// RawBinary=true 返回原始密文，可用 DecryptBinary 手动解密
	rawCfg := cfg
	rawCfg.RawBinary = true
	rc, err := NewClient(rawCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	raw, rawInfo, err := rc.Media().Download("m1")
	if err != nil {
		t.Fatalf("raw Media.Download: %v", err)
	}
	if bytes.Equal(raw, fileData) {
		t.Fatal("RawBinary=true should return ciphertext, not plaintext")
	}
	if rawInfo.Name != "a.txt" {
		t.Fatalf("raw download should still decrypt header info, got %+v", rawInfo)
	}
	dec, err := DecryptBinary(raw, testKey(t), testAppID)
	if err != nil {
		t.Fatalf("DecryptBinary(raw): %v", err)
	}
	if !bytes.Equal(dec, fileData) {
		t.Fatalf("DecryptBinary(raw) mismatch: %q", dec)
	}
}

func TestClientPopWindowBadgeAndSSO(t *testing.T) {
	resetTestState()
	key := testKey(t)
	var popSeen, badgeSeen int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/cgi/gettoken":
			enc, _ := Tools.AesEncrypt([]byte(`{"accessToken":"tok-1","expireIn":7200}`), key, testAppID)
			writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok", "encrypt": enc})
		case API_PATH_POP_WINDOW, API_PATH_SET_NOTICE:
			var req struct {
				AppId      string `json:"app_id"`
				MsgEncrypt string `json:"msg_encrypt"`
			}
			if err := json.Unmarshal(body, &req); err != nil {
				t.Errorf("bad body on %s: %s", r.URL.Path, body)
				writeJSON(w, map[string]any{"errcode": 100006, "errmsg": "bad body"})
				return
			}
			if req.AppId != testAppID {
				t.Errorf("app_id = %q, want %q", req.AppId, testAppID)
			}
			msg, err := Tools.AesDecrypt(req.MsgEncrypt, key, testAppID)
			if err != nil {
				t.Errorf("decrypt msg_encrypt: %v", err)
				writeJSON(w, map[string]any{"errcode": 100006, "errmsg": "bad encrypt"})
				return
			}
			if r.URL.Path == API_PATH_POP_WINDOW {
				atomic.AddInt64(&popSeen, 1)
				var payload model.PopWindowReq
				_ = json.Unmarshal(msg.Data, &payload)
				if payload.ToUser != "u1" || payload.PopWindow.Title != "提醒" {
					t.Errorf("unexpected popwindow payload: %s", msg.Data)
				}
			} else {
				atomic.AddInt64(&badgeSeen, 1)
				var payload model.SetNoticeReq
				_ = json.Unmarshal(msg.Data, &payload)
				if payload.Account != "u1" || payload.Count != 3 {
					t.Errorf("unexpected badge payload: %s", msg.Data)
				}
			}
			writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok"})
		case "/cgi/auth/reverseLoginToken":
			if r.Method != http.MethodPost {
				t.Errorf("reverseLoginToken method = %s, want POST", r.Method)
			}
			var req map[string]string
			_ = json.Unmarshal(body, &req)
			if req["secret"] != "s3cr3t" || req["account"] != "u1" {
				t.Errorf("unexpected reverseLoginToken req: %s", body)
				writeJSON(w, map[string]any{"status": map[string]any{"code": 1001, "message": "bad secret"}})
				return
			}
			writeJSON(w, map[string]any{"status": map[string]any{"code": 0}, "token": "tok123"})
		case "/cgi/identify":
			if r.URL.Query().Get("token") != "tok123" {
				t.Errorf("identify token = %q", r.URL.Query().Get("token"))
			}
			writeJSON(w, map[string]any{
				"status":   map[string]any{"code": 0},
				"userInfo": map[string]any{"account": "u1", "chsName": "张三"},
			})
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c, err := NewClient(Config{
		Server: srv.URL, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS,
		Secret: "s3cr3t", DisableRateLimit: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if err := c.PopWindow().Send("u1", "", model.PopWindow{Title: "提醒", URL: "https://example.com"}); err != nil {
		t.Fatalf("PopWindow.Send: %v", err)
	}
	if err := c.Badge().Set("u1", 3, "3条新消息"); err != nil {
		t.Fatalf("Badge.Set: %v", err)
	}
	if atomic.LoadInt64(&popSeen) != 1 || atomic.LoadInt64(&badgeSeen) != 1 {
		t.Fatalf("popSeen=%d badgeSeen=%d, want 1 and 1", popSeen, badgeSeen)
	}

	link, err := c.SSO().GetLoginLink("u1")
	if err != nil {
		t.Fatalf("SSO.GetLoginLink: %v", err)
	}
	if link != "yd://login?action=reverseLogin&token=tok123" {
		t.Fatalf("unexpected login link: %q", link)
	}
	ui, err := c.SSO().GetUserInfoByToken("tok123")
	if err != nil {
		t.Fatalf("SSO.GetUserInfoByToken: %v", err)
	}
	if ui == nil || ui.Account != "u1" || ui.ChsName != "张三" {
		t.Fatalf("unexpected user info: %+v", ui)
	}

	// 旧式 Sso 结构体兼容
	legacy := &Sso{Server: srv.URL, Buin: testBuin, Secret: "s3cr3t"}
	if _, err := legacy.GetLoginLink("u1"); err != nil {
		t.Fatalf("legacy Sso.GetLoginLink: %v", err)
	}
	// 空参数校验
	if _, err := c.SSO().GetLoginLink(""); err == nil {
		t.Fatal("expected error for empty userId")
	}
	if err := c.PopWindow().Send("", "", model.PopWindow{Title: "t"}); err == nil {
		t.Fatal("expected error when toUser/toDept both empty")
	}
}

func TestClientContextCancel(t *testing.T) {
	resetTestState()
	m := newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})
	c, err := NewClient(Config{
		Server: m.server.URL, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS,
		DisableRateLimit: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	err = c.AppMsg().WithContext(ctx).SendTextMsg("u1", "", "hi")
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !errors.Is(err, context.DeadlineExceeded) && !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Fatalf("expected context deadline error, got: %v", err)
	}
}

func TestClientRetryWithConfigAndAsync(t *testing.T) {
	resetTestState()
	var createCalls int64
	var m *mockAPI
	m = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		if path != API_PATH_DEPT_CREATE {
			t.Errorf("unexpected path %s", path)
			writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok"})
			return
		}
		if atomic.AddInt64(&createCalls, 1) <= 2 {
			http.Error(w, "system busy", http.StatusInternalServerError)
			return
		}
		m.writeEncrypted(w, map[string]any{"id": 7})
	})
	c, err := NewClient(Config{
		Server: m.server.URL, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS,
		DisableRateLimit: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	cfg := RetryConfig{
		MaxRetries:           3,
		InitialRetryInterval: time.Millisecond,
		MaxRetryInterval:     5 * time.Millisecond,
		EnableRetry:          true,
	}
	id, err := c.Org().DepartmentCreateWithRetry(model.DepartmentInfo{Name: "研发部", ParentId: 1}, cfg)
	if err != nil {
		t.Fatalf("DepartmentCreateWithRetry: %v", err)
	}
	if id != 7 {
		t.Fatalf("id = %d, want 7", id)
	}
	if got := atomic.LoadInt64(&createCalls); got != 3 {
		t.Fatalf("create calls = %d, want 3 (2 failures + 1 success)", got)
	}

	// 异步版本：重置计数，同样需要重试 2 次后成功
	atomic.StoreInt64(&createCalls, 0)
	res := <-c.Org().DepartmentCreateAsync(context.Background(), model.DepartmentInfo{Name: "市场部", ParentId: 1}, cfg)
	if !res.Success || res.Id != 7 || res.AttemptCount != 3 || res.Err != nil {
		t.Fatalf("async result = %+v, want success id=7 attempts=3", res)
	}

	// 已取消的 context 不应继续重试
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	atomic.StoreInt64(&createCalls, 0)
	res = <-c.Org().DepartmentCreateAsync(ctx, model.DepartmentInfo{Name: "取消部", ParentId: 1}, cfg)
	if res.Success || res.Err == nil {
		t.Fatalf("expected async failure on canceled context, got %+v", res)
	}
	if got := atomic.LoadInt64(&createCalls); got > 1 {
		t.Fatalf("canceled context should not retry, calls=%d", got)
	}
}

func TestThirdAuthDecodeAuthDataExportedType(t *testing.T) {
	enc, err := Tools.AesEncrypt([]byte(`{"fromUser":"fakeacc","createTime":1348831860,"packageId":"1234567890","msgType":"auth","passwd":"pw"}`), testKey(t), testAppID)
	if err != nil {
		t.Fatal(err)
	}
	ta := &ThirdAuth{Server: "http://unused", Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS}
	var data ThirdAuthData
	data, err = ta.DecodeAuthData(enc)
	if err != nil {
		t.Fatalf("DecodeAuthData: %v", err)
	}
	if data.FromUser != "fakeacc" || data.CreateTime != 1348831860 || data.PackageId != "1234567890" || data.MsgType != "auth" || data.Password != "pw" {
		t.Fatalf("unexpected auth data: %+v", data)
	}
}
