package youdu

import (
	"encoding/json"
	"fmt"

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
	c := o.client()
	if c == nil {
		return fmt.Errorf("客户端未初始化")
	}

	msgJSON, err := json.Marshal(model.SetNoticeReq{Account: account, Count: count, Tip: tip})
	if err != nil {
		return fmt.Errorf("序列化消息数据失败: %w", err)
	}
	msgEncrypt, err := c.encryptString(msgJSON)
	if err != nil {
		return fmt.Errorf("加密消息失败: %w", err)
	}

	reqBody := struct {
		AppId      string `json:"app_id"`
		MsgEncrypt string `json:"msg_encrypt"`
	}{AppId: c.cfg.AppId, MsgEncrypt: msgEncrypt}

	res, op, err := c.postJSON(o.context(), API_PATH_SET_NOTICE, reqBody)
	if err != nil {
		return err
	}
	// 角标接口响应无加密，直接解析状态码
	_, err = c.decodeAPIResult(res, op)
	return err
}
