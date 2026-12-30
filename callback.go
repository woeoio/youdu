package youdu

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

// 回调消息类型常量（msgType 字段）。
const (
	CallbackMsgTypeText          = "text"
	CallbackMsgTypeImage         = "image"
	CallbackMsgTypeFile          = "file"
	CallbackMsgTypeSms           = "sms"
	CallbackMsgTypeAudio         = "audio"
	CallbackMsgTypeComplex       = "complex"
	CallbackMsgTypeBroadcast     = "broadcast"
	CallbackMsgTypeSystem        = "system"
	CallbackMsgTypeSessionCreate = "session_create"
	CallbackMsgTypeSessionUpdate = "session_update"
	CallbackMsgTypeAuth          = "auth"
	CallbackMsgTypeEvent         = "event"
)

const (
	// CallbackEventOrgReplaceAll 全量覆盖完成通知事件类型。
	CallbackEventOrgReplaceAll = "org_replace_all"

	defaultCallbackMaxBodySize = 4 << 20 // 4MB
)

var (
	// ErrCallbackInvalidBody 回调请求体无法解析。
	ErrCallbackInvalidBody = errors.New("回调请求体无效")
	// ErrCallbackInvalidSignature 回调缺少签名参数或签名不匹配。
	ErrCallbackInvalidSignature = errors.New("回调签名校验失败")
	// ErrCallbackBuinMismatch 回调 toBuin 与配置的企业号不一致。
	ErrCallbackBuinMismatch = errors.New("回调企业号(toBuin)不匹配")
	// ErrCallbackAppMismatch 回调 toApp 与配置的应用 AppId 不一致。
	ErrCallbackAppMismatch = errors.New("回调应用(toApp)不匹配")
)

// FlexString 兼容有度回调中既可能是字符串也可能是数字的字段（如 packageId、size）。
type FlexString string

// UnmarshalJSON 接受 JSON 字符串或数字（或其他标量），统一转为字符串保存。
func (s *FlexString) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*s = ""
		return nil
	}
	if trimmed[0] == '"' {
		var v string
		if err := json.Unmarshal(trimmed, &v); err != nil {
			return err
		}
		*s = FlexString(v)
		return nil
	}
	*s = FlexString(string(trimmed))
	return nil
}

// MarshalJSON 输出为 JSON 字符串。
func (s FlexString) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(s))
}

// String 返回底层字符串。
func (s FlexString) String() string {
	return string(s)
}

// CallbackConfig 回调处理器配置。
type CallbackConfig struct {
	// Token 有度管理后台配置回调时生成的签名 token（必填）。
	Token string
	// EncodedAesKey 应用配置的 EncodingAESKey（Base64，必填）。
	EncodedAesKey string
	// AppId 应用 ID，用于解密内容校验与 toApp 校验（必填）。
	AppId string
	// Buin 企业号，非 0 时校验回调包中的 toBuin。
	Buin int
	// MaxBodySize 读取回调请求体的最大字节数，<=0 时默认 4MB。
	MaxBodySize int64
}

// CallbackSignature 回调 URL 上的签名参数（msg_signature、timestamp、nonce）。
type CallbackSignature struct {
	Signature string
	Timestamp string
	Nonce     string
}

// CallbackEnvelope 回调请求外层 JSON 结构。
type CallbackEnvelope struct {
	ToBuin  int    `json:"toBuin"`
	ToApp   string `json:"toApp"`
	Encrypt string `json:"encrypt"`
}

// CallbackMessage 解密后的回调消息。
// 不同 msgType 只填充对应字段，其余字段为空；Raw 为解密后的原始 JSON，可用于访问未建模字段。
type CallbackMessage struct {
	FromUser   string     `json:"fromUser"`
	CreateTime int64      `json:"createTime"`
	PackageId  FlexString `json:"packageId"`
	MsgType    string     `json:"msgType"`

	// 会话回调通用字段（单人会话用 receiver，多人会话用 sessionId + version）
	SessionId string `json:"sessionId,omitempty"`
	Receiver  string `json:"receiver,omitempty"`
	Version   int64  `json:"version,omitempty"`
	MsgId     int64  `json:"msgId,omitempty"`

	// 应用消息回调 / 会话文本消息 / 认证回调
	Text   *CallbackText  `json:"text,omitempty"`
	Image  *CallbackImage `json:"image,omitempty"`
	File   *CallbackFile  `json:"file,omitempty"`
	Sms    *CallbackSms   `json:"sms,omitempty"`
	Passwd string         `json:"passwd,omitempty"` // 第三方认证回调：用户原始密码

	// 会话消息回调
	SessionCreate *CallbackSessionCreate `json:"session_create,omitempty"`
	SessionUpdate *CallbackSessionUpdate `json:"session_update,omitempty"`
	Audio         *CallbackAudio         `json:"audio,omitempty"`
	Complex       *CallbackComplex       `json:"complex,omitempty"`
	Broadcast     *CallbackBroadcast     `json:"broadcast,omitempty"`
	System        *CallbackSystem        `json:"system,omitempty"`
	Receivers     []string               `json:"receivers,omitempty"`

	// 事件通知（如全量覆盖完成 org_replace_all）
	Event *CallbackEvent `json:"event,omitempty"`

	// Raw 解密后的原始 JSON 消息体。
	Raw json.RawMessage `json:"-"`
}

