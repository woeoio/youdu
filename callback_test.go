package youdu

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

const cbTestToken = "callback-token"

func newTestCallbackHandler(t *testing.T, cfg CallbackConfig) *CallbackHandler {
	t.Helper()
	if cfg.Token == "" {
		cfg.Token = cbTestToken
	}
	if cfg.EncodedAesKey == "" {
		cfg.EncodedAesKey = testAESKeyS
	}
	if cfg.AppId == "" {
		cfg.AppId = testAppID
	}
	h, err := NewCallbackHandler(cfg)
	if err != nil {
		t.Fatalf("NewCallbackHandler: %v", err)
	}
	return h
}

func makeCallbackEnvelope(t *testing.T, innerJSON string, mutate func(*CallbackEnvelope)) CallbackEnvelope {
	t.Helper()
	enc, err := Tools.AesEncrypt([]byte(innerJSON), testKey(t), testAppID)
	if err != nil {
		t.Fatal(err)
	}
	env := CallbackEnvelope{ToBuin: testBuin, ToApp: testAppID, Encrypt: enc}
	if mutate != nil {
		mutate(&env)
	}
	return env
}

func signedCallbackRequest(t *testing.T, env CallbackEnvelope, token string, mutateQuery func(url.Values)) *http.Request {
	t.Helper()
	body, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	ts, nonce := "1700000001", "nonce-1"
	q := url.Values{}
	q.Set("msg_signature", Tools.GenerateSignature(token, ts, nonce, env.Encrypt))
	q.Set("timestamp", ts)
	q.Set("nonce", nonce)
	if mutateQuery != nil {
		mutateQuery(q)
	}
	return httptest.NewRequest(http.MethodPost, "/callback?"+q.Encode(), bytes.NewReader(body))
}

