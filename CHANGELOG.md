# Changelog

本项目的所有重要变更均记录在此文件中。版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

## [v1.2.0] - 2026-12-30

> 按《SDK 现状评估与优化建议》四阶段完成整体优化：止血与地基 → 统一 Client → 回调 SDK / 二进制解密 → 体验增强。
> 旧式结构体（`youdu.Org{}`、`youdu.Appmsg{}` 等）保持兼容，但部分行为有变更，升级前请阅读「不兼容变更」。

### 新增

- **统一客户端 `Client` / `Config`**
  - `NewClient(cfg)` / `MustNewClient(cfg)`：校验必填项与 AES 密钥长度（16/24/32 字节），按应用隔离 token 缓存、限速器与 HTTP 连接。
  - 可配置 `Timeout`、`HTTPClient`、`TLSConfig`、`RateLimit`、`RateLimitWindow`、`DisableRateLimit`、`Retry`、`RawBinary`、`Secret`；`Close()` 释放限速器 goroutine。
  - 所有接口支持 `context.Context`（`WithContext(ctx)`）。
  - 子模块入口：`Org()`、`AppMsg()`、`Session()`、`Media()`、`Avatar()`、`PopWindow()`、`Badge()`、`MsgExport()`、`ThirdAuth()`、`OrgReplace()`、`SSO()`。
- **回调解密与处理 SDK（`callback.go`）**
  - `CallbackHandler` / `CallbackConfig`：校验 `toBuin/toApp`、常数时间验签、AES 解密、请求体大小限制，直接实现 `http.Handler`。
  - 强类型消息模型：应用回调 `text/image/file/sms`；会话回调 `session_create/session_update/text/complex(对象或数组)/file/audio/broadcast/system`；第三方认证 `auth`；事件通知 `event`（`org_replace_all`）。
  - `FlexString` 兼容 `packageId` / `size` 的字符串与数字形态；`CallbackMessage.Raw` 保留解密后原始 JSON。
  - 应答构造：`OKReply()`、`NewReply(code, msg)`、`SmsReply(success, fail)`（加密写入 `encrypt`）；全量覆盖通知默认回写明文 `packageId`。
  - `ParseRequest(r)` / `Decode(body, sig)` / `BuildReply(msg, reply)` 可拆开用于任意 Web 框架。
- **二进制下载自动解密**
  - `Media.Download`、`Avatar.Get`、`MsgExport.DownloadZip` 默认返回解密后的真实文件字节（`Config.RawBinary=true` 返回原始密文）；新增包级 `DecryptBinary`、`EncryptBinary`。
- **Receiver 自动分批与参数校验**
  - `Receiver{Users, Depts}`：去重并按官方上限（用户 ≤1000、部门 ≤100）自动分批；`AppMsg` 新增 8 个 `SendXxxMsgTo(receiver, ...)` 方法。
  - 直接传字符串时校验 `toUser ≤1000`、`toDept ≤100`；文本/短信内容超过 600 字符自动截取；图文/外链最多 5 条。
- **组织同步高阶封装**
  - `FetchOrgSnapshot(ctx, org, opts)`（并发拉取部门树与用户并合并去重、进度回调）。
  - `DiffOrgSnapshots(current, desired)`（部门按层级排序：新增父→子、删除子→父）。
  - `ApplyOrgDiff(ctx, org, diff, opts)`（并发/重试/进度/用户 200 一批批量删除）。
  - `SyncOrg(ctx, org, desired, opts)`（拉取→差异→执行，支持 `DryRun`）。
  - `OrgReplace.ReplaceAllAndWait(ctx, req, pollInterval, onProgress)` 轮询直至任务完成/失败。
- **示例与工程化**
  - 新增 `examples/send`、`examples/callback`、`examples/orgsync`、`examples/sso`。
  - 新增 GitHub Actions CI（build / vet / `go test -race`）。
  - 新增 `CHANGELOG.md`，重写 `README.md`。

### 修复

- 清理硬编码真实凭据（删除 `test.go`，`cmd/main.go` 改为读取环境变量做只读查询，集成测试默认跳过）。
- AES IV 改为规范的 `key[:16]`（与官方 Java SDK 一致）；`parseRawMsg` 先校验长度再切片，修复损坏密文导致的越界 panic。
- accessToken 失效（`100001/100002`）自动清缓存刷新并重试一次；修复 `ExpireIn ≤ 300` 时缓存立即过期的问题。
- 限速覆盖 `PopWindow.Send`、`Badge.Set`、`Media`、`Avatar`、`MsgExport`、`SSO` 等全部接口；`SetGlobalRateLimiter` 关闭旧限速器不再泄漏 ticker。
- `Org.DepartmentAliasListGet` 条件取反导致 alias 查询失效；`Org.DeptClearAsync` 并发计数数据竞争。
- `UserSave` 不再吞掉模糊查询错误，仅在明确用户不存在时创建；`DepartmentSave` 改用 `IsDeptExists`。
- 错误信息不再拼接明文请求 JSON 与密文。

### 变更（不兼容）

- 旧式结构体 `Org/Appmsg/...` 新增未导出字段 `bound`/`ctx`：仍可直接以字段字面量构造，但无法再跨包以位置字面量初始化（`Org{...}` 仅支持字段名写法，极少数旧代码可能受影响）。
- `ThirdAuth.DecodeAuthData` 返回类型改名为导出的 `ThirdAuthData`（保留 `tThirdAuthData` 别名）。
- 下载类接口（`Media.Download`、`Avatar.Get`、`MsgExport.DownloadZip`）默认返回值由「服务端原始密文」改为「解密后的真实字节」；需要密文请设置 `Config.RawBinary = true` 或使用旧式结构体（旧式结构体共享该行为，按 SDK 默认自动解密设计，可通过 `RawBinary` 的 Client 控制）。
- 应用消息直接发送时超限（toUser >1000 / toDept >100）由服务端报错改为 SDK 前置返回错误；文本/短信超过 600 字符由服务端截取改为 SDK 预截取。
- `Sso.SaveSecret` 与 `Sso` 的 `YouduDB*` 字段标记为 Deprecated（保留兼容）。

### 测试

- 新增 `aes_test.go`、`common_test.go`、`client_test.go`、`callback_test.go`、`receiver_test.go`、`orgsync_test.go`，全部基于 `httptest` 模拟服务端，覆盖加解密、签名、token 刷新、限速、重试、二进制解密、回调全类型与安全校验、Receiver 分批、组织同步与全量覆盖轮询。

## [v1.1.1] - 2026-12-25

- 修复文档目录名中的 `【】` 字符导致 Go module zip 无法拉取的问题（`docs` 目录重命名）。
- module 路径改为 `github.com/woeoio/youdu`。

## [v1.0.0]

- 初始版本：覆盖官方服务端 HTTP 接口（组织架构、消息、素材、单点登录、第三方认证等）。