// CallbackText 文本消息体。
type CallbackText struct {
	Content string `json:"content"`
}

// CallbackImage 图片消息体。
type CallbackImage struct {
	MediaId string     `json:"media_id"`
	Name    string     `json:"name,omitempty"`
	Size    FlexString `json:"size,omitempty"`
}

// CallbackFile 文件消息体。
type CallbackFile struct {
	MediaId string     `json:"media_id"`
	Name    string     `json:"name,omitempty"`
	Size    FlexString `json:"size,omitempty"`
}

// CallbackSms 短信回调消息体。
type CallbackSms struct {
	Mobiles []string `json:"mobiles"`
	Content string   `json:"content"`
}

// CallbackAudio 语音消息体。
type CallbackAudio struct {
	MediaId string     `json:"media_id"`
	Size    FlexString `json:"size,omitempty"`
}

// CallbackSessionCreate 创建会话事件体。
type CallbackSessionCreate struct {
	Type   string   `json:"type"`
	Title  string   `json:"title"`
	Member []string `json:"member"`
}

// CallbackSessionUpdate 修改会话事件体。
type CallbackSessionUpdate struct {
	Owner     string   `json:"owner"`
	Title     string   `json:"title"`
	AddMember []string `json:"addMember"`
	DelMember []string `json:"delMember"`
}

// CallbackComplexItem 混合消息/广播/系统消息中的单个片段。
type CallbackComplexItem struct {
	Title   string     `json:"title,omitempty"`
	URL     string     `json:"url,omitempty"`
	Txt     string     `json:"txt,omitempty"`
	Name    string     `json:"name,omitempty"`
	ImageId string     `json:"image_id,omitempty"`
	MediaId string     `json:"media_id,omitempty"`
	Size    FlexString `json:"size,omitempty"`
}

// CallbackComplex 复杂消息体：官方存在两种形态——对象（图片消息）与数组（图文混排）。
type CallbackComplex struct {
	// Image complex 为对象时填充（图片消息）
	Image *CallbackComplexItem
	// Items complex 为数组时按顺序填充（混合消息）
	Items []CallbackComplexItem
}

// UnmarshalJSON 兼容对象与数组两种形态。
func (c *CallbackComplex) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		return json.Unmarshal(trimmed, &c.Items)
	}
	var item CallbackComplexItem
	if err := json.Unmarshal(trimmed, &item); err != nil {
		return err
	}
	c.Image = &item
	return nil
}

// CallbackDept 广播/系统消息中选择的部门。
type CallbackDept struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

// CallbackBroadcast 广播消息体。
type CallbackBroadcast struct {
	Content    []CallbackComplexItem `json:"content"`
	SelectDept []CallbackDept        `json:"select_dept,omitempty"`
	SelectUser []string              `json:"select_user,omitempty"`
	Title      string                `json:"title"`
}

// CallbackSystem 系统消息体。
type CallbackSystem struct {
	Content    []CallbackComplexItem `json:"content"`
	SelectDept []CallbackDept        `json:"select_dept,omitempty"`
	SelectUser []string              `json:"select_user,omitempty"`
	Title      string                `json:"title"`
}

