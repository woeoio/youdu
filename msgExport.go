package youdu

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"github.com/woeoio/youdu/model"
)

const API_PATH_MSG_DOWNLOAD_ZIP string = "/cgi/session/msg/download.zip"

// DownloadZip 下载会话消息转出的zip压缩包
// fileId: 压缩包ID（从自定义菜单跳转URL的file_id参数获取）
// 返回加密的zip二进制数据
func (o *MsgExport) DownloadZip(fileId string) ([]byte, error) {
	if fileId == "" {
		return nil, fmt.Errorf("fileId不能为空")
	}

	// 获取accessToken
	accessToken, err := Tools.GetAccessToken(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
	if err != nil {
		return nil, fmt.Errorf("获取access_token失败: %v", err)
	}

	// 解码AES密钥
	aesKey, err := Tools.DecodeAESKey(o.EncodedAesKey)
	if err != nil {
		return nil, err
	}

	// 构造请求
	url := fmt.Sprintf("%s%s?accessToken=%s", o.Server, API_PATH_MSG_DOWNLOAD_ZIP, accessToken)
	reqData := struct {
		FileId string `json:"file_id"`
	}{
		FileId: fileId,
	}
	reqJSON, err := json.Marshal(reqData)
	if err != nil {
		return nil, fmt.Errorf("序列化请求数据失败: %v", err)
	}

	encrypt, err := Tools.AesEncrypt(reqJSON, aesKey, o.AppId)
	if err != nil {
		return nil, fmt.Errorf("加密请求数据失败: %v", err)
	}

	reqBody := model.UniApiRequest{
		Buin:    o.Buin,
		AppId:   o.AppId,
		Encrypt: encrypt,
	}
	reqBodyJSON, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求体失败: %v", err)
	}

	// 发送请求
	GetGlobalRateLimiter().Wait()
	client := getHTTPClient()
	resp, err := client.Post(url, "application/json", bytes.NewReader(reqBodyJSON))
	if err != nil {
		return nil, fmt.Errorf("下载消息数据失败: %v", err)
	}
	defer func() {
		if resp != nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
	}()

	// 检查是否有错误
	contentType := resp.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "application/json") {
		body, _ := io.ReadAll(resp.Body)
		var apiResp model.UniApiResponse
		if err := json.Unmarshal(body, &apiResp); err == nil && apiResp.ErrCode != 0 {
			return nil, &APIError{Op: "cgi/session/msg/download.zip", Code: apiResp.ErrCode, Msg: apiResp.ErrMsg}
		}
		return nil, fmt.Errorf("下载消息数据失败: 响应格式异常")
	}

	// 读取加密的zip数据
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应body失败: %v", err)
	}

	return body, nil
}
