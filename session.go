package youdu

import (
	"encoding/json"
	"fmt"
	"github.com/woeoio/youdu/model"
)

const (
	API_PATH_SESSION_CREATE string = "/cgi/session/create"
	API_PATH_SESSION_GET    string = "/cgi/session/get"
	API_PATH_SESSION_UPDATE string = "/cgi/session/update"
	API_PATH_SESSION_SEND   string = "/cgi/session/send"
)

// 创建会话（单人会话不需要创建，多人会话成员数>=3）
func (o *SessionMsg) SessionCreate(data model.SessionCreateReq) (*model.SessionInfo, error) {
	api := API_PATH_SESSION_CREATE
	if len(data.Member) < 3 {
		return nil, fmt.Errorf("多人会话成员数必须在3人及以上")
	}
	resp, err := Tools.ApiRequest(o.Server, o.Buin, o.AppId, o.EncodedAesKey, api, data)
	if err != nil {
		return nil, err
	}
	var sessionInfo model.SessionInfo
	if err := json.Unmarshal(resp, &sessionInfo); err != nil {
		return nil, err
	}
	return &sessionInfo, nil
}

// 获取会话
func (o *SessionMsg) SessionGet(sessionId string) (*model.SessionInfo, error) {
	api := fmt.Sprintf("%s?sessionId=%s", API_PATH_SESSION_GET, sessionId)
	if sessionId == "" {
		return nil, fmt.Errorf("会话ID不能为空")
	}
	resp, err := Tools.ApiRequest(o.Server, o.Buin, o.AppId, o.EncodedAesKey, api, nil)
	if err != nil {
		return nil, err
	}
	var sessionInfo model.SessionInfo
	if err := json.Unmarshal(resp, &sessionInfo); err != nil {
		return nil, err
	}
	return &sessionInfo, nil
}

// 修改会话（可修改标题、添加/删除成员）
func (o *SessionMsg) SessionUpdate(data model.SessionUpdateReq) (*model.SessionInfo, error) {
	api := API_PATH_SESSION_UPDATE
	if data.SessionId == "" {
		return nil, fmt.Errorf("会话ID不能为空")
	}
	resp, err := Tools.ApiRequest(o.Server, o.Buin, o.AppId, o.EncodedAesKey, api, data)
	if err != nil {
		return nil, err
	}
	var sessionInfo model.SessionInfo
	if err := json.Unmarshal(resp, &sessionInfo); err != nil {
		return nil, err
	}
	return &sessionInfo, nil
}

// 发送会话文本消息
func (o *SessionMsg) SendTextMsg(sessionId string, receiver string, sender string, content string) error {
	api := API_PATH_SESSION_SEND
	if sender == "" {
		return fmt.Errorf("发送者账号不能为空")
	}
	msg := model.SessionTextMessage{
		SessionId: sessionId,
		Receiver:  receiver,
		Sender:    sender,
		MsgType:   "text",
		Text: model.TextMessageText{
			Content: content,
		},
	}
	_, err := Tools.ApiRequest(o.Server, o.Buin, o.AppId, o.EncodedAesKey, api, msg)
	return err
}

// 发送会话图片消息
func (o *SessionMsg) SendImageMsg(sessionId string, receiver string, sender string, mediaID string) error {
	api := API_PATH_SESSION_SEND
	if sender == "" {
		return fmt.Errorf("发送者账号不能为空")
	}
	msg := model.SessionImageMessage{
		SessionId: sessionId,
		Receiver:  receiver,
		Sender:    sender,
		MsgType:   "image",
		Image: model.ImageMessageImage{
			MediaID: mediaID,
		},
	}
	_, err := Tools.ApiRequest(o.Server, o.Buin, o.AppId, o.EncodedAesKey, api, msg)
	return err
}

// 发送会话文件消息
func (o *SessionMsg) SendFileMsg(sessionId string, receiver string, sender string, mediaID string, fileName string, fileSize int64) error {
	api := API_PATH_SESSION_SEND
	if sender == "" {
		return fmt.Errorf("发送者账号不能为空")
	}
	msg := model.SessionFileMessage{
		SessionId: sessionId,
		Receiver:  receiver,
		Sender:    sender,
		MsgType:   "file",
		File: model.SessionFileInfo{
			MediaID: mediaID,
			Name:    fileName,
			Size:    fileSize,
		},
	}
	_, err := Tools.ApiRequest(o.Server, o.Buin, o.AppId, o.EncodedAesKey, api, msg)
	return err
}

// 发送会话语音消息
func (o *SessionMsg) SendVoiceMsg(sessionId string, receiver string, sender string, mediaID string) error {
	api := API_PATH_SESSION_SEND
	if sender == "" {
		return fmt.Errorf("发送者账号不能为空")
	}
	msg := model.SessionVoiceMessage{
		SessionId: sessionId,
		Receiver:  receiver,
		Sender:    sender,
		MsgType:   "voice",
		Voice: model.SessionVoiceInfo{
			MediaID: mediaID,
		},
	}
	_, err := Tools.ApiRequest(o.Server, o.Buin, o.AppId, o.EncodedAesKey, api, msg)
	return err
}

// 发送会话视频消息
func (o *SessionMsg) SendVideoMsg(sessionId string, receiver string, sender string, mediaID string) error {
	api := API_PATH_SESSION_SEND
	if sender == "" {
		return fmt.Errorf("发送者账号不能为空")
	}
	msg := model.SessionVideoMessage{
		SessionId: sessionId,
		Receiver:  receiver,
		Sender:    sender,
		MsgType:   "video",
		Video: model.SessionVideoInfo{
			MediaID: mediaID,
		},
	}
	_, err := Tools.ApiRequest(o.Server, o.Buin, o.AppId, o.EncodedAesKey, api, msg)
	return err
}