// CallbackEvent 事件通知体。
type CallbackEvent struct {
	Type    string `json:"type"`
	JobId   string `json:"jobId,omitempty"`
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// SmsCallbackResult 短信回调应答中的发送状态（加密后放入响应 encrypt 字段）。
type SmsCallbackResult struct {
	Success []string `json:"success"`
	Fail    []string `json:"fail"`
}

// CallbackReply 回调处理结果，决定写回给有度服务器的应答内容。
type CallbackReply struct {
	ErrCode   int                // 全局状态码；认证回调：0 成功、300002 认证失败、300001 账号不存在、-1 内部错误
	ErrMsg    string             // 结果说明
	Sms       *SmsCallbackResult // 短信回调时非空则加密写入响应 encrypt 字段
	PackageId string             // 全量覆盖完成通知需回写明文 packageId（留空时 Handle 默认自动回写消息中的 packageId）
}

// CallbackResponseEnvelope 回调应答外层 JSON 结构。
type CallbackResponseEnvelope struct {
	ErrCode   int    `json:"errcode"`
	ErrMsg    string `json:"errmsg"`
	Encrypt   string `json:"encrypt,omitempty"`
	PackageId string `json:"packageId,omitempty"`
}

// OKReply 返回成功应答（errcode=0, errmsg=ok）。
func OKReply() *CallbackReply {
	return &CallbackReply{ErrCode: ErrCodeOK, ErrMsg: "ok"}
}

// NewReply 构造指定状态码的回调应答。
func NewReply(code int, msg string) *CallbackReply {
	return &CallbackReply{ErrCode: code, ErrMsg: msg}
}

// SmsReply 构造带短信发送状态的应答（Handle 会自动加密写入 encrypt 字段）。
func SmsReply(success, fail []string) *CallbackReply {
	return &CallbackReply{
		ErrCode: ErrCodeOK,
		ErrMsg:  "ok",
		Sms:     &SmsCallbackResult{Success: success, Fail: fail},
	}
}

// MessageHandler 回调消息处理函数；返回 nil 等价于成功应答。
// 注意：不要在这里阻塞太久，有度服务器等待应答超时会重复推送。
type MessageHandler func(msg *CallbackMessage) *CallbackReply

// CallbackHandler 有度回调处理器：完成验签、解密、类型解析、分发与应答构造。
// 可直接作为 http.Handler 挂载到 net/http 或任意支持 http.Handler 的框架。
type CallbackHandler struct {
	cfg CallbackConfig
	key []byte

	mu      sync.RWMutex
	handler MessageHandler
}

// NewCallbackHandler 创建回调处理器，校验必填配置与 AES 密钥。
func NewCallbackHandler(cfg CallbackConfig) (*CallbackHandler, error) {
	if strings.TrimSpace(cfg.Token) == "" {
		return nil, errors.New("CallbackConfig.Token 不能为空")
	}
	if strings.TrimSpace(cfg.EncodedAesKey) == "" {
		return nil, errors.New("CallbackConfig.EncodedAesKey 不能为空")
	}
	if strings.TrimSpace(cfg.AppId) == "" {
		return nil, errors.New("CallbackConfig.AppId 不能为空")
	}
	key, err := Tools.DecodeAESKey(cfg.EncodedAesKey)
	if err != nil {
		return nil, fmt.Errorf("CallbackConfig.EncodedAesKey 无效: %w", err)
	}
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return nil, fmt.Errorf("CallbackConfig.EncodedAesKey 解码后长度为 %d，AES 密钥需为 16/24/32 字节", len(key))
	}
	if cfg.MaxBodySize <= 0 {
		cfg.MaxBodySize = defaultCallbackMaxBodySize
	}
	return &CallbackHandler{cfg: cfg, key: key}, nil
}

// OnMessage 设置回调消息处理函数（并发安全，重复调用会替换旧函数）。
func (h *CallbackHandler) OnMessage(fn MessageHandler) {
	h.mu.Lock()
	h.handler = fn
	h.mu.Unlock()
}

func (h *CallbackHandler) getHandler() MessageHandler {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.handler
}

// Decode 校验并解密回调请求：校验 toBuin/toApp、验签、AES 解密并解析为 CallbackMessage。
// envelopeBody 为回调请求的原始 JSON 请求体；sig 来自 URL 查询参数。
func (h *CallbackHandler) Decode(envelopeBody []byte, sig CallbackSignature) (*CallbackMessage, error) {
	var env CallbackEnvelope
	if err := json.Unmarshal(bytes.TrimSpace(envelopeBody), &env); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCallbackInvalidBody, err)
	}
	if env.Encrypt == "" {
		return nil, fmt.Errorf("%w: 缺少 encrypt 字段", ErrCallbackInvalidBody)
	}
	if h.cfg.Buin != 0 && env.ToBuin != 0 && env.ToBuin != h.cfg.Buin {
		return nil, fmt.Errorf("%w: got %d, want %d", ErrCallbackBuinMismatch, env.ToBuin, h.cfg.Buin)
	}
	if env.ToApp != "" && env.ToApp != h.cfg.AppId {
		return nil, fmt.Errorf("%w: got %q, want %q", ErrCallbackAppMismatch, env.ToApp, h.cfg.AppId)
	}
	if !VerifySignature(h.cfg.Token, sig.Timestamp, sig.Nonce, env.Encrypt, sig.Signature) {
		return nil, ErrCallbackInvalidSignature
	}
	decrypted, err := Tools.AesDecrypt(env.Encrypt, h.key, h.cfg.AppId)
	if err != nil {
		return nil, fmt.Errorf("%w: 解密失败: %v", ErrCallbackInvalidBody, err)
	}
	msg := &CallbackMessage{}
	if err := json.Unmarshal(decrypted.Data, msg); err != nil {
		return nil, fmt.Errorf("%w: 解析解密后的消息失败: %v", ErrCallbackInvalidBody, err)
	}
	msg.Raw = json.RawMessage(append([]byte(nil), decrypted.Data...))
	return msg, nil
}

