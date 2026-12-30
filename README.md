# Youdu SDK（Go）

有度即时通服务端 Go SDK：覆盖官方 47 个 HTTP 接口（应用消息、会话消息、通讯录/部门/群、素材、头像、弹窗、角标、消息导出、全量覆盖、单点登录、第三方认证），并提供回调接收侧完整 SDK（验签、解密、强类型消息模型、`net/http` Handler 与应答构造）。

## 安装

```bash
go get github.com/woeoio/youdu
```

## 快速开始

```go
package main

import (
	"fmt"
	"log"

	"github.com/woeoio/youdu"
)

func main() {
	client, err := youdu.NewClient(youdu.Config{
		Server:        "https://youdu.example.com:7080",
		Buin:          123456,             // 企业号
		AppId:         "your_app_id",      // 应用 AppId
		EncodedAesKey: "your_aes_key",     // 管理后台应用配置里的 EncodingAESKey
	})
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// 获取用户资料
	user, err := client.Org().UserInfoGet("userId")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(user)

	// 发送应用文本消息（Receiver 自动去重并按 1000 用户 / 100 部门上限分批）
	err = client.AppMsg().SendTextMsgTo(youdu.Receiver{Users: []string{"userId"}}, "你好，有度！")
	if err != nil {
		log.Fatal(err)
	}
}
```

`Client` 按应用隔离（独立 token 缓存、限速器、HTTP 连接），可并发安全使用；多企业 / 多应用各建一个 `Client` 即可。

## Config 配置

| 字段 | 说明 | 默认值 |
| --- | --- | --- |
| `Server` | 有度服务器地址（必填），如 `https://youdu.example.com:7080` | - |
| `Buin` | 企业号（必填） | - |
| `AppId` | 应用 AppId（必填） | - |
| `EncodedAesKey` | 管理后台应用配置的 EncodingAESKey（必填，AES 密钥需解码为 16/24/32 字节） | - |
| `Timeout` | 单次 HTTP 请求超时 | 30s |
| `HTTPClient` | 自定义 `*http.Client`（代理、连接池、自定义超时等），非空时优先 | 内置客户端 |
| `TLSConfig` | 自定义 TLS 配置 | 跳过证书校验（兼容私有化自签名证书） |
| `RateLimit` / `RateLimitWindow` | 客户端级限速（每秒请求数 / 时间窗口） | 5 次/秒 |
| `DisableRateLimit` | 关闭该客户端的限速 | false |
| `Retry` | 瞬态错误重试配置（网络错误、5xx、系统繁忙）；`nil` 用默认 3 次指数退避 | `DefaultRetryConfig()` |
| `RawBinary` | `Media.Download` / `Avatar.Get` / `MsgExport.DownloadZip` 返回原始密文 | false（自动解密） |
| `Secret` | 单点登录 `SSO()` 使用的反向登录密钥 | 空 |

所有接口支持 `context.Context`：通过 `client.AppMsg().WithContext(ctx)....` 或 `org.WithContext(ctx)` 传入超时/取消。

## 错误处理

服务端 errcode 统一返回 `*APIError{Op, Code, Msg}`（实现 `error`）：

```go
user, err := client.Org().UserInfoGet("userId")
if err != nil {
	if youdu.IsUserNotFound(err) {
		// 错误码 300225/300001，或兼容旧服务端文案
	}
	var apiErr *youdu.APIError
	if errors.As(err, &apiErr) {
		log.Printf("op=%s code=%d msg=%s", apiErr.Op, apiErr.Code, apiErr.Msg)
	}
}
```

内置辅助：`APIError.IsTokenInvalid()`、`AsAPIError(err)`、`ErrorCode(err)`、`IsUserNotFound/IsUserExists/IsDeptExists`；错误码常量见 `errors.go`（`ErrCodeOK`、`ErrCodeAccessTokenExpired`、`ErrCodeUserExist`、`ErrCodeUserNotExist` 等）。

注意：`apiCall` 遇到 accessToken 失效（`100001/100002`）会自动清缓存重新取 token 并重试一次；瞬态错误按 `Retry` 配置指数退避重试。

## 功能模块

