package model

// 用户信息结构体
type UserInfo struct {
	UserId      string               `json:"userId"`                // 用户id(帐号)，企业内必须唯一。长度为1~64个字符（包括汉字和英文字母）
	Name        string               `json:"name"`                  // 用户名称。长度为0~64个字符（包括汉字和英文字母,可为空）
	Gender      int                  `json:"gender"`                // 性别，整型。0表示男性，1表示女性
	Mobile      string               `json:"mobile,omitempty"`      // 手机号码。企业内必须唯一
	Phone       string               `json:"phone,omitempty"`       // 电话号码
	Email       string               `json:"email,omitempty"`       // 邮箱。长度为0~64个字符
	Dept        []int                `json:"dept"`                  // 所属部门列表,不超过20个
	EnableState int                  `json:"enableState,omitempty"` // 用户状态（-1：禁用，1：已授权，0：未激活）
	ShortCode   string               `json:"shortCode,omitempty"`   // 用户短号，长度为0~32个字符。（服务端版本要求 >=v2023.3.1，低版本请联系技术支持）
	Attrs       []UserInfoAttr       `json:"attrs,omitempty"`       // 自定义字段
	DeptDetail  []UserInfoDeptDetail `json:"deptDetail,omitempty"`  // 用户所属部门列表信息，用于查询用户资料的接口返回
}

// Attr 表示自定义字段的结构体
type UserInfoAttr struct {
	Name  string `json:"name"`  // 自定义字段名称
	Value string `json:"value"` // 自定义字段值
}

// 用户职务结构体
type UserInfoPos struct {
	UserID   string `json:"userId"`             // 用户ID，必须，长度为1~64个字符
	DeptID   int    `json:"deptId"`             // 部门ID，必须，用户必须在该部门内
	Position string `json:"position,omitempty"` // 职务，非必须，服务端版本 >=v2023.3.1 支持清空
	Weight   int    `json:"weight,omitempty"`   // 职务权重，非必须，值越大排序越靠前
	SortID   int    `json:"sortId,omitempty"`   // 用户在部门中的排序，非必须，值越大排序越靠前
}

// 用户所属部门列表信息
type UserInfoDeptDetail struct {
	DeptID   int    `json:"deptId"`   // 部门ID
	Position string `json:"position"` // 职务名称
	Weight   int    `json:"weight"`   // 职务权重，值越大排序越靠前
	SortID   int    `json:"sortId"`   // 用户在部门中的排序，值越大排序越靠前
}

// 部门下用户列表的结构体
type DepartmentUserListInfo struct {
	UserID string `json:"userId"` // 用户ID
	Name   string `json:"name"`   // 用户名称
	Gender int    `json:"gender"` // 性别：0表示男性，1表示女性
	Dept   []int  `json:"dept"`   // 所属部门id列表
}

// 部门下用户列表的结构体 响应结构体，包含用户列表
type DepartmentUserList struct {
	UserList []DepartmentUserListInfo `json:"userList"` // 用户列表
}

/*------------------------------------------------------------------------------------*/

// DepartmentInfo 部门信息结构体
type DepartmentInfo struct {
	Id       int    `json:"id,omitempty"`     // 部门id，整型。必须大于0
	Name     string `json:"name"`             // *部门名称。不能超过32个字符（包括汉字和英文字母）
	ParentId int    `json:"parentId"`         // *父部门id。根部门id为0
	SortId   int    `json:"sortId,omitempty"` // 整型。在父部门中的排序值。值越小排序越靠前。填0自动生成。同级部门不允许重复（推荐全局唯一）
	Alias    string `json:"alias,omitempty"`  // 字符串。部门id的别名（通常存放以字符串表示的部门id）。唯一不为空，相同会覆盖旧数据。
}

type DepartmentList struct {
	DeptList []DepartmentInfo `json:"deptList"` // 部门列表
}