// ParseRequest 从 HTTP 请求解析回调：读取请求体、取 URL 查询参数中的 msg_signature/timestamp/nonce 并校验解密。
func (h *CallbackHandler) ParseRequest(r *http.Request) (*CallbackMessage, error) {
	if r == nil {
		return nil, fmt.Errorf("%w: 请求为空", ErrCallbackInvalidBody)
	}
	limited := io.LimitReader(r.Body, h.cfg.MaxBodySize+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return nil, fmt.Errorf("%w: 读取请求体失败: %v", ErrCallbackInvalidBody, err)
	}
	if int64(len(body)) > h.cfg.MaxBodySize {
		return nil, fmt.Errorf("%w: 请求体超过 %d 字节", ErrCallbackInvalidBody, h.cfg.MaxBodySize)
	}
	q := r.URL.Query()
	sig := CallbackSignature{
		Signature: q.Get("msg_signature"),
		Timestamp: q.Get("timestamp"),
		Nonce:     q.Get("nonce"),
	}
	return h.Decode(body, sig)
}

// BuildReply 根据处理结果构造应答 JSON 字节。
// 短信回调若设置了 Sms 发送状态，则加密后写入 encrypt 字段。
func (h *CallbackHandler) BuildReply(msg *CallbackMessage, reply *CallbackReply) ([]byte, error) {
	if reply == nil {
		reply = OKReply()
	}
	resp := CallbackResponseEnvelope{
		ErrCode: reply.ErrCode,
		ErrMsg:  reply.ErrMsg,
	}
	if resp.ErrMsg == "" && resp.ErrCode == ErrCodeOK {
		resp.ErrMsg = "ok"
	}
	// 全量覆盖完成通知：默认回写明文 packageId 表示已接收
	if msg != nil && msg.MsgType == CallbackMsgTypeEvent && msg.Event != nil && msg.Event.Type == CallbackEventOrgReplaceAll {
		pkg := reply.PackageId
		if pkg == "" {
			pkg = msg.PackageId.String()
		}
		if pkg != "" {
			resp.PackageId = pkg
		}
	}
	// 短信回调：发送状态加密后放入 encrypt
	if reply.Sms != nil {
		raw, err := json.Marshal(reply.Sms)
		if err != nil {
			return nil, fmt.Errorf("序列化短信回调结果失败: %w", err)
		}
		enc, err := Tools.AesEncrypt(raw, h.key, h.cfg.AppId)
		if err != nil {
			return nil, fmt.Errorf("加密短信回调结果失败: %w", err)
		}
		resp.Encrypt = enc
	}
	return json.Marshal(resp)
}

// Handle 处理一次回调 HTTP 请求：解析 → 验签解密 → 调用 OnMessage 注册的函数 → 写回应答。
// 验签失败返回 403，请求体/解密失败返回 400，处理函数 panic 返回 500。
func (h *CallbackHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	msg, err := h.ParseRequest(r)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrCallbackInvalidSignature) || errors.Is(err, ErrCallbackBuinMismatch) || errors.Is(err, ErrCallbackAppMismatch) {
			status = http.StatusForbidden
		}
		http.Error(w, err.Error(), status)
		return
	}

	reply, ok := h.invokeHandler(msg)
	if !ok {
		http.Error(w, "回调处理失败", http.StatusInternalServerError)
		return
	}
	out, err := h.BuildReply(msg, reply)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out)
}

// ServeHTTP 实现 http.Handler。
func (h *CallbackHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.Handle(w, r)
}

// invokeHandler 调用已注册的处理函数并捕获 panic；ok=false 表示发生 panic。
func (h *CallbackHandler) invokeHandler(msg *CallbackMessage) (reply *CallbackReply, ok bool) {
	fn := h.getHandler()
	if fn == nil {
		return OKReply(), true
	}
	defer func() {
		if rec := recover(); rec != nil {
			reply = nil
			ok = false
		}
	}()
	return fn(msg), true
}
