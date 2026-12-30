package youdu

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/jmoiron/sqlx"
	"github.com/woeoio/vidii"

	_ "github.com/go-sql-driver/mysql"
)

// User 定义用户结构体
type table_t_trust struct {
	Buin    int    `db:"buin"`
	Secret  string `db:"secret"`
	Dnshost string `db:"dnshost"`
	Dnsport int    `db:"dnsport"`
}

// SaveSecret 向有度 MySQL 的 emoa_auth.t_trust 表写入 SSO secret。
//
// Deprecated: 仅兼容历史调用保留，该方法把有度数据库耦合进 SDK；新代码请由业务侧自行写入密钥表。
func (o *Sso) SaveSecret() error {
	// 向mysql的 emoa_auth 库 t_trust 表写入 secret
	if o.Secret == "" {
		return fmt.Errorf("secret不能为空")
	}
	// 数据库连接配置
	connStr := fmt.Sprintf("%s:%s@tcp(%s:%s)/emoa_auth?parseTime=true",
		o.YouduDBUser,
		o.YouduDBPassword,
		o.YouduDBServer,
		o.YouduDBPort)
	db, err := sqlx.Open("mysql", connStr)
	if err != nil {
		return fmt.Errorf("有度数据库连接失败：%s", err.Error())
	}
	defer db.Close()

	// 测试数据库连接
	err = db.Ping()
	if err != nil {
		return fmt.Errorf("有度数据库测试失败：%s", err.Error())
	}
	// 构造新的 auth 数据，o.Server 值是个url，可能是 https/http 请提取出域名和端口号
	urlObj, err := vidii.Http.ParseURL(o.Server)
	if err != nil {
		return fmt.Errorf("URL解析失败：%s", err.Error())
	}
	newAuth := table_t_trust{
		Buin:    o.Buin,
		Secret:  o.Secret,
		Dnshost: urlObj.Domain,
		Dnsport: urlObj.Port,
	}
	// 查询是否存在该 secret 的数据
	var auth table_t_trust
	err = db.Get(&auth, "SELECT * FROM t_trust WHERE secret = ?", o.Secret)
	if err != nil {
		// return fmt.Errorf("查询SSO密钥数据失败：%s", err.Error())
		// 执行插入操作
		query := `INSERT INTO t_trust (buin, secret, dnshost, dnsport)
			VALUES (:buin, :secret, :dnshost, :dnsport)`
		_, err = db.NamedExec(query, newAuth)
		if err != nil {
			return fmt.Errorf("插入SSO密钥数据失败：%s", err.Error())
		}
		return nil
	}

	// 如果存在记录就更新
	query := `UPDATE t_trust SET
			buin = :buin,
			dnshost = :dnshost,
			dnsport = :dnsport
			WHERE secret = :secret`
	_, err = db.NamedExec(query, newAuth)
	if err != nil {
		// 注意语法，where 之前不应该有逗号
		return fmt.Errorf("更新SSO密钥数据失败：%s", err.Error())
	}

	return nil
}

func (o *Sso) GetLoginLink(userId string) (string, error) {
	if userId == "" {
		return "", fmt.Errorf("userId不能为空")
	}
	if o.Secret == "" {
		return "", fmt.Errorf("secret不能为空")
	}
	reqData, err := json.Marshal(map[string]string{"secret": o.Secret, "account": userId})
	if err != nil {
		return "", fmt.Errorf("请求数据序列化失败: %w", err)
	}
	res, err := o.client().publicSend(o.context(), http.MethodPost, "/cgi/auth/reverseLoginToken", reqData, "application/json")
	if err != nil {
		return "", fmt.Errorf("请求登录key失败: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("请求返回失败状态：HTTP %d", res.StatusCode)
	}

	type ResponseData struct {
		Status struct {
			Code      int    `json:"code"`
			Message   string `json:"message"`
			CreatedAt string `json:"createdAt"`
		} `json:"status"`
		Token string `json:"token"`
	}
	var result ResponseData
	if err := json.Unmarshal(res.Body, &result); err != nil {
		return "", fmt.Errorf("解析响应数据失败: %w, 返回数据: %s", err, truncateForLog(res.Body, 512))
	}
	if result.Status.Code != 0 {
		return "", &APIError{Op: "cgi/auth/reverseLoginToken", Code: result.Status.Code, Msg: result.Status.Message}
	}
	if result.Token == "" {
		return "", fmt.Errorf("获取登录token失败：服务端返回空 token")
	}
	return fmt.Sprintf("yd://login?action=reverseLogin&token=%s", result.Token), nil
}

// UserInfo identify 接口返回的用户信息
type UserInfo struct {
	Account string `json:"account"`
	ChsName string `json:"chsName"`
	Gender  int    `json:"gender"`
	Mobile  string `json:"mobile"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
}

// GetUserInfoByToken 使用客户端带来的 identify token 获取用户信息
func (o *Sso) GetUserInfoByToken(token string) (*UserInfo, error) {
	if token == "" {
		return nil, fmt.Errorf("token不能为空")
	}
	apiPath := "/cgi/identify?token=" + url.QueryEscape(token)
	res, err := o.client().publicSend(o.context(), http.MethodGet, apiPath, nil, "")
	if err != nil {
		return nil, fmt.Errorf("请求用户信息失败: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("请求返回失败状态：HTTP %d", res.StatusCode)
	}

	type ResponseData struct {
		Status struct {
			Code      int    `json:"code"`
			Message   string `json:"message"`
			CreatedAt string `json:"createdAt"`
		} `json:"status"`
		UserInfo *UserInfo `json:"userInfo"`
	}
	var result ResponseData
	if err := json.Unmarshal(res.Body, &result); err != nil {
		return nil, fmt.Errorf("解析响应数据失败: %w, 返回数据: %s", err, truncateForLog(res.Body, 512))
	}
	if result.Status.Code != 0 {
		return nil, &APIError{Op: "cgi/identify", Code: result.Status.Code, Msg: result.Status.Message}
	}
	return result.UserInfo, nil
}