// DepartmentAliasInfo 部门别名信息结构体
type DepartmentAliasInfo struct {
	Id    int    `json:"id"`    // 部门id
	Alias string `json:"alias"` // 部门别名
}

// DepartmentAliasList 部门别名列表
type DepartmentAliasList struct {
	DeptList []DepartmentAliasInfo `json:"aliasList"` // 部门别名列表
}

// DepartmentSort 部门修改排序结构体
type DepartmentSort struct {
	Id           int `json:"id"`           // 需要排序部门ID
	BehindDeptId int `json:"behindDeptId"` // 排在那个部门的后面、传入这个部门的ID即可、0代表系统默认在目录结构的第一位
}

// GroupInfo 群信息结构体
type GroupInfo struct {
	Id      string        `json:"id"`      // 群ID
	Name    string        `json:"name"`    // 群名称
	Members []GroupMember `json:"members"` // 群成员列表
}

// GroupMember 群成员信息结构体
type GroupMember struct {
	Account string `json:"account"` // 用户账号
	Name    string `json:"name"`    // 用户名称
	Mobile  string `json:"mobile"`  // 手机号码
}

// GroupList 群列表结构体
type GroupList struct {
	GroupList []GroupListItem `json:"groupList"` // 群列表
}

// GroupListItem 群列表项结构体
type GroupListItem struct {
	Id   string `json:"id"`   // 群ID
	Name string `json:"name"` // 群名称
}

/*------------------------------------------------------------------------------------*/

// DeptUserDetailList 部门用户详细信息列表（/cgi/user/list 返回）
type DeptUserDetailList struct {
	UserList []UserInfo `json:"userList"`
}

// UserExtendUpdate 更新用户扩展属性请求
type UserExtendUpdate struct {
	UserId string `json:"userId"` // 用户id
	Key    string `json:"key"`    // 扩展属性关键字，目前支持：needchangepwd
	Value  string `json:"value"`  // 属性值
}

// UserEnableState 用户激活状态查询结果
type UserEnableState struct {
	EnableState int `json:"enableState"` // 用户状态（-1：禁用，1：已授权，0：未激活）
}

// UserQuitSearchReq 离职人员查询请求
type UserQuitSearchReq struct {
	Buin    int    `json:"buin"`              // 企业主机号
	Account string `json:"account,omitempty"` // 成员账号，为空查询全部
}

// UserBatchDeleteReq 批量删除用户请求
type UserBatchDeleteReq struct {
	DelList []string `json:"delList"` // 删除的帐号列表，最多200个
}

/*------------------------------------------------------------------------------------*/

// ReplaceAllReq 全量覆盖请求
type ReplaceAllReq struct {
	DeptList  []DepartmentInfo      `json:"deptList,omitempty"`  // 部门列表
	UserList  []ReplaceAllUserInfo  `json:"userList"`            // 用户列表
	Callback  *ReplaceAllCallback   `json:"callback,omitempty"`  // 回调信息
}

// ReplaceAllUserInfo 全量覆盖用户信息（扩展自 UserInfo，增加 authType 和 passwd）
type ReplaceAllUserInfo struct {
	UserId     string               `json:"userId"`
	Name       string               `json:"name"`
	Gender     int                  `json:"gender"`
	Mobile     string               `json:"mobile,omitempty"`
	Phone      string               `json:"phone,omitempty"`
	Email      string               `json:"email,omitempty"`
	Dept       []int                `json:"dept"`
	DeptDetail []UserInfoDeptDetail `json:"deptDetail,omitempty"`
	AuthType   int                  `json:"authType,omitempty"`  // 认证方式：0本地认证，2第三方认证
	Passwd     string               `json:"passwd,omitempty"`    // 原始密码md5加密后转16进制的小写字符串
}

// ReplaceAllCallback 全量覆盖回调信息
type ReplaceAllCallback struct {
	URL   string `json:"url,omitempty"`   // 接收通知的地址
	Token string `json:"token,omitempty"` // 用于生成签名
}

