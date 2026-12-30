package youdu

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/woeoio/youdu/model"
)

func TestReceiverBatches(t *testing.T) {
	// 空接收者报错
	if _, err := (Receiver{}).Batches(); err == nil {
		t.Fatal("expected error for empty receiver")
	}
	if !(Receiver{}).IsEmpty() {
		t.Fatal("empty receiver should report IsEmpty")
	}

	// 去重并按上限拆分
	users := make([]string, 0, 2500)
	depts := make([]int, 0, 250)
	for i := 0; i < 2500; i++ {
		users = append(users, fmt.Sprintf("u%04d", i))
		if i < 250 {
			depts = append(depts, i+1)
		}
	}
	// 加重复项与空白项
	users = append(users, "u0000", "  ", " u0001 ")
	depts = append(depts, 1, 1)
	r := Receiver{Users: users, Depts: depts}
	if r.IsEmpty() {
		t.Fatal("receiver should not be empty")
	}
	batches, err := r.Batches()
	if err != nil {
		t.Fatalf("Batches: %v", err)
	}
	if len(batches) != 3 {
		t.Fatalf("batches = %d, want 3", len(batches))
	}
	totalUsers, totalDepts := 0, 0
	for i, b := range batches {
		if len(b.Users) > MaxAppMsgUsers {
			t.Errorf("batch %d users=%d > %d", i, len(b.Users), MaxAppMsgUsers)
		}
		if len(b.Depts) > MaxAppMsgDepts {
			t.Errorf("batch %d depts=%d > %d", i, len(b.Depts), MaxAppMsgDepts)
		}
		totalUsers += len(b.Users)
		totalDepts += len(b.Depts)
	}
	if totalUsers != 2500 || totalDepts != 250 {
		t.Fatalf("total users=%d depts=%d, want 2500 and 250", totalUsers, totalDepts)
	}
	if batches[0].toUserString() == "" || countTargets(batches[0].toUserString()) != 1000 {
		t.Fatalf("first batch toUser count mismatch")
	}
	if countTargets(batches[0].toDeptString()) != 100 {
		t.Fatalf("first batch toDept count = %d, want 100", countTargets(batches[0].toDeptString()))
	}

	// 用户少、部门多时，批次数取部门批次数，后续批次只含部门
	batches, err = (Receiver{Users: []string{"u1"}, Depts: makeDeptSeq(205)}).Batches()
	if err != nil {
		t.Fatal(err)
	}
	if len(batches) != 3 {
		t.Fatalf("batches = %d, want 3", len(batches))
	}
	if len(batches[0].Users) != 1 || len(batches[1].Users) != 0 || len(batches[2].Depts) != 5 {
		t.Fatalf("unexpected uneven batch layout: %+v", batches)
	}
}

func makeDeptSeq(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i + 1
	}
	return out
}