func TestNewCallbackHandlerValidation(t *testing.T) {
	base := CallbackConfig{Token: cbTestToken, EncodedAesKey: testAESKeyS, AppId: testAppID}
	cases := []struct {
		name    string
		mutate  func(*CallbackConfig)
		wantErr bool
	}{
		{"valid", func(c *CallbackConfig) {}, false},
		{"empty token", func(c *CallbackConfig) { c.Token = "" }, true},
		{"empty appId", func(c *CallbackConfig) { c.AppId = " " }, true},
		{"empty key", func(c *CallbackConfig) { c.EncodedAesKey = "" }, true},
		{"invalid key", func(c *CallbackConfig) { c.EncodedAesKey = "bad!" }, true},
		{"short key", func(c *CallbackConfig) { c.EncodedAesKey = "MTIzNDU2Nzg=" }, true},
	}
	for _, tc := range cases {
		cfg := base
		tc.mutate(&cfg)
		h, err := NewCallbackHandler(cfg)
		if tc.wantErr {
			if err == nil {
				t.Errorf("%s: expected error", tc.name)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", tc.name, err)
		}
		if h.cfg.MaxBodySize <= 0 {
			t.Errorf("%s: MaxBodySize should default to positive", tc.name)
		}
	}
}

func TestCallbackDecodeMessageTypes(t *testing.T) {
	h := newTestCallbackHandler(t, CallbackConfig{Buin: testBuin})
	cases := []struct {
		name  string
		inner string
		check func(t *testing.T, msg *CallbackMessage)
	}{
		{
			name:  "app text",
			inner: `{"fromUser":"u1","createTime":1348831860,"packageId":"pkg-1","msgType":"text","text":{"content":"it is a text"}}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.MsgType != CallbackMsgTypeText || msg.FromUser != "u1" || msg.PackageId != "pkg-1" {
					t.Fatalf("unexpected message: %+v", msg)
				}
				if msg.Text == nil || msg.Text.Content != "it is a text" {
					t.Fatalf("unexpected text: %+v", msg.Text)
				}
				if !strings.Contains(string(msg.Raw), `"content":"it is a text"`) {
					t.Fatalf("raw not preserved: %s", msg.Raw)
				}
			},
		},
		{
			name:  "app image",
			inner: `{"fromUser":"u1","createTime":1,"packageId":"p2","msgType":"image","image":{"media_id":"img_media_id"}}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.Image == nil || msg.Image.MediaId != "img_media_id" {
					t.Fatalf("unexpected image: %+v", msg.Image)
				}
			},
		},
		{
			name:  "app file",
			inner: `{"fromUser":"u1","createTime":1,"packageId":"p3","msgType":"file","file":{"media_id":"file_media_id"}}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.File == nil || msg.File.MediaId != "file_media_id" {
					t.Fatalf("unexpected file: %+v", msg.File)
				}
			},
		},
		{
			name:  "app sms",
			inner: `{"fromUser":"u1","createTime":1,"packageId":"p4","msgType":"sms","sms":{"mobiles":["13500000001","13500000002"],"content":"hi sms"}}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.Sms == nil || len(msg.Sms.Mobiles) != 2 || msg.Sms.Content != "hi sms" {
					t.Fatalf("unexpected sms: %+v", msg.Sms)
				}
			},
		},
		{
			name:  "auth numeric packageId",
			inner: `{"fromUser":"dengwei","createTime":1348831860,"packageId":1234567890,"msgType":"auth","passwd":"xinda456"}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.MsgType != CallbackMsgTypeAuth || msg.FromUser != "dengwei" || msg.Passwd != "xinda456" {
					t.Fatalf("unexpected auth: %+v", msg)
				}
				if msg.PackageId.String() != "1234567890" {
					t.Fatalf("packageId = %q, want 1234567890", msg.PackageId)
				}
			},
		},
		{
			name:  "event org_replace_all",
			inner: `{"fromUser":"sysOrgAssistant","createTime":1348831860,"packageId":998877,"msgType":"event","event":{"type":"org_replace_all","jobId":"job-1","errcode":0,"errmsg":"ok"}}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.Event == nil || msg.Event.Type != CallbackEventOrgReplaceAll || msg.Event.JobId != "job-1" || msg.Event.ErrCode != 0 {
					t.Fatalf("unexpected event: %+v", msg.Event)
				}
				if msg.PackageId != "998877" {
					t.Fatalf("packageId = %q", msg.PackageId)
				}
			},
		},
		{
			name:  "session create",
			inner: `{"fromUser":"u1","createTime":1492482675,"sessionId":"s1","version":3,"msgType":"session_create","session_create":{"type":"multi","title":"项目组","member":["u1","u2","u3"]}}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.SessionId != "s1" || msg.Version != 3 || msg.SessionCreate == nil {
					t.Fatalf("unexpected session create envelope: %+v", msg)
				}
				if msg.SessionCreate.Type != "multi" || msg.SessionCreate.Title != "项目组" || len(msg.SessionCreate.Member) != 3 {
					t.Fatalf("unexpected session_create: %+v", msg.SessionCreate)
				}
			},
		},
		{
			name:  "session update",
			inner: `{"fromUser":"u1","createTime":1492482675,"sessionId":"s1","version":4,"msgType":"session_update","session_update":{"owner":"u2","title":"改名","addMember":["u4"],"delMember":["u3"]}}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.SessionUpdate == nil || msg.SessionUpdate.Owner != "u2" || msg.SessionUpdate.Title != "改名" {
					t.Fatalf("unexpected session_update: %+v", msg.SessionUpdate)
				}
				if len(msg.SessionUpdate.AddMember) != 1 || len(msg.SessionUpdate.DelMember) != 1 {
					t.Fatalf("unexpected member changes: %+v", msg.SessionUpdate)
				}
			},
		},
		{
			name:  "session text single receiver",
			inner: `{"receiver":"u2","fromUser":"u1","createTime":1492482675,"msgId":1492482675,"msgType":"text","text":{"content":"hi"}}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.Receiver != "u2" || msg.MsgId != 1492482675 || msg.Text == nil || msg.Text.Content != "hi" {
					t.Fatalf("unexpected session text: %+v", msg)
				}
			},
		},
		{
			name:  "session complex object image",
			inner: `{"sessionId":"s1","receiver":"u2","fromUser":"u1","createTime":1348831860,"msgId":1492482675,"msgType":"complex","complex":{"image_id":"img_media_id","name":"pic.png","size":"1024"}}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.Complex == nil || msg.Complex.Image == nil || len(msg.Complex.Items) != 0 {
					t.Fatalf("unexpected complex: %+v", msg.Complex)
				}
				if msg.Complex.Image.ImageId != "img_media_id" || msg.Complex.Image.Name != "pic.png" || msg.Complex.Image.Size != "1024" {
					t.Fatalf("unexpected complex image: %+v", msg.Complex.Image)
				}
			},
		},
		{
			name:  "session complex array mixed",
			inner: `{"sessionId":"s1","fromUser":"u1","createTime":1348831860,"msgId":1492482675,"msgType":"complex","complex":[{"title":"标题","url":"https://example.com"},{"txt":"一段文字"},{"name":"f.txt","image_id":"img1","size":2048}]}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.Complex == nil || msg.Complex.Image != nil || len(msg.Complex.Items) != 3 {
					t.Fatalf("unexpected complex: %+v", msg.Complex)
				}
				if msg.Complex.Items[0].Title != "标题" || msg.Complex.Items[0].URL != "https://example.com" {
					t.Fatalf("unexpected item 0: %+v", msg.Complex.Items[0])
				}
				if msg.Complex.Items[1].Txt != "一段文字" {
					t.Fatalf("unexpected item 1: %+v", msg.Complex.Items[1])
				}
				if msg.Complex.Items[2].Name != "f.txt" || msg.Complex.Items[2].ImageId != "img1" || msg.Complex.Items[2].Size != "2048" {
					t.Fatalf("unexpected item 2: %+v", msg.Complex.Items[2])
				}
			},
		},
		{
			name:  "session file",
			inner: `{"sessionId":"s1","version":1,"fromUser":"u1","createTime":1,"msgId":2,"msgType":"file","file":{"name":"a.pdf","media_id":"file_media_id","size":"2048"}}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.File == nil || msg.File.Name != "a.pdf" || msg.File.MediaId != "file_media_id" || msg.File.Size != "2048" {
					t.Fatalf("unexpected file: %+v", msg.File)
				}
			},
		},
		{
			name:  "session audio",
			inner: `{"sessionId":"s1","fromUser":"u1","createTime":1,"msgId":2,"msgType":"audio","audio":{"media_id":"audio_media_id","size":"100"}}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.Audio == nil || msg.Audio.MediaId != "audio_media_id" || msg.Audio.Size != "100" {
					t.Fatalf("unexpected audio: %+v", msg.Audio)
				}
			},
		},
		{
			name:  "broadcast",
			inner: `{"broadcast":{"content":[{"txt":"这是一条广播消息"}],"select_dept":[{"id":1,"name":"技术部"}],"select_user":["u7"],"title":"广播消息"},"createTime":123455678,"fromUser":"u0","msgType":"broadcast","receivers":["u1","u2"]}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.Broadcast == nil || msg.Broadcast.Title != "广播消息" || len(msg.Receivers) != 2 {
					t.Fatalf("unexpected broadcast: %+v %+v", msg.Broadcast, msg.Receivers)
				}
				if len(msg.Broadcast.Content) != 1 || msg.Broadcast.Content[0].Txt != "这是一条广播消息" {
					t.Fatalf("unexpected broadcast content: %+v", msg.Broadcast.Content)
				}
				if len(msg.Broadcast.SelectDept) != 1 || msg.Broadcast.SelectDept[0].Id != 1 || msg.Broadcast.SelectDept[0].Name != "技术部" {
					t.Fatalf("unexpected select_dept: %+v", msg.Broadcast.SelectDept)
				}
			},
		},
		{
			name:  "system",
			inner: `{"system":{"content":[{"txt":"这是一条系统消息"}],"select_dept":[{"id":0,"name":"全员"}],"select_user":["u9"],"title":"系统消息"},"createTime":123455678,"msgType":"system","receivers":["u1"]}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.System == nil || msg.System.Title != "系统消息" || len(msg.System.SelectUser) != 1 || msg.System.SelectUser[0] != "u9" {
					t.Fatalf("unexpected system: %+v", msg.System)
				}
				if len(msg.System.Content) != 1 || msg.System.Content[0].Txt != "这是一条系统消息" {
					t.Fatalf("unexpected system content: %+v", msg.System.Content)
				}
			},
		},
		{
			name:  "unknown future type",
			inner: `{"fromUser":"u1","createTime":1,"packageId":"p9","msgType":"future_type","future_type":{"foo":"bar"}}`,
			check: func(t *testing.T, msg *CallbackMessage) {
				if msg.MsgType != "future_type" {
					t.Fatalf("msgType = %q", msg.MsgType)
				}
				if !strings.Contains(string(msg.Raw), `"foo":"bar"`) {
					t.Fatalf("raw should keep unknown body: %s", msg.Raw)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := makeCallbackEnvelope(t, tc.inner, nil)
			req := signedCallbackRequest(t, env, cbTestToken, nil)
			msg, err := h.ParseRequest(req)
			if err != nil {
				t.Fatalf("ParseRequest: %v", err)
			}
			tc.check(t, msg)
		})
	}
}

func TestCallbackDecodeSecurityChecks(t *testing.T) {
	h := newTestCallbackHandler(t, CallbackConfig{Buin: testBuin})
	inner := `{"fromUser":"u1","createTime":1,"packageId":"p1","msgType":"text","text":{"content":"hi"}}`

	t.Run("bad signature value", func(t *testing.T) {
		env := makeCallbackEnvelope(t, inner, nil)
		req := signedCallbackRequest(t, env, cbTestToken, func(q url.Values) { q.Set("msg_signature", "deadbeef") })
		_, err := h.ParseRequest(req)
		if !errors.Is(err, ErrCallbackInvalidSignature) {
			t.Fatalf("expected ErrCallbackInvalidSignature, got %v", err)
		}
	})

	t.Run("wrong token", func(t *testing.T) {
		env := makeCallbackEnvelope(t, inner, nil)
		req := signedCallbackRequest(t, env, "other-token", nil)
		_, err := h.ParseRequest(req)
		if !errors.Is(err, ErrCallbackInvalidSignature) {
			t.Fatalf("expected ErrCallbackInvalidSignature, got %v", err)
		}
	})

	t.Run("missing signature param", func(t *testing.T) {
		env := makeCallbackEnvelope(t, inner, nil)
		req := signedCallbackRequest(t, env, cbTestToken, func(q url.Values) { q.Del("msg_signature") })
		_, err := h.ParseRequest(req)
		if !errors.Is(err, ErrCallbackInvalidSignature) {
			t.Fatalf("expected ErrCallbackInvalidSignature, got %v", err)
		}
	})

	t.Run("buin mismatch", func(t *testing.T) {
		env := makeCallbackEnvelope(t, inner, func(e *CallbackEnvelope) { e.ToBuin = 99999 })
		req := signedCallbackRequest(t, env, cbTestToken, nil)
		_, err := h.ParseRequest(req)
		if !errors.Is(err, ErrCallbackBuinMismatch) {
			t.Fatalf("expected ErrCallbackBuinMismatch, got %v", err)
		}
	})

	t.Run("app mismatch", func(t *testing.T) {
		env := makeCallbackEnvelope(t, inner, func(e *CallbackEnvelope) { e.ToApp = "other-app" })
		req := signedCallbackRequest(t, env, cbTestToken, nil)
		_, err := h.ParseRequest(req)
		if !errors.Is(err, ErrCallbackAppMismatch) {
			t.Fatalf("expected ErrCallbackAppMismatch, got %v", err)
		}
	})

	t.Run("missing encrypt", func(t *testing.T) {
		env := CallbackEnvelope{ToBuin: testBuin, ToApp: testAppID}
		req := signedCallbackRequest(t, env, cbTestToken, nil)
		_, err := h.ParseRequest(req)
		if !errors.Is(err, ErrCallbackInvalidBody) {
			t.Fatalf("expected ErrCallbackInvalidBody, got %v", err)
		}
	})

	t.Run("corrupted ciphertext", func(t *testing.T) {
		env := makeCallbackEnvelope(t, inner, func(e *CallbackEnvelope) { e.Encrypt = "not-a-valid-cipher" })
		req := signedCallbackRequest(t, env, cbTestToken, nil) // 签名与篡改后的密文一致，但解密失败
		_, err := h.ParseRequest(req)
		if !errors.Is(err, ErrCallbackInvalidBody) {
			t.Fatalf("expected ErrCallbackInvalidBody, got %v", err)
		}
	})

	t.Run("different app key ciphertext", func(t *testing.T) {
		// 用其他 appId 加密的内容解密后 appId 校验不通过
		enc, err := Tools.AesEncrypt([]byte(inner), testKey(t), "other-app")
		if err != nil {
			t.Fatal(err)
		}
		env := CallbackEnvelope{ToBuin: testBuin, ToApp: testAppID, Encrypt: enc}
		req := signedCallbackRequest(t, env, cbTestToken, nil)
		_, err = h.ParseRequest(req)
		if !errors.Is(err, ErrCallbackInvalidBody) {
			t.Fatalf("expected ErrCallbackInvalidBody, got %v", err)
		}
	})

	t.Run("invalid json body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/callback?msg_signature=x&timestamp=1&nonce=n", strings.NewReader("not json"))
		_, err := h.ParseRequest(req)
		if !errors.Is(err, ErrCallbackInvalidBody) {
			t.Fatalf("expected ErrCallbackInvalidBody, got %v", err)
		}
	})
}

func TestCallbackHandleDispatchAndReplies(t *testing.T) {
	h := newTestCallbackHandler(t, CallbackConfig{Buin: testBuin})

	t.Run("default nil handler returns ok", func(t *testing.T) {
		env := makeCallbackEnvelope(t, `{"fromUser":"u1","createTime":1,"packageId":"p1","msgType":"text","text":{"content":"hi"}}`, nil)
		rec := httptest.NewRecorder()
		h.Handle(rec, signedCallbackRequest(t, env, cbTestToken, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
		}
		var resp CallbackResponseEnvelope
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if resp.ErrCode != 0 || resp.ErrMsg != "ok" || resp.Encrypt != "" || resp.PackageId != "" {
			t.Fatalf("unexpected resp: %+v", resp)
		}
	})

	t.Run("sms reply encrypts success and fail", func(t *testing.T) {
		var got *CallbackMessage
		h.OnMessage(func(msg *CallbackMessage) *CallbackReply {
			got = msg
			return SmsReply([]string{"13500000001"}, []string{"13500000002"})
		})
		inner := `{"fromUser":"u1","createTime":1,"packageId":"p2","msgType":"sms","sms":{"mobiles":["13500000001","13500000002"],"content":"reply"}}`
		env := makeCallbackEnvelope(t, inner, nil)
		rec := httptest.NewRecorder()
		h.Handle(rec, signedCallbackRequest(t, env, cbTestToken, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
		}
		var resp CallbackResponseEnvelope
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if resp.ErrCode != 0 || resp.Encrypt == "" {
			t.Fatalf("unexpected sms resp: %+v", resp)
		}
		dec, err := Tools.AesDecrypt(resp.Encrypt, testKey(t), testAppID)
		if err != nil {
			t.Fatalf("decrypt sms reply: %v", err)
		}
		var sms SmsCallbackResult
		if err := json.Unmarshal(dec.Data, &sms); err != nil {
			t.Fatal(err)
		}
		if len(sms.Success) != 1 || sms.Success[0] != "13500000001" || len(sms.Fail) != 1 || sms.Fail[0] != "13500000002" {
			t.Fatalf("unexpected sms result: %+v", sms)
		}
		if got == nil || got.Sms == nil || got.Sms.Content != "reply" {
			t.Fatalf("handler did not receive decoded sms: %+v", got)
		}
	})

	t.Run("org_replace_all event auto echoes packageId", func(t *testing.T) {
		h.OnMessage(func(msg *CallbackMessage) *CallbackReply { return nil })
		inner := `{"fromUser":"sysOrgAssistant","createTime":1,"packageId":123456,"msgType":"event","event":{"type":"org_replace_all","jobId":"j1","errcode":0,"errmsg":"ok"}}`
		env := makeCallbackEnvelope(t, inner, nil)
		rec := httptest.NewRecorder()
		h.Handle(rec, signedCallbackRequest(t, env, cbTestToken, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
		}
		var resp CallbackResponseEnvelope
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if resp.ErrCode != 0 || resp.PackageId != "123456" {
			t.Fatalf("expected packageId echoed as plaintext, got %+v", resp)
		}
	})

	t.Run("custom packageId overrides echo", func(t *testing.T) {
		h.OnMessage(func(msg *CallbackMessage) *CallbackReply {
			return &CallbackReply{ErrCode: 0, ErrMsg: "ok", PackageId: "custom-pkg"}
		})
		env := makeCallbackEnvelope(t, `{"packageId":321,"msgType":"event","event":{"type":"org_replace_all","jobId":"j1"}}`, nil)
		rec := httptest.NewRecorder()
		h.Handle(rec, signedCallbackRequest(t, env, cbTestToken, nil))
		var resp CallbackResponseEnvelope
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		if resp.PackageId != "custom-pkg" {
			t.Fatalf("packageId = %q, want custom-pkg", resp.PackageId)
		}
	})

	t.Run("auth reply with failure code", func(t *testing.T) {
		h.OnMessage(func(msg *CallbackMessage) *CallbackReply {
			if msg.Passwd == "right" {
				return OKReply()
			}
			return NewReply(ErrCodeAccountAuthFailed, "认证失败")
		})
		env := makeCallbackEnvelope(t, `{"fromUser":"u1","createTime":1,"packageId":1,"msgType":"auth","passwd":"wrong"}`, nil)
		rec := httptest.NewRecorder()
		h.Handle(rec, signedCallbackRequest(t, env, cbTestToken, nil))
		var resp CallbackResponseEnvelope
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		if resp.ErrCode != ErrCodeAccountAuthFailed || resp.ErrMsg != "认证失败" {
			t.Fatalf("unexpected auth resp: %+v", resp)
		}

		env = makeCallbackEnvelope(t, `{"fromUser":"u1","createTime":1,"packageId":1,"msgType":"auth","passwd":"right"}`, nil)
		rec = httptest.NewRecorder()
		h.Handle(rec, signedCallbackRequest(t, env, cbTestToken, nil))
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		if resp.ErrCode != 0 {
			t.Fatalf("expected auth success, got %+v", resp)
		}
	})

	t.Run("handler panic returns 500", func(t *testing.T) {
		h.OnMessage(func(msg *CallbackMessage) *CallbackReply { panic("boom") })
		env := makeCallbackEnvelope(t, `{"fromUser":"u1","createTime":1,"packageId":"p1","msgType":"text","text":{"content":"hi"}}`, nil)
		rec := httptest.NewRecorder()
		h.Handle(rec, signedCallbackRequest(t, env, cbTestToken, nil))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", rec.Code)
		}
	})

	t.Run("invalid signature returns 403", func(t *testing.T) {
		h.OnMessage(func(msg *CallbackMessage) *CallbackReply { t.Error("handler should not be called"); return nil })
		env := makeCallbackEnvelope(t, `{"fromUser":"u1","createTime":1,"packageId":"p1","msgType":"text","text":{"content":"hi"}}`, nil)
		rec := httptest.NewRecorder()
		h.Handle(rec, signedCallbackRequest(t, env, "wrong-token", nil))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("non POST returns 405", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.Handle(rec, httptest.NewRequest(http.MethodGet, "/callback", nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, want 405", rec.Code)
		}
	})
}

func TestCallbackBodySizeLimit(t *testing.T) {
	h := newTestCallbackHandler(t, CallbackConfig{Buin: testBuin, MaxBodySize: 16})
	inner := `{"fromUser":"u1","createTime":1,"packageId":"p1","msgType":"text","text":{"content":"a long enough content"}}`
	env := makeCallbackEnvelope(t, inner, nil)
	req := signedCallbackRequest(t, env, cbTestToken, nil)
	_, err := h.ParseRequest(req)
	if !errors.Is(err, ErrCallbackInvalidBody) {
		t.Fatalf("expected ErrCallbackInvalidBody for oversized body, got %v", err)
	}
}

func TestCallbackServeHTTPImplementsHandler(t *testing.T) {
	h := newTestCallbackHandler(t, CallbackConfig{Buin: testBuin})
	var _ http.Handler = h
	env := makeCallbackEnvelope(t, `{"fromUser":"u1","createTime":1,"packageId":"p1","msgType":"text","text":{"content":"hi"}}`, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, signedCallbackRequest(t, env, cbTestToken, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}
