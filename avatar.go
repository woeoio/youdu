package youdu

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"strings"
	"github.com/woeoio/youdu/model"
)

const (
	API_PATH_AVATAR_SET string = "/cgi/avatar/set"
	API_PATH_AVATAR_GET string = "/cgi/avatar/get"
)

// Set 设置用户头像
// userId: 用户ID
// fileData: 头像文件二进制数据
// 头像上传采用 multipart-form 方式，文件加密后上传
func (o *Avatar) Set(userId string, fileData []byte) error {
	if userId == "" {
		return fmt.Errorf("用户ID不能为空")
	}

	// 获取accessToken
	accessToken, err := Tools.GetAccessToken(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
	if err != nil {
		return fmt.Errorf("获取access_token失败: %v", err)
	}

	// 解码AES密钥
	aesKey, err := Tools.DecodeAESKey(o.EncodedAesKey)
	if err != nil {
		return err
	}

	// 加密文件数据
	fileEncrypt, err := Tools.AesEncrypt(fileData, aesKey, o.AppId)
	if err != nil {
		return fmt.Errorf("加密头像数据失败: %v", err)
	}

	// 构造multipart表单
	url := fmt.Sprintf("%s%s?accessToken=%s&userId=%s", o.Server, API_PATH_AVATAR_SET, accessToken, userId)
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// 添加 file 字段
	part, err := writer.CreateFormFile("file", "avatar")
	if err != nil {
		return fmt.Errorf("创建表单文件字段失败: %v", err)
	}
	if _, err := part.Write([]byte(fileEncrypt)); err != nil {
		return fmt.Errorf("写入文件数据失败: %v", err)
	}
	writer.Close()

	// 发送请求
	GetGlobalRateLimiter().Wait()
	client := getHTTPClient()
	resp, err := client.Post(url, writer.FormDataContentType(), &buf)
	if err != nil {
		return fmt.Errorf("设置用户头像失败: %v", err)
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

	if len(body) > 0 {
		var result model.UniApiResponse
		if err := json.Unmarshal(body, &result); err != nil {
			return fmt.Errorf("解析响应数据失败: %v", err)
		}
		if result.ErrCode != 0 {
			return &APIError{Op: "cgi/avatar/set", Code: result.ErrCode, Msg: result.ErrMsg}
		}
	}

	return nil
}

// Get 获取用户头像
// userId: 用户ID
// size: 头像大小，0-大头像，1-小头像
// 返回加密的头像二进制数据
func (o *Avatar) Get(userId string, size int) ([]byte, error) {
	if userId == "" {
		return nil, fmt.Errorf("用户ID不能为空")
	}

	// 获取accessToken
	accessToken, err := Tools.GetAccessToken(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
	if err != nil {
		return nil, fmt.Errorf("获取access_token失败: %v", err)
	}

	url := fmt.Sprintf("%s%s?accessToken=%s&userId=%s&size=%d", o.Server, API_PATH_AVATAR_GET, accessToken, userId, size)

	GetGlobalRateLimiter().Wait()
	client := getHTTPClient()
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("获取用户头像失败: %v", err)
	}
	defer func() {
		if resp != nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
	}()

	// 检查是否有错误（JSON响应表示错误）
	contentType := resp.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "application/json") {
		body, _ := io.ReadAll(resp.Body)
		var apiResp model.UniApiResponse
		if err := json.Unmarshal(body, &apiResp); err == nil && apiResp.ErrCode != 0 {
			return nil, &APIError{Op: "cgi/avatar/get", Code: apiResp.ErrCode, Msg: apiResp.ErrMsg}
		}
		return nil, fmt.Errorf("获取用户头像失败: 响应格式异常")
	}

	// 读取头像二进制数据（加密的）
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取头像数据失败: %v", err)
	}

	return body, nil
}