| 模块 | 获取方式 | 主要能力 |
| --- | --- | --- |
| 组织架构（用户/部门/群） | `client.Org()` | `UserCreate/Update/InfoGet/Save/BatchDelete/Quit/Restore/QuitSearch/UpdateState/GetEnableState/ExtendUpdate`、`DepartmentCreate/Update/Delete/ListGet/AliasListGet/SortUpdate/Save`、`GroupCreate/Update/Delete/InfoGet/ListGet/AddMember/DelMember/IsMember` |
| 应用消息 | `client.AppMsg()` | 9 种消息：文本、图片、文件、图文、隐式链接、外链、系统消息、短信、邮件；每种提供 `SendXxxMsg`（字符串接收者）与 `SendXxxMsgTo(Receiver, ...)`（自动分批） |
| 会话消息 | `client.Session()` | 会话创建/查询/修改；发送文本、图片、文件、语音、视频 |
| 素材管理 | `client.Media()` | `Upload`、`Download`（默认自动解密文件）、`Search` |
| 头像 | `client.Avatar()` | `Set`、`Get`（默认自动解密图片） |
| 弹窗 | `client.PopWindow()` | `Send` |
| 角标 | `client.Badge()` | `Set` |
| 消息导出 | `client.MsgExport()` | `DownloadZip`（默认自动解密 zip） |
| 全量覆盖 | `client.OrgReplace()` | `ReplaceAll`、`GetJobResult`、`ReplaceAllAndWait(ctx, req, pollInterval, onProgress)` |
| 第三方认证 | `client.ThirdAuth()` | `SetAuth`、`DecodeAuthData`（返回 `ThirdAuthData`） |
| 单点登录 | `client.SSO()` | `GetLoginLink`、`GetUserInfoByToken`（需 `Config.Secret`） |

### 应用消息示例

```go
// 直接传入用户/部门字符串（| 分隔），超限会返回明确错误
err := client.AppMsg().SendTextMsg("u1|u2", "1|2", "通知内容")

// 推荐：Receiver 自动去重、按官方上限自动分批
r := youdu.Receiver{Users: []string{"u1", "u2"}, Depts: []int{1, 2}}
err = client.AppMsg().SendTextMsgTo(r, "通知内容")
err = client.AppMsg().SendImageMsgTo(r, "media_id")
err = client.AppMsg().SendLinkMsgTo(r, "标题", "https://example.com", 0)
```

文本/短信内容超过 600 字符时自动截取（与官方行为一致）；`Receiver` 每批最多 1000 个用户、100 个部门。

### 素材/头像/导出（自动解密）

```go
data, info, err := client.Media().Download("media_id") // data 为解密后的真实文件字节，info 为文件名/大小
avatar, err := client.Avatar().Get("userId", 0)         // 0 大头像，1 小头像
zipBytes, err := client.MsgExport().DownloadZip("file_id")
```

如确需服务端原始密文，设置 `Config.RawBinary = true`；也可用 `youdu.DecryptBinary(cipher, key, appId)` 手动解密。

### 组织同步高阶封装

```go
opts := youdu.OrgSyncOptions{
	Concurrency: 4,
	OnProgress: func(p youdu.OrgSyncProgress) {
		log.Printf("[%s] %d/%d", p.Phase, p.Done, p.Total)
	},
}

// 拉取当前快照（部门 BFS + 各部门用户列表合并去重）
snapshot, err := youdu.FetchOrgSnapshot(ctx, client.Org(), opts)

// 对比当前与期望快照，得到新增/更新/删除的部门与用户
diff := youdu.DiffOrgSnapshots(snapshot, &desired)

// 仅计算差异不写入
diff, err = youdu.SyncOrg(ctx, client.Org(), &desired, youdu.OrgSyncOptions{DryRun: true})

// 执行差异：先建部门（父→子）、并发建/更新用户、批量删除多余用户（200/批）、最后删部门（子→父）
err = youdu.ApplyOrgDiff(ctx, client.Org(), diff, opts)
```

全量覆盖 + 轮询结果：

```go
res, err := client.OrgReplace().ReplaceAllAndWait(ctx, req, 2*time.Second, func(r *model.JobResult) {
	log.Printf("任务状态: result=%d desc=%s", r.Result, r.Desc)
})
```

## 回调 SDK

支持应用消息回调（text/image/file/sms）、会话消息回调（session_create/session_update/text/complex/file/audio/broadcast/system）、第三方认证回调（auth）与全量覆盖完成通知（event/org_replace_all）。

`CallbackHandler` 自动完成：校验 `toBuin/toApp` → 常数时间校验 `msg_signature`（`sha1(sort(token,timestamp,nonce,encrypt))`）→ AES 解密 → 解析为 `CallbackMessage` → 调用处理函数 → 写回应答。直接实现 `http.Handler`，可挂到 `net/http`、Gin、Echo 等框架。