func TestAppMsgReceiverAutoBatching(t *testing.T) {
	resetTestState()
	var mu sync.Mutex
	var payloads []map[string]any
	var m *mockAPI
	m = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		if path != API_PATH_APP_MSG {
			t.Errorf("unexpected path %s", path)
		}
		var p map[string]any
		if err := json.Unmarshal(plaintext, &p); err != nil {
			t.Errorf("bad plaintext: %v", err)
		}
		mu.Lock()
		payloads = append(payloads, p)
		mu.Unlock()
		m.writeEncrypted(w, map[string]any{"ok": true})
	})
	c, err := NewClient(Config{
		Server: m.server.URL, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS,
		DisableRateLimit: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	users := make([]string, 0, 2500)
	for i := 0; i < 2500; i++ {
		users = append(users, fmt.Sprintf("u%d", i))
	}
	if err := c.AppMsg().SendTextMsgTo(Receiver{Users: users, Depts: []int{1, 0}}, "群发通知"); err != nil {
		t.Fatalf("SendTextMsgTo: %v", err)
	}
	if len(payloads) != 3 {
		t.Fatalf("sent %d batches, want 3", len(payloads))
	}
	total := 0
	for _, p := range payloads {
		toUser, _ := p["toUser"].(string)
		n := countTargets(toUser)
		if n > MaxAppMsgUsers {
			t.Fatalf("batch toUser count %d > %d", n, MaxAppMsgUsers)
		}
		total += n
		if p["msgType"] != "text" {
			t.Fatalf("unexpected msgType: %v", p["msgType"])
		}
		text, _ := p["text"].(map[string]any)
		if text["content"] != "群发通知" {
			t.Fatalf("unexpected content: %v", text)
		}
	}
	if total != 2500 {
		t.Fatalf("total recipients = %d, want 2500", total)
	}

	// 其他类型的 To 方法也走分批
	payloads = nil
	if err := c.AppMsg().SendImageMsgTo(Receiver{Depts: makeDeptSeq(150)}, "media-1"); err != nil {
		t.Fatalf("SendImageMsgTo: %v", err)
	}
	if len(payloads) != 2 {
		t.Fatalf("dept batches = %d, want 2", len(payloads))
	}
	for _, p := range payloads {
		if p["msgType"] != "image" {
			t.Fatalf("unexpected msgType %v", p["msgType"])
		}
		img, _ := p["image"].(map[string]any)
		if img["media_id"] != "media-1" {
			t.Fatalf("unexpected image payload: %v", p)
		}
	}

	// 空 Receiver 报错，不发请求
	payloads = nil
	if err := c.AppMsg().SendFileMsgTo(Receiver{}, "media-2"); err == nil {
		t.Fatal("expected error for empty receiver")
	}
	if len(payloads) != 0 {
		t.Fatalf("should not send for empty receiver")
	}

	// 其他 To 方法编译与基本行为检查
	_ = c.AppMsg().SendMpnewsMsgTo(Receiver{Users: []string{"u1"}}, []model.MpnewsItem{{Title: "t"}})
	_ = c.AppMsg().SendLinkMsgTo(Receiver{Users: []string{"u1"}}, "title", "https://example.com", 0)
	_ = c.AppMsg().SendExlinkMsgTo(Receiver{Users: []string{"u1"}}, []model.ExlinkItem{{Title: "t"}})
	_ = c.AppMsg().SendSysMsgTo(Receiver{Users: []string{"u1"}}, nil, "title", 0, []model.MsgItem{{}})
	_ = c.AppMsg().SendSmsMsgTo(Receiver{Users: []string{"u1"}}, "13800000000", "sms")
}

func TestAppMsgValidationAndTruncation(t *testing.T) {
	resetTestState()
	var mu sync.Mutex
	var payloads []map[string]any
	var m *mockAPI
	m = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		var p map[string]any
		_ = json.Unmarshal(plaintext, &p)
		mu.Lock()
		payloads = append(payloads, p)
		mu.Unlock()
		m.writeEncrypted(w, map[string]any{"ok": true})
	})
	c, err := NewClient(Config{
		Server: m.server.URL, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS,
		DisableRateLimit: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	tooManyUsers := strings.Join(makeUsers(1001), "|")
	if err := c.AppMsg().SendTextMsg(tooManyUsers, "", "hi"); err == nil || !strings.Contains(err.Error(), "toUser") {
		t.Fatalf("expected toUser limit error, got %v", err)
	}
	tooManyDepts := strings.Join(makeDeptStrings(101), "|")
	if err := c.AppMsg().SendImageMsg("u1", tooManyDepts, "m1"); err == nil || !strings.Contains(err.Error(), "toDept") {
		t.Fatalf("expected toDept limit error, got %v", err)
	}
	if len(payloads) != 0 {
		t.Fatalf("validation failure should not send request, sent %d", len(payloads))
	}

	// 图文/外链数量超限
	if err := c.AppMsg().SendMpnewsMsg("u1", "", make([]model.MpnewsItem, 6)); err == nil {
		t.Fatal("expected mpnews limit error")
	}
	if err := c.AppMsg().SendExlinkMsg("u1", "", make([]model.ExlinkItem, 6)); err == nil {
		t.Fatal("expected exlink limit error")
	}
	if err := c.AppMsg().SendMailMsg(model.MailMessage{ToUser: tooManyUsers}); err == nil {
		t.Fatal("expected mail toUser limit error")
	}

	// 文本超过 600 字符自动截取（按字符而非字节）
	longText := strings.Repeat("好", 650)
	if err := c.AppMsg().SendTextMsg("u1", "", longText); err != nil {
		t.Fatalf("SendTextMsg long: %v", err)
	}
	if len(payloads) != 1 {
		t.Fatalf("expected 1 payload, got %d", len(payloads))
	}
	text, _ := payloads[0]["text"].(map[string]any)
	content, _ := text["content"].(string)
	if content != strings.Repeat("好", 600) {
		t.Fatalf("content length = %d runes, want 600", len([]rune(content)))
	}

	// 1000 用户 + 100 部门刚好在上限内允许发送
	if err := c.AppMsg().SendTextMsg(strings.Join(makeUsers(1000), "|"), strings.Join(makeDeptStrings(100), "|"), "ok"); err != nil {
		t.Fatalf("boundary send should succeed: %v", err)
	}
}

func makeUsers(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("u%d", i)
	}
	return out
}

func makeDeptStrings(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("%d", i+1)
	}
	return out
}