// ReplaceAllResult 全量覆盖结果
type ReplaceAllResult struct {
	JobId string `json:"jobId"` // 任务ID
}

// JobResult 任务结果
type JobResult struct {
	Type   string `json:"type"`   // 任务类型，如 org_replace_all
	Result int    `json:"result"` // 任务状态：1进行中，2已存在，3成功，4失败
	Desc   string `json:"desc"`   // 结果描述
}

/*------------------------------------------------------------------------------------*/

// SessionInfo 会话信息
type SessionInfo struct {
	SessionId string   `json:"sessionId"` // 会话ID
	Title     string   `json:"title"`     // 会话标题
	Owner     string   `json:"owner"`     // 会话创建者
	Version   int64    `json:"version"`   // 会话版本号
	Type      string   `json:"type"`      // 会话类型：multi多人会话
	Member    []string `json:"member"`    // 会话成员账号列表
}

// SessionCreateReq 创建会话请求
type SessionCreateReq struct {
	Title   string   `json:"title"`            // 会话标题
	Creator string   `json:"creator"`          // 创建者账号
	Type    string   `json:"type,omitempty"`   // 会话类型，仅支持 multi
	Member  []string `json:"member"`           // 成员账号列表（含创建者，>=3人）
}

// SessionUpdateReq 修改会话请求
type SessionUpdateReq struct {
	SessionId string   `json:"sessionId"`              // 会话ID
	OpUser    string   `json:"opUser"`                 // 操作者账号
	Title     string   `json:"title,omitempty"`         // 会话标题
	AddMember []string `json:"addMember,omitempty"`     // 新增成员
	DelMember []string `json:"delMember,omitempty"`     // 删除成员
}

/*------------------------------------------------------------------------------------*/

// PopWindow 弹窗消息内容
type PopWindow struct {
	URL      string `json:"url,omitempty"`      // 弹窗打开URL
	Tip      string `json:"tip,omitempty"`      // 提示内容
	Title    string `json:"title,omitempty"`    // 窗口标题
	Width    int    `json:"width,omitempty"`    // 弹窗宽度
	Height   int    `json:"height,omitempty"`   // 弹窗高度
	Duration int    `json:"duration,omitempty"` // 停留时间（秒），0默认5秒，-1永久
	Position int    `json:"position,omitempty"` // 位置：0中央，1左上，2右上，3右下，4左下
	NoticeId string `json:"notice_id,omitempty"` // 通知ID，防重复
	PopMode  int    `json:"pop_mode,omitempty"`  // 打开方式：1浏览器，2窗口
}

// PopWindowReq 弹窗消息加密前请求
type PopWindowReq struct {
	ToUser    string    `json:"toUser,omitempty"`    // 接收用户，|分隔
	ToDept    string    `json:"toDept,omitempty"`    // 接收部门，|分隔
	PopWindow PopWindow `json:"popWindow"`           // 弹窗内容
}

/*------------------------------------------------------------------------------------*/

// SetNoticeReq 设置角标加密前请求
type SetNoticeReq struct {
	Account string `json:"account"`           // 成员账号
	Count   int    `json:"count"`             // 消息数
	Tip     string `json:"tip,omitempty"`     // 提示内容
}

/*------------------------------------------------------------------------------------*/

// MediaUploadResult 上传素材返回
type MediaUploadResult struct {
	MediaId string `json:"mediaId"` // 素材媒体文件ID
}

// MediaSearchResult 查询素材文件信息返回
type MediaSearchResult struct {
	Name string `json:"name"` // 文件名称
	Size int64  `json:"size"` // 文件大小
}

// MediaDownloadInfo 下载素材文件解密后的信息
type MediaDownloadInfo struct {
	Name string `json:"name"` // 文件名称
	Size int64  `json:"size"` // 文件大小
}