```go
handler, err := youdu.NewCallbackHandler(youdu.CallbackConfig{
	Token:         "管理后台配置回调时生成的 token",
	EncodedAesKey: "应用 EncodingAESKey",
	AppId:         "应用 AppId",
	Buin:          123456, // 非 0 时校验 toBuin
})
if err != nil {
	log.Fatal(err)
}

handler.OnMessage(func(msg *youdu.CallbackMessage) *youdu.CallbackReply {
	switch msg.MsgType {
	case youdu.CallbackMsgTypeText:
		fmt.Println(msg.FromUser, msg.Text.Content)
		return youdu.OKReply()

	case youdu.CallbackMsgTypeSms:
		// 短信「成功/失败」发送状态会加密写入应答的 encrypt 字段
		return youdu.SmsReply(msg.Sms.Mobiles, nil)

	case youdu.CallbackMsgTypeAuth:
		if checkPassword(msg.FromUser, msg.Passwd) {
			return youdu.OKReply() // 0 认证成功
		}
		return youdu.NewReply(youdu.ErrCodeAccountAuthFailed, "认证失败") // 300002

	case youdu.CallbackMsgTypeEvent:
		fmt.Println("全量覆盖完成:", msg.Event.Type, msg.Event.JobId)
		return youdu.OKReply() // Handle 会自动回写明文 packageId

	default:
		return youdu.OKReply()
	}
})

http.Handle("/youdu/callback", handler)
log.Fatal(http.ListenAndServe(":8080", nil))
```

要点：

- `CallbackMessage.PackageId` / 各类 `Size` 使用 `FlexString`，兼容服务端返回字符串或数字；`msg.PackageId.String()` 取字符串。
- `CallbackMessage.Raw` 为解密后的原始 JSON，可访问未建模字段；未知 `msgType` 也能正常解码并分发。
- `complex` 兼容两种形态：图片消息（对象）→ `msg.Complex.Image`；图文混排（数组）→ `msg.Complex.Items`。
- 认证回调返回码：`0` 成功、`300002` 认证失败（`ErrCodeAccountAuthFailed`）、`300001` 账号不存在（`ErrCodeAccountNotExist`）、`-1` 内部错误。
- 自定义框架可只用 `handler.ParseRequest(r)` 拿到 `CallbackMessage`，再用 `handler.BuildReply(msg, reply)` 生成应答。
- 验签失败返回 `403`、报文/解密失败返回 `400`、处理函数 panic 返回 `500`。

## 兼容旧式结构体

v1.2 起旧式写法（直接填 `Server/Buin/AppId/EncodedAesKey`）保留为薄兼容层，内部转发到 `Client`，老代码无需改动即可升级：

```go
org := &youdu.Org{Server: "...", Buin: 123456, AppId: "...", EncodedAesKey: "..."}
user, err := org.UserInfoGet("userId")

app := &youdu.Appmsg{Server: "...", Buin: 123456, AppId: "...", EncodedAesKey: "..."}
err = app.SendTextMsg("u1", "", "hello")
```

旧式结构体共享全局 token 缓存与全局限速器（`youdu.SetGlobalRateLimiter(rate, window)` 可在启动时调整），不启用客户端内置瞬时重试；需要隔离/可配置能力时请使用 `NewClient`。`Sso.SaveSecret` 已标记 Deprecated（直接写有度数据库的方式不再推荐）。

## 示例

| 目录 | 内容 |
| --- | --- |
| [examples/send](./examples/send) | 发送应用文本消息（Receiver 分批） |
| [examples/callback](./examples/callback) | 回调服务：应用/会话消息、短信、认证、全量覆盖 |
| [examples/orgsync](./examples/orgsync) | 拉取组织快照、差异对比与同步（默认 DryRun） |
| [examples/sso](./examples/sso) | 反向登录链接与 identify 获取用户信息 |

## 测试与开发

```bash
go build ./...
go vet ./...
go test -race ./...
```

- 单元测试基于 `httptest` 模拟有度服务端（加解密、token 刷新、限流、重试、二进制解密、回调全类型、组织同步等）。
- `orgQun_test.go` 为真实环境集成测试，默认跳过；需设置 `YOUDU_TEST_*` 环境变量后运行。
- 开发日志见 [devlog](./devlog)，更新记录见 [CHANGELOG.md](./CHANGELOG.md)。

## 许可证

MIT License
