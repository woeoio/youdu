package youdu

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"github.com/woeoio/vidii"

	"github.com/jmoiron/sqlx"

	_ "github.com/go-sql-driver/mysql"
)

// User 定义用户结构体
type table_t_trust struct {
	Buin    int    `db:"buin"`
	Secret  string `db:"secret"`
	Dnshost string `db:"dnshost"`
	Dnsport int    `db:"dnsport"`
}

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
	// 参数验证
	if userId == "" {
		return "", fmt.Errorf("userId不能为空")
	}

	// 构造请求URL
	url := fmt.Sprintf("%s/cgi/auth/reverseLoginToken", o.Server)

	// 构造请求体
	reqBody := map[string]string{
		"secret":  o.Secret,
		"account": userId,
	}

	// 将请求体序列化为JSON
	reqData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("请求数据序列化失败：%v", err)
	}

	// 使用全局复用的HTTP客户端
	client := getHTTPClient()
	GetGlobalRateLimiter().Wait()

	// 发送POST请求
	resp, err := client.Post(
		url,
		"application/json",
		strings.NewReader(string(reqData)),
	)
	if err != nil {
		return "", fmt.Errorf("请求登录key失败：%s", err.Error())
	}
	// 确保响应体被完全读取，即使出错也要读取，保证连接可以复用
	defer func() {
		if resp != nil {
			io.Copy(io.Discard, resp.Body) // 读取并丢弃剩余数据
			resp.Body.Close()
		}
	}()

	// 解析响应
	type ResponseData struct {
		Status struct {
			Code      int    `json:"code"`
			Message   string `json:"message"`
			CreatedAt string `json:"createdAt"`
		} `json:"status"`
		Token string `json:"token"`
	}

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("请求返回失败状态：%s, 请求URL：%s", resp.Status, url)
	}

	var result ResponseData
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		// 可能返回空body
		body, err2 := io.ReadAll(resp.Body)
		if err2 != nil {
			return "", fmt.Errorf("读取响应数据失败：%s", err2.Error())
		}
		return "", fmt.Errorf("解析响应数据失败：%s, 返回数据：%s, 请求URL：%s", err.Error(), string(body), url)
	}

	// 检查响应状态
	if result.Status.Code != 0 {
		return "", &APIError{Op: "cgi/auth/reverseLoginToken", Code: result.Status.Code, Msg: result.Status.Message}
	}

	return fmt.Sprintf("yd://login?action=reverseLogin&token=%s", result.Token), nil
}

type UserInfo struct {
	Account string `json:"account"`
	ChsName string `json:"chsName"`
	Gender  int    `json:"gender"`
	Mobile  string `json:"mobile"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
}

func (o *Sso) GetUserInfoByToken(token string) (*UserInfo, error) {
	if token == "" {
		return nil, fmt.Errorf("token不能为空")
	}

	url := fmt.Sprintf("%s/cgi/identify?token=%s", o.Server, token)

	client := getHTTPClient()
	GetGlobalRateLimiter().Wait()
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("请求用户信息失败：%s", err.Error())
	}
	defer func() {
		if resp != nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
	}()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("请求返回失败状态：%s, 请求URL：%s", resp.Status, url)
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
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		body, err2 := io.ReadAll(resp.Body)
		if err2 != nil {
			return nil, fmt.Errorf("读取响应数据失败：%s", err2.Error())
		}
		return nil, fmt.Errorf("解析响应数据失败：%s, 返回数据：%s, 请求URL：%s", err.Error(), string(body), url)
	}

	if result.Status.Code != 0 {
		return nil, &APIError{Op: "cgi/identify", Code: result.Status.Code, Msg: result.Status.Message}
	}

	return result.UserInfo, nil
}
