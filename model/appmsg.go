package model

// TextMessage 文本消息结构体
type TextMessage struct {
	ToUser  string          `json:"toUser,omitempty"`
	ToDept  string          `json:"toDept,omitempty"`
	MsgType string          `json:"msgType"`
	Text    TextMessageText `json:"text"`
}

// TextMessageText 文本消息内容
type TextMessageText struct {
	Content string `json:"content"`
}

// ImageMessage 图片消息结构体
type ImageMessage struct {
	ToUser  string           `json:"toUser,omitempty"`
	ToDept  string           `json:"toDept,omitempty"`
	MsgType string           `json:"msgType"`
	Image   ImageMessageImage `json:"image"`
}

// ImageMessageImage 图片消息内容
type ImageMessageImage struct {
	MediaID string `json:"media_id"`
}

// FileMessage 文件消息结构体
type FileMessage struct {
	ToUser  string          `json:"toUser,omitempty"`
	ToDept  string          `json:"toDept,omitempty"`
	MsgType string          `json:"msgType"`
	File    FileMessageFile `json:"file"`
}

// FileMessageFile 文件消息内容
type FileMessageFile struct {
	MediaID string `json:"media_id"`
}

// MpnewsMessage 图文消息结构体
type MpnewsMessage struct {
	ToUser  string           `json:"toUser,omitempty"`
	ToDept  string           `json:"toDept,omitempty"`
	MsgType string           `json:"msgType"`
	Mpnews  []MpnewsItem     `json:"mpnews"`
}

// MpnewsItem 图文消息条目
type MpnewsItem struct {
	Title     string `json:"title"`
	MediaID   string `json:"media_id"`
	Content   string `json:"content"`
	Digest    string `json:"digest,omitempty"`
	ShowFront int    `json:"showFront,omitempty"`
}

// LinkMessage 隐式链接消息结构体
type LinkMessage struct {
	ToUser  string          `json:"toUser,omitempty"`
	ToDept  string          `json:"toDept,omitempty"`
	MsgType string          `json:"msgType"`
	Link    LinkMessageLink `json:"link"`
}

// LinkMessageLink 隐式链接内容
type LinkMessageLink struct {
	Title  string `json:"title"`
	URL    string `json:"url"`
	Action int    `json:"action,omitempty"`
}

// ExlinkMessage 外链消息结构体
type ExlinkMessage struct {
	ToUser  string           `json:"toUser,omitempty"`
	ToDept  string           `json:"toDept,omitempty"`
	MsgType string           `json:"msgType"`
	Exlink  []ExlinkItem     `json:"exlink"`
}

// ExlinkItem 外链消息条目
type ExlinkItem struct {
	Title    string `json:"title"`
	URL      string `json:"url"`
	Digest   string `json:"digest,omitempty"`
	MediaID  string `json:"media_id"`
}

// SysMsgMessage 系统消息结构体
type SysMsgMessage struct {
	ToUser  string           `json:"toUser,omitempty"`
	ToDept  string           `json:"toDept,omitempty"`
	ToAll   *ToAllInfo       `json:"toAll,omitempty"`
	MsgType string           `json:"msgType"`
	SysMsg  SysMsgMessageSys `json:"sysMsg"`
}

// ToAllInfo 发送给全体成员信息
type ToAllInfo struct {
	OnlyOnline bool `json:"onliyOnline"`
}

// SysMsgMessageSys 系统消息内容
type SysMsgMessageSys struct {
	Title       string    `json:"title"`
	PopDuration int       `json:"popDuration,omitempty"`
	Msg         []MsgItem `json:"msg"`
}

// MsgItem 系统消息条目（支持文本和链接）
type MsgItem struct {
	Text  *TextMessageText  `json:"text,omitempty"`
	Link  *LinkMessageLink  `json:"link,omitempty"`
}

// SmsMessage 短信消息结构体
type SmsMessage struct {
	ToUser  string          `json:"toUser,omitempty"`
	ToDept  string          `json:"toDept,omitempty"`
	MsgType string          `json:"msgType"`
	Sms     SmsMessageSms   `json:"sms"`
}

// SmsMessageSms 短信消息内容
type SmsMessageSms struct {
	From    string `json:"from"`
	Content string `json:"content"`
}

// MailMessage 邮件消息结构体
type MailMessage struct {
	ToUser  string          `json:"toUser,omitempty"`
	ToEmail string          `json:"toEmail,omitempty"`
	MsgType string          `json:"msgType"`
	Mail    MailMessageMail `json:"mail"`
}

// MailMessageMail 邮件内容
type MailMessageMail struct {
	Action      string `json:"action,omitempty"`
	Subject     string `json:"subject,omitempty"`
	FromUser    string `json:"fromUser,omitempty"`
	FromEmail   string `json:"fromEmail,omitempty"`
	Time        string `json:"time,omitempty"`
	Link        string `json:"link,omitempty"`
	UnreadCount int    `json:"unreadCount,omitempty"`
}

/*------------------------------------------------------------------------------------*/
// 会话消息结构体 (/cgi/session/send)

// SessionTextMessage 会话文本消息
type SessionTextMessage struct {
	SessionId string               `json:"sessionId,omitempty"` // 多人会话ID
	Receiver  string               `json:"receiver,omitempty"`  // 单人会话接收者
	Sender    string               `json:"sender"`              // 发送者账号
	MsgType   string               `json:"msgType"`             // text
	Text      TextMessageText      `json:"text"`
}

// SessionImageMessage 会话图片消息
type SessionImageMessage struct {
	SessionId string              `json:"sessionId,omitempty"`
	Receiver  string              `json:"receiver,omitempty"`
	Sender    string              `json:"sender"`
	MsgType   string              `json:"msgType"` // image
	Image     ImageMessageImage   `json:"image"`
}

// SessionFileMessage 会话文件消息
type SessionFileMessage struct {
	SessionId string             `json:"sessionId,omitempty"`
	Receiver  string             `json:"receiver,omitempty"`
	Sender    string             `json:"sender"`
	MsgType   string             `json:"msgType"` // file
	File      SessionFileInfo    `json:"file"`
}

// SessionFileInfo 会话文件消息文件信息
type SessionFileInfo struct {
	MediaID string `json:"media_id"`
	Name    string `json:"name,omitempty"`
	Size    int64  `json:"size,omitempty"`
}

// SessionVoiceMessage 会话语音消息
type SessionVoiceMessage struct {
	SessionId string             `json:"sessionId,omitempty"`
	Receiver  string             `json:"receiver,omitempty"`
	Sender    string             `json:"sender"`
	MsgType   string             `json:"msgType"` // voice
	Voice     SessionVoiceInfo   `json:"voice"`
}

// SessionVoiceInfo 会话语音信息
type SessionVoiceInfo struct {
	MediaID string `json:"media_id"`
}

// SessionVideoMessage 会话视频消息
type SessionVideoMessage struct {
	SessionId string             `json:"sessionId,omitempty"`
	Receiver  string             `json:"receiver,omitempty"`
	Sender    string             `json:"sender"`
	MsgType   string             `json:"msgType"` // video
	Video     SessionVideoInfo   `json:"video"`
}

// SessionVideoInfo 会话视频信息
type SessionVideoInfo struct {
	MediaID string `json:"media_id"`
}
