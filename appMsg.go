package youdu

import (
	"fmt"
	"unicode/utf8"

	"github.com/woeoio/youdu/model"
)

const API_PATH_APP_MSG string = "/cgi/msg/send"

// truncateRunes 截取字符串至最多 max 个字符（按 Unicode 字符计），用于与官方“超出部分将自动截取”行为保持一致。
func truncateRunes(s string, max int) string {
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return string(r[:max])
}

// sendAppMsg 校验接收者并发送一条应用消息。
func (o *Appmsg) sendAppMsg(toUser, toDept string, msg any) error {
	if err := validateTargets(toUser, toDept); err != nil {
		return err
	}
	_, err := o.client().apiCall(o.context(), API_PATH_APP_MSG, msg)
	return err
}

// sendAppMsgBatches 按 Receiver 自动分批发送应用消息；build 根据每批的 toUser/toDept 构造消息体。
func (o *Appmsg) sendAppMsgBatches(r Receiver, build func(toUser, toDept string) any) error {
	batches, err := r.Batches()
	if err != nil {
		return err
	}
	for i, b := range batches {
		_, callErr := o.client().apiCall(o.context(), API_PATH_APP_MSG, build(b.toUserString(), b.toDeptString()))
		if callErr != nil {
			if len(batches) == 1 {
				return callErr
			}
			return fmt.Errorf("发送应用消息第 %d/%d 批失败（用户 %d 个、部门 %d 个）: %w",
				i+1, len(batches), len(b.Users), len(b.Depts), callErr)
		}
	}
	return nil
}

/*
SendTextMsg 发送文本消息

	toUser: 接收消息的用户账号，多个账号使用|分隔，最多支持1000个
	toDept: 接收消息的部门id，多个部门使用|分隔，最多支持100个。填0发送给组织架构全员
	content: 消息文本内容，支持表情，最长不超过600个字符，超出部分将自动截取
*/
func (o *Appmsg) SendTextMsg(toUser string, toDept string, content string) error {
	content = truncateRunes(content, MaxAppMsgTextLen)
	msg := model.TextMessage{
		ToUser:  toUser,
		ToDept:  toDept,
		MsgType: "text",
		Text: model.TextMessageText{
			Content: content,
		},
	}
	return o.sendAppMsg(toUser, toDept, msg)
}

// SendTextMsgTo 使用 Receiver 发送文本消息，超出单次上限时自动分批。
func (o *Appmsg) SendTextMsgTo(r Receiver, content string) error {
	content = truncateRunes(content, MaxAppMsgTextLen)
	return o.sendAppMsgBatches(r, func(toUser, toDept string) any {
		return model.TextMessage{
			ToUser: toUser, ToDept: toDept, MsgType: "text",
			Text: model.TextMessageText{Content: content},
		}
	})
}

/*
SendImageMsg 发送图片消息

	toUser: 接收消息的用户账号，多个账号使用|分隔，最多支持1000个
	toDept: 接收消息的部门id，多个部门使用|分隔，最多支持100个。填0发送给组织架构全员
	mediaID: 图片素材文件ID，通过上传素材文件接口获取
*/
func (o *Appmsg) SendImageMsg(toUser string, toDept string, mediaID string) error {
	msg := model.ImageMessage{
		ToUser:  toUser,
		ToDept:  toDept,
		MsgType: "image",
		Image: model.ImageMessageImage{
			MediaID: mediaID,
		},
	}
	return o.sendAppMsg(toUser, toDept, msg)
}

// SendImageMsgTo 使用 Receiver 发送图片消息，超出单次上限时自动分批。
func (o *Appmsg) SendImageMsgTo(r Receiver, mediaID string) error {
	return o.sendAppMsgBatches(r, func(toUser, toDept string) any {
		return model.ImageMessage{
			ToUser: toUser, ToDept: toDept, MsgType: "image",
			Image: model.ImageMessageImage{MediaID: mediaID},
		}
	})
}

/*
SendFileMsg 发送文件消息

	toUser: 接收消息的用户账号，多个账号使用|分隔，最多支持1000个
	toDept: 接收消息的部门id，多个部门使用|分隔，最多支持100个。填0发送给组织架构全员
	mediaID: 素材文件ID，通过上传素材文件接口获取
*/
func (o *Appmsg) SendFileMsg(toUser string, toDept string, mediaID string) error {
	msg := model.FileMessage{
		ToUser:  toUser,
		ToDept:  toDept,
		MsgType: "file",
		File: model.FileMessageFile{
			MediaID: mediaID,
		},
	}
	return o.sendAppMsg(toUser, toDept, msg)
}

// SendFileMsgTo 使用 Receiver 发送文件消息，超出单次上限时自动分批。
func (o *Appmsg) SendFileMsgTo(r Receiver, mediaID string) error {
	return o.sendAppMsgBatches(r, func(toUser, toDept string) any {
		return model.FileMessage{
			ToUser: toUser, ToDept: toDept, MsgType: "file",
			File: model.FileMessageFile{MediaID: mediaID},
		}
	})
}

