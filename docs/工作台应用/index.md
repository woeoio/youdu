

# 帮助中心

# 发送应用消息

> 主动调用通用参数请参阅[全局说明](/docs/全局说明【必读】/index.md)  

POST请求URL：[http://\[SERVER:7080\]/cgi/msg/send?accessToken=$access\_token](http://[SERVER:7080]/cgi/msg/send?accessToken=$access_token)

1.  `[SERVER:7080]指连接的服务器地址。`
2.  `如：http://[SERVER:7080]/cgi/msg/send?accessToken=$access_token。`
3.  `支持文本、图片、文件、图文、外链等消息类型。`

参数说明：

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| accessToken | 是   | 调用接口凭证 |

返回结果：

1.  `{`
2.     `"errcode": 0,`
3.     `"errmsg": "ok"`
4.  `}`

如果发送失败，返回对应的errcode。如果接收者不存在，errmsg中会返回无效的user列表

> 消息发送支持用户和部门，这两个参数不能同时为空。

## 文本消息

1.  `{`
2.       `"toUser": "user1|user2|user3",`
3.       `"toDept": "deptId1|deptId2|deptId3",`
4.       `"msgType": "text",`
5.       `"text": {`
6.          `"content": "it is a text"`
7.       `}`
8.  `}`

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| toUser | 否   | 接收成员帐号列表。多个接收者用竖线分隔，最多支持1000个 |
| toDept | 否   | 接收部门id列表。多个接收者用竖线分隔，最多支持100个。填0发送给组织架构全员 |
| msgType | 是   | 消息类型，这里固定为：text |
| content | 是   | 消息内容，支持表情，最长不超过600个字符，超出部分将自动截取 |

## 图片消息

1.  `{`
2.     `"toUser": "user1|user2|user3",`
3.     `"toDept": "deptId1|deptId2|deptId3",`
4.     `"msgType": "image",`
5.     `"image": {`
6.          `"media_id": "img_media_id"`
7.      `}`
8.  `}`

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| toUser | 否   | 接收成员的帐号列表。多个接收者用竖线分隔，最多支持1000个 |
| toDept | 否   | 接收部门id列表。多个接收者用竖线分隔，最多支持100个。填0发送给组织架构全员 |
| msgType | 是   | 消息类型，这里固定为：image |
| media\_id | 是   | 图片素材文件ID。通过上传素材文件接口获取 |

## 文件消息

1.  `{`
2.     `"toUser": "user1|user2|user3",`
3.     `"toDept": "deptId1|deptId2|deptId3",`
4.     `"msgType": "file",`
5.     `"file": {`
6.        `"media_id": "file_media_id"`
7.      `}`
8.  `}`

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| toUser | 否   | 接收成员的帐号列表。多个接收者用竖线分隔，最多支持1000个 |
| toDept | 否   | 接收部门id列表。多个接收者用竖线分隔，最多支持100个。填0发送给组织架构全员 |
| msgType | 是   | 消息类型，这里固定为：file |
| media\_id | 是   | 素材文件ID。通过上传素材文件接口获取 |

## 图文消息

1.  `{`
2.     `"toUser": "user1|user2|user3",`
3.     `"toDept": "deptId1|deptId2|deptId3",`
4.     `"msgType": "mpnews",`
5.     `"mpnews":  [`
6.           `{`
7.               `"title": "title",`
8.               `"media_id": "thumb_media_id",`
9.               `"content": "content",`
10.               `"digest": "digest",`
11.               `"showFront": 1`
12.           `},`
13.           `{`
14.               `"title": "title",`
15.               `"media_id": "thumb_media_id",`
16.               `"content": "content",`
17.               `"digest": "digest",`
18.               `"showFront": 0`
19.           `}`
20.   `]`
21.  `}`

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| toUser | 否   | 接收成员帐号列表。多个接收者用竖线分隔，最多支持1000个 |
| toDept | 否   | 接收部门id列表。多个接收者用竖线分隔，最多支持100个。填0发送给组织架构全员 |
| msgType | 是   | 消息类型，这里固定为：mpnews |
| mpnews | 是   | 图文详细信息，最多不超过5条 |
| title | 是   | 标题，最长不超过64个字符，超出部分将自动截取 |
| media\_id | 是   | 封面图片ID。通过上传素材文件接口获取 |
| content | 是   | 正文，最长不超过600个字符，超出部分将自动截取 |
| digest | 否   | 摘要，最长不超过120个字符，超出部分将自动截取 |
| showFront | 否   | 正文是否显示封面图片。1：显示，0：不显示 |

## 隐式链接

1.  `{`
2.     `"toUser": "user1|user2|user3",`
3.     `"toDept": "deptId1|deptId2|deptId3",`
4.     `"msgType": "link",`
5.     `"link": {`
6.         `"title": "$title",`
7.         `"url": "$url",`
8.         `"action": 0`
9.      `}`
10.  `}`

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| toUser | 否   | 接收成员帐号列表。多个接收者用竖线分隔，最多支持1000个 |
| toDept | 否   | 接收部门id列表。多个接收者用竖线分隔，最多支持100个。填0发送给组织架构全员 |
| msgType | 是   | 消息类型，这里固定为：link |
| title | 是   | 标题。最多允许64个字符 |
| url | 是   | 链接  |
| action | 否   | 链接打开方式。0：直接打开url；1：url后面带上有度客户端userName和token，可做单点登录 |

## 外链消息

1.    `{`
2.       `"toUser": "user1|user2|user3",`
3.       `"toDept": "deptId1|deptId2|deptId3",`
4.       `"msgType": "exlink",`
5.       `"exlink": [`
6.             `{`
7.              `"title": "$title_1",`
8.              `"url": "$url_1",`
9.              `"digest": "$digest_1",`
10.              `"media_id": "$mediaId_1"`
11.            `},`
12.             `{`
13.              `"title": "$title_2",`
14.              `"url": "$url_1",`
15.              `"digest": "$digest_1",`
16.              `"media_id": "$mediaId_2"`
17.            `}`
18.       `]`
19.    `}`

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| toUser | 否   | 接收成员帐号列表。多个接收者用竖线分隔，最多支持1000个 |
| toDept | 否   | 接收部门id列表。多个接收者用竖线分隔，最多支持100个。填0发送给组织架构全员 |
| msgType | 是   | 消息类型，这里固定为：exlink |
| exlink | 是   | 外链详细信息，最多不超过5条 |
| title | 是   | 标题。最多允许64个字符 |
| url | 是   | 链接  |
| media\_id | 是   | 封面图片的ID。通过上传素材文件接口获取 |
| digest | 否   | 摘要，最长不超过120个字符，超出部分将自动截取 |

## 系统消息

> 请在有度管理后台—>管理工具—>系统消息页面中找到AppID和EncodingAESKey进行开发。

1.    `{`
2.       `"toUser": "user1|user2|user3",`
3.       `"toDept": "deptId1|deptId2|deptId3",`
4.       `"toAll": {`
5.           `"onliyOnline": true/false`
6.       `},`
7.       `"msgType": "sysMsg",`
8.       `"sysMsg": {`
9.           `"title": "$title",`
10.           `"popDuration": 6,`
11.           `"msg":[`
12.              `{`
13.                  `"text": {`
14.                     `"content": "it is a text"`
15.                  `}`
16.              `},`
17.              `{`
18.                  `"link": {`
19.                    `"title": "$title",`
20.                    `"url": "$url",`
21.                    `"action": 0`
22.                  `}`
23.             `}`
24.           `]`
25.       `}`
26.    `}`

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| toUser | 否   | 接收成员帐号列表。多个接收者用竖线分隔，最多支持1000个 |
| toDept | 否   | 接收部门id列表。多个接收者用竖线分隔，最多支持100个。填0发送给组织架构全员 |
| toAll | 否   | 是否要发送给全体成员 |
| onlyOnline | 否   | 需要toAll时，此项必填。true：仅发送给全体在线成员，离线成员即使再上线也不会接收到该消息；false：发送给全体成员，离线成员再上线时也可以收到该消息 |
| msgType | 是   | 消息类型，这里固定为：sysMsg |
| title | 是   | 系统消息标题。最多允许64个字符 |
| popDuration | 否   | 弹窗显示时间，0及负数弹窗不消失，正数为对应显示秒数 |
| msg | 是   | 消息详细内容。系统消息内容支持(1)文本和(5)隐式链接 |

## 短信消息（短信网关收到的手机回复的短信）

1.  `{`
2.       `"toUser": "user1|user2|user3",`
3.       `"toDept": "deptId1|deptId2|deptId3",`
4.       `"msgType": "sms",`
5.       `"sms": {`
6.           `"from": "13854675829",`
7.          `"content": "it is a sms"`
8.       `}`
9.  `}`

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| toUser | 否   | 接收成员帐号列表。多个接收者用竖线分隔，最多支持1000个 |
| toDept | 否   | 接收部门id列表。多个接收者用竖线分隔，最多支持100个。填0发送给组织架构全员 |
| msgType | 是   | 消息类型，这里固定为：sms |
| from | 是   | 发送短信的手机号码 |
| content | 是   | 消息内容，支持表情，最长不超过600个字符，超出部分将自动截取 |

## 邮件消息

> 请在有度管理后台—>企业应用—>企业邮—>其他邮箱页面中找到AppID和EncodingAESKey进行开发。

1.  `{`
2.     `"toUser": "user1|user2|user3",`
3.     `"toEmail": "email1|email2|email3",`
4.     `"msgType": "mail",`
5.     `"mail": {`
6.         `"action": "$action",`
7.         `"subject": "$subject",`
8.         `"fromUser": "$fromUser",`
9.         `"fromEmail": "$fromEmail",`
10.         `"time": 1542699050,`
11.         `"link": "$link",`
12.         `"unreadCount": 5`
13.      `}`
14.  `}`

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| toUser | 否   | 接收成员帐号列表。多个接收者用竖线分隔，最多支持1000个 |
| toEmail | 否   | 接收成员邮件账号列表。多个接收者用竖线分隔，最多支持1000个。toUser不为空，toEmail值无效 |
| msgType | 是   | 消息类型，这里固定为：mail |
| action | 否   | 邮件消息类型。new: 新邮件，unread: 未读邮件数 |
| subject | 否   | 邮件主题。action为new时有效，可为空 |
| fromUser | 否   | 发送者帐号，action为new时有效 |
| fromEmail | 否   | 发送者邮件帐号，action为new时有效。fromUser不为空，fromEmail值无效 |
| time | 否   | 邮件发送时间。为空默认取服务器接收到消息的时间 |
| link | 否   | 邮件链接。action为new时有效，点此链接即可打开邮件，为空时点击邮件消息默认执行企业邮箱单点登录 |
| unreadCount | 否   | 未读邮件数。action为unread时有效 |
