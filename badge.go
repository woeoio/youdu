package youdu

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"github.com/woeoio/youdu/model"
)

const API_PATH_SET_NOTICE string = "/cgi/set.ent.notice"

// Set 设置应用角标
// account: 成员账号
// count: 消息数
// tip: 提示内容（可选）
// 角标接口使用 app_id + msg_encrypt 格式，响应无加密
func (o *Badge) Set(account string, count int, tip string) error {
	if account == "" {
		return fmt.Errorf("成员账号不能为空")
	}

	// 解码AES密钥
	aesKey, err := Tools.DecodeAESKey(o.EncodedAesKey)
	if err != nil {
		return err
	}

	// 构造加密前的消息体
	msgData := model.SetNoticeReq{
		Account: account,
		Count:   count,
		Tip:     tip,
	}
	msgJSON, err := json.Marshal(msgData)
	if err != nil {
		return fmt.Errorf("序列化消息数据失败: %v", err)
	}

	// 加密消息
	msgEncrypt, err := Tools.AesEncrypt(msgJSON, aesKey, o.AppId)
	if err != nil {
		return fmt.Errorf("加密消息失败: %v", err)
	}

	// 构造请求体（角标接口格式：app_id + msg_encrypt）
	reqBody := struct {
		AppId      string `json:"app_id"`
		MsgEncrypt string `json:"msg_encrypt"`
	}{
		AppId:      o.AppId,
		MsgEncrypt: msgEncrypt,
	}
	reqData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("序列化请求数据失败: %v", err)
	}

	// 获取accessToken
	accessToken, err := Tools.GetAccessToken(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
	if err != nil {
		return fmt.Errorf("获取access_token失败: %v", err)
	}

	// 构造请求URL
	url := fmt.Sprintf("%s%s?accessToken=%s", o.Server, API_PATH_SET_NOTICE, accessToken)
	GetGlobalRateLimiter().Wait()

	// 发送请求
	client := getHTTPClient()
	resp, err := client.Post(url, "application/json", strings.NewReader(string(reqData)))
	if err != nil {
		return fmt.Errorf("设置角标失败: %v", err)
	}
	defer func() {
		if resp != nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应body失败: %v", err)
	}

	// 角标接口响应无加密，直接解析状态码
	var result model.UniApiResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("解析响应数据失败: %v | %s", err, string(body))
	}
	if result.ErrCode != 0 {
		return &APIError{Op: "cgi/set.ent.notice", Code: result.ErrCode, Msg: result.ErrMsg}
	}

	return nil
}