/*
SendMpnewsMsg 发送图文消息

	toUser: 接收消息的用户账号，多个账号使用|分隔，最多支持1000个
	toDept: 接收消息的部门id，多个部门使用|分隔，最多支持100个。填0发送给组织架构全员
	mpnews: 图文详细信息，最多不超过5条
		title: 标题，最长不超过64个字符
		mediaID: 封面图片ID，通过上传素材文件接口获取
		content: 正文，最长不超过600个字符
		digest: 摘要，最长不超过120个字符
		showFront: 正文是否显示封面图片。1：显示，0：不显示
*/
func (o *Appmsg) SendMpnewsMsg(toUser string, toDept string, mpnews []model.MpnewsItem) error {
	if len(mpnews) > MaxMpnewsItems {
		return fmt.Errorf("mpnews 图文数量 %d 超过上限 %d", len(mpnews), MaxMpnewsItems)
	}
	msg := model.MpnewsMessage{
		ToUser:  toUser,
		ToDept:  toDept,
		MsgType: "mpnews",
		Mpnews:  mpnews,
	}
	return o.sendAppMsg(toUser, toDept, msg)
}

// SendMpnewsMsgTo 使用 Receiver 发送图文消息，超出单次上限时自动分批。
func (o *Appmsg) SendMpnewsMsgTo(r Receiver, mpnews []model.MpnewsItem) error {
	if len(mpnews) > MaxMpnewsItems {
		return fmt.Errorf("mpnews 图文数量 %d 超过上限 %d", len(mpnews), MaxMpnewsItems)
	}
	return o.sendAppMsgBatches(r, func(toUser, toDept string) any {
		return model.MpnewsMessage{
			ToUser: toUser, ToDept: toDept, MsgType: "mpnews", Mpnews: mpnews,
		}
	})
}

/*
SendLinkMsg 发送隐式链接消息

	toUser: 接收消息的用户账号，多个账号使用|分隔，最多支持1000个
	toDept: 接收消息的部门id，多个部门使用|分隔，最多支持100个。填0发送给组织架构全员
	title: 标题，最多允许64个字符
	url: 链接地址
	action: 链接打开方式。0：直接打开url；1：url后面带上有度客户端userName和token，可做单点登录
*/
func (o *Appmsg) SendLinkMsg(toUser string, toDept string, title string, url string, action int) error {
	msg := model.LinkMessage{
		ToUser:  toUser,
		ToDept:  toDept,
		MsgType: "link",
		Link: model.LinkMessageLink{
			Title:  title,
			URL:    url,
			Action: action,
		},
	}
	return o.sendAppMsg(toUser, toDept, msg)
}

// SendLinkMsgTo 使用 Receiver 发送隐式链接消息，超出单次上限时自动分批。
func (o *Appmsg) SendLinkMsgTo(r Receiver, title string, url string, action int) error {
	return o.sendAppMsgBatches(r, func(toUser, toDept string) any {
		return model.LinkMessage{
			ToUser: toUser, ToDept: toDept, MsgType: "link",
			Link: model.LinkMessageLink{Title: title, URL: url, Action: action},
		}
	})
}

/*
SendExlinkMsg 发送外链消息

	toUser: 接收消息的用户账号，多个账号使用|分隔，最多支持1000个
	toDept: 接收消息的部门id，多个部门使用|分隔，最多支持100个。填0发送给组织架构全员
	exlink: 外链详细信息，最多不超过5条
		title: 标题，最多允许64个字符
		url: 链接地址
		mediaID: 封面图片的ID，通过上传素材文件接口获取
		digest: 摘要，最长不超过120个字符
*/
func (o *Appmsg) SendExlinkMsg(toUser string, toDept string, exlink []model.ExlinkItem) error {
	if len(exlink) > MaxExlinkItems {
		return fmt.Errorf("exlink 外链数量 %d 超过上限 %d", len(exlink), MaxExlinkItems)
	}
	msg := model.ExlinkMessage{
		ToUser:  toUser,
		ToDept:  toDept,
		MsgType: "exlink",
		Exlink:  exlink,
	}
	return o.sendAppMsg(toUser, toDept, msg)
}

// SendExlinkMsgTo 使用 Receiver 发送外链消息，超出单次上限时自动分批。
func (o *Appmsg) SendExlinkMsgTo(r Receiver, exlink []model.ExlinkItem) error {
	if len(exlink) > MaxExlinkItems {
		return fmt.Errorf("exlink 外链数量 %d 超过上限 %d", len(exlink), MaxExlinkItems)
	}
	return o.sendAppMsgBatches(r, func(toUser, toDept string) any {
		return model.ExlinkMessage{
			ToUser: toUser, ToDept: toDept, MsgType: "exlink", Exlink: exlink,
		}
	})
}

