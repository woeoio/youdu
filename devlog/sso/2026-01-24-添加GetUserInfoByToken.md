# 2026-01-24 添加 GetUserInfoByToken 函数

## 需求
根据单点登录文档，添加通过 token 获取用户信息的接口。

## 实现
在 `sso.go` 中新增：
- `UserInfo` 结构体：包含用户账号、姓名、性别、手机、电话、邮箱
- `GetUserInfoByToken(token string)` 函数

## 功能说明
1. 验证 token 参数非空
2. 发送 GET 请求到有度单点登录接口：`/cgi/identify?token=$token`
3. 解析响应，返回用户信息或错误

## 响应格式
```json
{
  "status": {
    "code": 0,
    "message": "Action completed successful",
    "createdAt": "2017-01-01 10:00:00"
  },
  "userInfo": {
    "account": "$account",
    "chsName": "$chs_name",
    "gender": 1,
    "mobile": "$mobile",
    "phone": "$phone",
    "email": "$email"
  }
}
```
