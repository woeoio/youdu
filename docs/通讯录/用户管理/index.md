

# 帮助中心

# 企业通讯录 用户管理

> 主动调用通用参数请参阅[全局说明](#41-136-%E4%B8%BB%E5%8A%A8%E8%B0%83%E7%94%A8)  
> SDK示例：[https://github.com/youduim/youdu-sdk-java](https://github.com/youduim/youdu-sdk-java)

## 创建用户

**请求说明**

POST方式请求URL:  
[http://\[SERVER:7080\]/cgi/user/create?accessToken=$access\_token](http://[SERVER:7080]/cgi/user/create?accessToken=$access_token)

**请求结构体**

1.  `{`
2.     `"userId": "$user_id",`
3.     `"name": "$user_name",`
4.     `"gender":  1,`
5.     `"mobile": "$user_mobile",`
6.     `"phone": "$user_phone",`
7.     `"email": "$user_email",`
8.     `"dept": [1,5],`
9.     `"enableState": 0,`
10.     `"shortCode": "$shot_code",`
11.     `"attrs": [{"name":"岗位1","value":"xxxx"}, {"name":"岗位2","value":"xxxx"}]`
12.  `}`

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| userId | 是   | 用户id(帐号)，企业内必须唯一。长度为1~64个字符（包括汉字和英文字母） |
| name | 是   | 用户名称。长度为0~64个字符（包括汉字和英文字母,可为空） |
| gender | 是   | 性别，整型。0表示男性，1表示女性 |
| mobile | 否   | 手机号码。企业内必须唯一 |
| phone | 否   | 电话号码 |
| email | 否   | 邮箱。长度为0~64个字符 |
| dept | 是   | 所属部门列表,不超过20个 |
| enableState | 否   | 用户状态（-1：禁用，1：已授权，0：未激活） |
| shortCode | 否   | 用户短号，长度为0~32个字符。（服务端版本要求 `>=v2023.3.1`，低版本请联系技术支持） |
| arrts | 否   | 自定义字段 |

**返回结果**

> 全局状态码

## 更新用户

**请求说明**

POST方式请求URL:  
[http://\[SERVER:7080\]/cgi/user/update?accessToken=$access\_token](http://[SERVER:7080]/cgi/user/update?accessToken=$access_token)

**请求结构体**

1.  `{`
2.     `"userId": "$user_id",`
3.     `"name": "$user_name",`
4.     `"gender":  1,`
5.     `"mobile": "$user_mobile",`
6.     `"phone": "$user_phone",`
7.     `"email": "$user_email",`
8.     `"dept": [3,5],`
9.     `"shortCode": "$shot_code",`
10.     `"attrs": [{"name":"岗位1","value":"xxxx"}, {"name":"岗位2","value":"xxxx"}]`
11.  `}`

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| userId | 是   | 用户id(帐号)，企业内必须唯一。长度为1~64个字符（包括汉字和英文字母） |
| name | 否   | 用户名称。长度为0~64个字符（包括汉字和英文字母，可为空） |
| gender | 否   | 性别，整型。0表示男性，1表示女性 |
| mobile | 否   | 手机号码。企业内必须唯一 |
| phone | 否   | 电话号码 |
| email | 否   | 邮箱。长度为0~64个字符 |
| dept | 否   | 所属部门列表,不超过20个 |
| shortCode | 否   | 用户短号，长度为0~32个字符。（服务端版本要求 `>=v2023.3.1`，低版本请联系技术支持） |
| arrts | 否   | 自定义字段 |

**返回结果**

> 全局状态码

## 更新用户部门职务信息

**请求说明**

POST方式请求URL:  
[http://\[SERVER:7080\]/cgi/user/positionupdate?accessToken=$access\_token](http://[SERVER:7080]/cgi/user/positionupdate?accessToken=$access_token)

**请求结构体**

1.  `{`
2.      `"userId": "$user_id",`
3.      `"deptId":4,`
4.      `"position":"工程师",`
5.      `"weight":2,`
6.      `"sortId":7`
7.  `}`

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| userId | 是   | 用户id(帐号)，企业内必须唯一。长度为1~64个字符（包括汉字和英文字母） |
| deptId | 是   | 部门Id。用户必须在该部门内 |
| position | 否   | 职务（服务端版本`>=v2023.3.1`如要清空职务传空字符串即可。低版本不支持清空职务） |
| weight | 否   | 职务权重。用户拥有多个职务时，权重值越大的职务排序越靠前 |
| sortId | 否   | 用户在部门中的排序，值越大排序越靠前 |

**返回结果**

> 全局状态码

## 删除用户

**请求说明**

GET方式请求URL:  
[http://\[SERVER:7080\]/cgi/user/delete?accessToken=$access\_token&userId=$user\_id](http://[SERVER:7080]/cgi/user/delete?accessToken=$access_token&userId=$user_id)

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| userId | 是   | 需要删除的帐号 |

**返回结果**

> 全局状态码

## 批量删除用户

**请求说明**

POST方式请求URL:  
[http://\[SERVER:7080\]/cgi/user/batchdelete?accessToken=$access\_token](http://[SERVER:7080]/cgi/user/batchdelete?accessToken=$access_token)

**请求结构体**

1.  `{`
2.     `"delList":["$userid_1", "$userid_2", "$userid_3"]`
3.  `}`

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| delList | 是   | 删除的帐号列表。最多支持200个 |

**返回结果**

> 全局状态码

## 获取用户信息

**请求说明**

GET方式请求URL:  
[http://\[SERVER:7080\]/cgi/user/get?accessToken=$access\_token&userId=$user\_id](http://[SERVER:7080]/cgi/user/get?accessToken=$access_token&userId=$user_id)

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| userId | 是   | 用户id |

**返回结果**

1.  `{`
2.      `"userId": "$user_id",`
3.      `"name": "$user_name",`
4.      `"gender":  $user_gender,`
5.      `"mobile": "$user_mobile",`
6.      `"phone": "$user_phone",`
7.      `"email": "$user_email",`
8.      `"dept": [1,2],`
9.      `"deptDetail": [`
10.          `{`
11.              `"deptId": 1,`
12.              `"position":"$position_1",`
13.              `"weight":3,`
14.              `"sortId":4`
15.          `},`
16.          `{`
17.              `"deptId": 2,`
18.              `"position":"$position_2",`
19.              `"weight":4,`
20.              `"sortId":2`
21.          `}`
22.      `]`
23.  `}`

| 参数  | 说明  |
| --- | --- |
| userId | 用户id |
| name | 用户名称 |
| gender | 性别。0表示男性，1表示女性 |
| mobile | 手机号码 |
| phone | 电话号码 |
| email | 邮箱  |
| dept | 所属部门列表 |
| deptDetail | 所在部门内的详细信息 |

deptDetail说明：

| 参数  | 说明  |
| --- | --- |
| deptId | 部门id |
| position | 职务名称 |
| weight | 职务权重。用户拥有多个职务时，权重值越大的职务排序越靠前 |
| sortId | 用户在部门中的排序，值越大排序越靠前 |

## 获取部门用户详细信息

**请求说明**

GET方式请求URL:  
[http://\[SERVER:7080\]/cgi/user/list?accessToken=$access\_token&deptId=$dept\_id](http://[SERVER:7080]/cgi/user/list?accessToken=$access_token&deptId=$dept_id)

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| deptId | 是   | 部门id |

**返回结果**

1.  `{`
2.      `"userList":[`
3.          `{`
4.              `"userId": "$user_id",`
5.              `"name": "$user_name",`
6.              `"gender":  $user_gender,`
7.              `"mobile": "$user_mobile",`
8.              `"phone": "$user_phone",`
9.              `"email": "$user_email",`
10.              `"dept": [1,2],`
11.              `"deptDetail": [`
12.                  `{`
13.                      `"deptId": 1,`
14.                      `"position":"$position_1",`
15.                      `"weight":3,`
16.                      `"sortId":2`
17.                  `},`
18.                  `{`
19.                      `"deptId": 2,`
20.                      `"position":"$position_2",`
21.                      `"weight":4,`
22.                      `"sortId":5`
23.                  `}`
24.              `]`
25.          `}`
26.      `]`
27.  `}`

| 参数  | 说明  |
| --- | --- |
| userList | 用户列表 |
| userId | 用户id |
| name | 用户名称 |
| gender | 性别。0表示男性，1表示女性 |
| mobile | 手机号码 |
| phone | 电话号码 |
| email | 邮箱  |
| dept | 所属部门列表 |
| deptDetail | 所在部门内的详细信息 |

deptDetail说明：

| 参数  | 说明  |
| --- | --- |
| deptId | 部门id |
| position | 职务名称 |
| weight | 职务权重。用户拥有多个职务时，权重值越大的职务排序越靠前 |
| sortId | 用户在部门中的排序，值越大排序越靠前 |

## 获取部门用户

**请求说明**

GET方式请求URL:  
[http://\[SERVER:7080\]/cgi/user/simplelist?accessToken=$access\_token&deptId=$dept\_id](http://[SERVER:7080]/cgi/user/simplelist?accessToken=$access_token&deptId=$dept_id)

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| deptId | 是   | 部门id |

**返回结果**

1.  `{`
2.          `"userList": [`
3.          `{`
4.              `"userId": "$user_id_1",`
5.              `"name": "$user_name_1",`
6.              `"gender": 0,`
7.              `"dept": [1, 2]`
8.          `}`
9.      `]`
10.  `}`

| 参数  | 说明  |
| --- | --- |
| userList | 用户列表 |
| userId | 用户id |
| name | 用户名称 |
| gender | 性别，整型。0表示男性，1表示女性 |
| dept | 所属部门列表 |

## 设置用户头像

**请求说明**

POST方式请求URL:  
[http://\[SERVER:7080\]/cgi/avatar/set?accessToken=$access\_token&userId=$user\_id](http://[SERVER:7080]/cgi/avatar/set?accessToken=$access_token&userId=$user_id)

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| userId | 是   | 用户id |
| file | 是   | 头像文件。采用multipart-form方式上传，以file作为表单名，加密后上传，加密方式详见加解密说明 |

**返回结果**

> 全局状态码

## 获取用户头像

**请求说明**

GET方式请求URL:  
[http://\[SERVER:7080\]/cgi/avatar/get?accessToken=$access\_token&userId=$user\_id&size=$avatar\_size](http://[SERVER:7080]/cgi/avatar/get?accessToken=$access_token&userId=$user_id&size=$avatar_size)

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| userId | 是   | 用户id |
| size | 否   | 头像大小：0-大头像；1-小头像； 不设置默认返回小头像 |

**返回结果**

成功时返回:

1.  `HTTP/1.1 200 OK`
2.  `Connection: close`
3.  `Content-Type: image/png`
4.  `Content-disposition: attachment;`
5.  `Date: Mon, 26 Feb 2018 17:20:18 GMT`
6.  `Cache-Control: no-cache, must-revalidate`
7.  `Content-Length: 339721`
8.  `//自定义encrypt参数，在header中返回`
9.  `encrypt: "$encrypt"`
10.  `//以下为http body，是加密后的头像二进制数据`
11.  `$avatar_bytes`

encrypt 解密后数据格式为：

1.  `{`
2.       `"size": $media_size`
3.  `}`

错误时返回:

> 全局状态码

## 更新用户拓展属性字段

**请求说明**

POST方式请求URL:  
[http://\[SERVER:7080\]/cgi/user/extend/update?accessToken=$access\_token](http://[SERVER:7080]/cgi/user/extend/update?accessToken=$access_token)

**请求结构体**

1.  `{`
2.      `"userId": "$user_id",`
3.      `"key"  : "needchangepwd",`
4.      `"value": "1",`
5.  `}`

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| userId | 是   | 用户id |
| key | 是   | 用户拓展属性关键字，目前支持：”needchangepwd”(用于设置账号下次登录必须修改密码) |
| value | 是   | 下次登录修改密码开关：”0”-关闭；”1”-开启 |

**返回结果**

> 全局状态码

## 查询用户激活状态

**请求说明**

GET方式请求URL:  
[http://\[SERVER:7080\]/cgi/user/enable/state?accessToken=$access\_token&userId=$userId](http://[SERVER:7080]/cgi/user/enable/state?accessToken=$access_token&userId=$userId)

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| userId | 是   | 用户id |

**返回结果**

成功时返回:

1.  `{`
2.      `"enableState": 0`
3.  `}`

| 参数  | 说明  |
| --- | --- |
| enableState | 用户状态（-1：禁用，1：已授权，0：未激活） |

错误时返回:

> 全局状态码

## 修改用户激活状态

**请求说明**

POST方式请求URL:  
[http://\[SERVER:7080\]/cgi/user/enable/stateupdate?accessToken=$access\_token](http://[SERVER:7080]/cgi/user/enable/stateupdate?accessToken=$access_token)

**[加密消息](#41-136)结构体**

1.  `{`
2.      `"userIdList": ["user1", "user2"],`
3.      `"enableState": -1`
4.  `}`

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| userIdList | 是   | 用户id列表 |
| enableState | 是   | 用户状态（-1：禁用，1：已授权，0：未激活） |

**返回结果**

> 全局状态码

## 用户离职

> 服务端版本要求 >=v2023.2.5

**请求说明**

POST方式请求URL: [http://\[SERVER:7080\]/cgi/user/quit?accessToken=$access\_token](http://[SERVER:7080]/cgi/user/quit?accessToken=$access_token)

**[加密消息](#41-136)结构体**

1.  `{`
2.      `"accList": ["user1", "user2"],`
3.      `"buin": 16xxxx`
4.  `}`

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| accList | 是   | 成员账号列表。字符串数组，最多支持1000个 |
| buin | 是   | 主机号 |

**返回结果**

| 参数  | 说明  |
| --- | --- |
| errcode | 错误码 0=修改成功，其他修改异常 |
| errmsg | 具体错误描述 |

**返回结果示例**

```json
{"errcode":0,"errmsg":"ok"}
```

## 用户离职恢复

> 服务端版本要求 >=v2023.2.5

**请求说明**

POST方式请求URL: [http://\[SERVER:7080\]/cgi/user/restore?accessToken=$access\_token](http://[SERVER:7080]/cgi/user/restore?accessToken=$access_token)

**[加密消息](#41-136)结构体**

1.  `{`
2.      `"gid": 11xxxxx，`
3.      `"account": "accountId"，`
4.      `"buin": 1666666`
5.  `}`

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| gid | 是   | 成员Gid |
| account | 否   | 成员账号, 与 gid 二选一 （服务端版本要求 `>=v2023.3.1`，低版本请联系技术支持） |
| buin | 是   | 企业主机号 |

**返回结果**

| 参数  | 说明  |
| --- | --- |
| errcode | 错误码 0=修改成功，其他修改异常 |
| errmsg | 具体错误描述 |

**返回结果示例**

```json
{"errcode":0,"errmsg":"ok"}
```

## 离职人员查询

> 服务端版本要求 >=v2023.2.5

**请求说明**

POST方式请求URL: [http://\[SERVER:7080\]/cgi/user/quit/search?accessToken=$access\_token](http://[SERVER:7080]/cgi/user/quit/search?accessToken=$access_token)

**[加密消息](#41-136)结构体**

1.  `{`
2.      `"buin": 1666666，`
3.      `"account": "accountId"`
4.  `}`

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| buin | 是   | 企业主机号 |
| account | 否   | 成员账号，为空查询全部 |

**返回结果**

| 参数  | 说明  |
| --- | --- |
| errcode | 错误码 0=成功 |
| errmsg | 具体错误描述 |

**返回结果示例**

```json
{"errcode":0,"errmsg":"ok"}
```
