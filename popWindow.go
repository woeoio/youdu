package youdu

import (
	"encoding/json"
	"fmt"

	"github.com/woeoio/youdu/model"
)

const API_PATH_POP_WINDOW string = "/cgi/popwindow"

// Send 发送弹窗消息
// 弹窗消息接口使用 app_id + msg_encrypt 格式（与常规 API 的 buin + appId + encrypt 不同）
// 响应无加密，直接返回全局状态码
func (o *PopWindowMsg) Send(toUser string, toDept string, popWindow model.PopWindow) error {
	if toUser == "" && toDept == "" {
		return fmt.Errorf("toUser和toDept不能同时为空")
	}
	if popWindow.URL == "" && popWindow.Tip == "" {
		return fmt.Errorf("url和tip不能同时为空")
	}
	c := o.client()

	msgJSON, err := json.Marshal(model.PopWindowReq{ToUser: toUser, ToDept: toDept, PopWindow: popWindow})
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

	res, op, err := c.postJSON(o.context(), API_PATH_POP_WINDOW, reqBody)
	if err != nil {
		return err
	}
	_, err = c.decodeAPIResult(res, op)
	return err
}
