

# 帮助中心

# 企业通讯录 部门管理

> 主动调用通用参数请参阅[全局说明](#41-136-%E4%B8%BB%E5%8A%A8%E8%B0%83%E7%94%A8)  
> SDK示例：[https://github.com/youduim/youdu-sdk-java](https://github.com/youduim/youdu-sdk-java)

## 创建部门

**请求说明**

POST方式请求URL:  
[http://\[SERVER:7080\]/cgi/dept/create?accessToken=$access\_token](http://[SERVER:7080]/cgi/dept/create?accessToken=$access_token)

请求结构体

1.  `{`
2.       `"id": $dept_id,`
3.       `"name": "$dept_name",`
4.       `"parentId": $parent_dept_id,`
5.       `"sortId": $sort_id,`
6.       `"alias":"alias"`
7.  `}`

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| id  | 否   | 部门id，整型。必须大于0 |
| name | 是   | 部门名称。不能超过32个字符（包括汉字和英文字母） |
| parentId | 是   | 父部门id。根部门id为0 |
| sortId | 否   | 整型。在父部门中的排序值。值越小排序越靠前。填0自动生成。同级部门不允许重复（推荐全局唯一） |
| alias | 否   | 字符串。部门id的别名（通常存放以字符串表示的部门id）。唯一不为空，相同会覆盖旧数据。 |

**返回结果**

1.  `{`
2.       `"id":  $dept_id`
3.  `}`

## 更新部门

**请求说明**

POST方式请求URL:  
[http://\[SERVER:7080\]/cgi/dept/update?accessToken=$access\_token](http://[SERVER:7080]/cgi/dept/update?accessToken=$access_token)

请求结构体

1.  `{`
2.       `"id": $dept_id,`
3.       `"name": "$dept_name",`
4.       `"parentId": $parent_dept_id,`
5.       `"sortId": $sort_id,`
6.       `"alias": "alias"`
7.  `}`

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| id  | 是   | 部门id，整型。不能修改根部门 |
| name | 否   | 部门名称。不能超过32个字符（包括汉字和英文字母） |
| parentId | 否   | 父部门id。根部门id为0 |
| sortId | 否   | 整型。在父部门中的排序值。值越大排序越靠前。填0自动生成（末尾）。 |
| alias | 否   | 字符串。部门id的别名（通常存放以字符串表示的部门id）。唯一不为空，相同会覆盖旧数据。 |

**返回结果**

> 全局状态码

## 删除部门

**请求说明**

GET方式请求URL:  
[http://\[SERVER:7080\]/cgi/dept/delete?accessToken=$access\_token&id=$dept\_id](http://[SERVER:7080]/cgi/dept/delete?accessToken=$access_token&id=$dept_id)

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| id  | 是   | 部门id，整型。不能删除根部门；不能删除含有子部门和成员的部门 |

**返回结果**

> 全局状态码

## 获取部门列表

**请求说明**

GET方式请求URL:  
[http://\[SERVER:7080\]/cgi/dept/list?accessToken=$access\_token&id=$dept\_id](http://[SERVER:7080]/cgi/dept/list?accessToken=$access_token&id=$dept_id)

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| id  | 是   | 部门id。获取指定部门及其下的直属子部门。根部门id为0 |

**返回结果**

1.  `{`
2.     `"deptList": [`
3.        `{`
4.           `"id": $dept_id_1,`
5.           `"name": "$dept_name_1",`
6.           `"parentId": $parent_dept_id,`
7.           `"sortId": $dept_sort_id`
8.        `},`
9.        `{`
10.           `"id": $dept_id_2,`
11.           `"name": "$dept_name_2",`
12.           `"parentId": $parent_dept_id,`
13.           `"sortId": $dept_sort_id`
14.        `}`
15.     `]`
16.  `}`

| 参数  | 说明  |
| --- | --- |
| deptList | 部门列表 |
| id  | 部门id |
| name | 部门名称 |
| parentId | 父部门id |
| sortId | 在父部门中的排序值 |

## 获取携带别名的部门ID列表

**请求说明**

GET方式请求URL:  
[http://\[SERVER:7080\]/cgi/dept/getid?accessToken=$access\_token&alias=$alias](http://[SERVER:7080]/cgi/dept/getid?accessToken=$access_token&alias=$alias)

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| alias | 否   | 部门alias。携带时查询该alias对应的部门id。不带alias参数时查询全部映射关系。 |

**返回结果**

*   带alias查询
    
    ```plain
    { "id":5 }
    ```
    
*   查询全部
    
    ```plain
    { "aliasList":[ { "id":1, "alias":"we3pj6cv" }, { "id":2, "alias":"zx37ivgm" } ] }
    ```
    

## 修改部门排序

> 服务端版本要求 `>=v2023.3.1`，低版本请联系技术支持

**请求说明**

POST方式请求URL: [http://\[SERVER:7080\]/cgi/dept/sort?accessToken=$access\_token](http://[SERVER:7080]/cgi/dept/sort?accessToken=$access_token)

**[加密消息](#41-136)结构体**

1.  `{`
2.      `"id": 1000,`
3.      `"behindDeptId": 1001`
4.  `}`

**参数说明**

| 参数  | 必须  | 说明  |
| --- | --- | --- |
| id  | 是   | 需要排序部门ID |
| behindDeptId | 是   | 排在那个部门的后面、传入这个部门的ID即可、0代表系统默认在目录结构的第一位 |

**返回结果**

| 参数  | 说明  |
| --- | --- |
| errcode | 错误码 0=修改成功，其他修改异常 |
| errmsg | 具体错误描述 |

**返回结果示例**

```json
{"errcode":0,"errmsg":"ok"}
```
