package youdu

import (
	"github.com/woeoio/youdu/model"
)

const API_PATH_APP_MSG string = "/cgi/msg/send"

/*
SendTextMsg 发送文本消息

	toUser: 接收消息的用户账号，多个账号使用|分隔，最多支持1000个
	toDept: 接收消息的部门id，多个部门使用|分隔，最多支持100个。填0发送给组织架构全员
	content: 消息文本内容，支持表情，最长不超过600个字符，超出部分将自动截取
*/
func (o *Appmsg) SendTextMsg(toUser string, toDept string, content string) error {
	msg := model.TextMessage{
		ToUser:  toUser,
		ToDept:  toDept,
		MsgType: "text",
		Text: model.TextMessageText{
			Content: content,
		},
	}

	_, err := Tools.ApiRequest(
		o.Server,
		o.Buin,
		o.AppId,
		o.EncodedAesKey,
		API_PATH_APP_MSG,
		msg,
	)
	return err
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

	_, err := Tools.ApiRequest(
		o.Server,
		o.Buin,
		o.AppId,
		o.EncodedAesKey,
		API_PATH_APP_MSG,
		msg,
	)
	return err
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

	_, err := Tools.ApiRequest(
		o.Server,
		o.Buin,
		o.AppId,
		o.EncodedAesKey,
		API_PATH_APP_MSG,
		msg,
	)
	return err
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
	msg := model.MpnewsMessage{
		ToUser:  toUser,
		ToDept:  toDept,
		MsgType: "mpnews",
		Mpnews:  mpnews,
	}

	_, err := Tools.ApiRequest(
		o.Server,
		o.Buin,
		o.AppId,
		o.EncodedAesKey,
		API_PATH_APP_MSG,
		msg,
	)
	return err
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

	_, err := Tools.ApiRequest(
		o.Server,
		o.Buin,
		o.AppId,
		o.EncodedAesKey,
		API_PATH_APP_MSG,
		msg,
	)
	return err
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
	msg := model.ExlinkMessage{
		ToUser:  toUser,
		ToDept:  toDept,
		MsgType: "exlink",
		Exlink:  exlink,
	}

	_, err := Tools.ApiRequest(
		o.Server,
		o.Buin,
		o.AppId,
		o.EncodedAesKey,
		API_PATH_APP_MSG,
		msg,
	)
	return err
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

	_, err := Tools.ApiRequest(
		o.Server,
		o.Buin,
		o.AppId,
		o.EncodedAesKey,
		API_PATH_APP_MSG,
		sysMsg,
	)
	return err
}

/*
SendSmsMsg 发送短信消息（短信网关收到的手机回复的短信）

	toUser: 接收消息的用户账号，多个账号使用|分隔，最多支持1000个
	toDept: 接收消息的部门id，多个部门使用|分隔，最多支持100个。填0发送给组织架构全员
	from: 发送短信的手机号码
	content: 消息内容，支持表情，最长不超过600个字符，超出部分将自动截取
*/
func (o *Appmsg) SendSmsMsg(toUser string, toDept string, from string, content string) error {
	msg := model.SmsMessage{
		ToUser:  toUser,
		ToDept:  toDept,
		MsgType: "sms",
		Sms: model.SmsMessageSms{
			From:    from,
			Content: content,
		},
	}

	_, err := Tools.ApiRequest(
		o.Server,
		o.Buin,
		o.AppId,
		o.EncodedAesKey,
		API_PATH_APP_MSG,
		msg,
	)
	return err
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
	msg.MsgType = "mail"

	_, err := Tools.ApiRequest(
		o.Server,
		o.Buin,
		o.AppId,
		o.EncodedAesKey,
		API_PATH_APP_MSG,
		msg,
	)
	return err
}