/*
SendSysMsg 发送系统消息

	toUser: 接收消息的用户账号，多个账号使用|分隔，最多支持1000个
	toDept: 接收消息的部门id，多个部门使用|分隔，最多支持100个。填0发送给组织架构全员
	toAllOnlyOnline: 是否要发送给全体成员。true：仅发送给全体在线成员；false：发送给全体成员
	title: 系统消息标题，最多允许64个字符
	popDuration: 弹窗显示时间，0及负数弹窗不消失，正数为对应显示秒数
	msg: 消息详细内容，系统消息内容支持文本和隐式链接

注意：请在有度管理后台—>管理工具—>系统消息页面中找到AppID和EncodingAESKey进行开发。
*/
func (o *Appmsg) SendSysMsg(toUser string, toDept string, toAllOnlyOnline *bool, title string, popDuration int, msg []model.MsgItem) error {
	var toAll *model.ToAllInfo
	if toAllOnlyOnline != nil {
		toAll = &model.ToAllInfo{
			OnlyOnline: *toAllOnlyOnline,
		}
	}

	sysMsg := model.SysMsgMessage{
		ToUser:  toUser,
		ToDept:  toDept,
		ToAll:   toAll,
		MsgType: "sysMsg",
		SysMsg: model.SysMsgMessageSys{
			Title:       title,
			PopDuration: popDuration,
			Msg:         msg,
		},
	}

	return o.sendAppMsg(toUser, toDept, sysMsg)
}

// SendSysMsgTo 使用 Receiver 发送系统消息，超出单次上限时自动分批。
func (o *Appmsg) SendSysMsgTo(r Receiver, toAllOnlyOnline *bool, title string, popDuration int, msg []model.MsgItem) error {
	var toAll *model.ToAllInfo
	if toAllOnlyOnline != nil {
		toAll = &model.ToAllInfo{OnlyOnline: *toAllOnlyOnline}
	}
	return o.sendAppMsgBatches(r, func(toUser, toDept string) any {
		return model.SysMsgMessage{
			ToUser: toUser, ToDept: toDept, ToAll: toAll, MsgType: "sysMsg",
			SysMsg: model.SysMsgMessageSys{Title: title, PopDuration: popDuration, Msg: msg},
		}
	})
}

/*
SendSmsMsg 发送短信消息（短信网关收到的手机回复的短信）

	toUser: 接收消息的用户账号，多个账号使用|分隔，最多支持1000个
	toDept: 接收消息的部门id，多个部门使用|分隔，最多支持100个。填0发送给组织架构全员
	from: 发送短信的手机号码
	content: 消息内容，支持表情，最长不超过600个字符，超出部分将自动截取
*/
func (o *Appmsg) SendSmsMsg(toUser string, toDept string, from string, content string) error {
	content = truncateRunes(content, MaxAppMsgTextLen)
	msg := model.SmsMessage{
		ToUser:  toUser,
		ToDept:  toDept,
		MsgType: "sms",
		Sms: model.SmsMessageSms{
			From:    from,
			Content: content,
		},
	}
	return o.sendAppMsg(toUser, toDept, msg)
}

// SendSmsMsgTo 使用 Receiver 发送短信消息，超出单次上限时自动分批。
func (o *Appmsg) SendSmsMsgTo(r Receiver, from string, content string) error {
	content = truncateRunes(content, MaxAppMsgTextLen)
	return o.sendAppMsgBatches(r, func(toUser, toDept string) any {
		return model.SmsMessage{
			ToUser: toUser, ToDept: toDept, MsgType: "sms",
			Sms: model.SmsMessageSms{From: from, Content: content},
		}
	})
}

/*
SendMailMsg 发送邮件消息

	msg: 邮件消息结构体
		toUser: 接收成员帐号列表，多个接收者用竖线分隔，最多支持1000个
		toEmail: 接收成员邮件账号列表，多个接收者用竖线分隔，最多支持1000个。toUser不为空，toEmail值无效
		mail.action: 邮件消息类型。new: 新邮件，unread: 未读邮件数
		mail.subject: 邮件主题，action为new时有效，可为空
		mail.fromUser: 发送者帐号，action为new时有效
		mail.fromEmail: 发送者邮件帐号，action为new时有效。fromUser不为空，fromEmail值无效
		mail.time: 邮件发送时间，为空默认取服务器接收到消息的时间
		mail.link: 邮件链接，action为new时有效，点此链接即可打开邮件，为空时点击邮件消息默认执行企业邮箱单点登录
		mail.unreadCount: 未读邮件数，action为unread时有效

注意：请在有度管理后台—>企业应用—>企业邮—>其他邮箱页面中找到AppID和EncodingAESKey进行开发。
*/
func (o *Appmsg) SendMailMsg(msg model.MailMessage) error {
	if n := countTargets(msg.ToUser); n > MaxAppMsgUsers {
		return fmt.Errorf("toUser 数量 %d 超过单次上限 %d，请分批发送", n, MaxAppMsgUsers)
	}
	if n := countTargets(msg.ToEmail); n > MaxAppMsgUsers {
		return fmt.Errorf("toEmail 数量 %d 超过单次上限 %d，请分批发送", n, MaxAppMsgUsers)
	}
	msg.MsgType = "mail"

	_, err := o.client().apiCall(o.context(), API_PATH_APP_MSG, msg)
	return err
}
