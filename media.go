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
	API_PATH_MEDIA_UPLOAD string = "/cgi/media/upload"
	API_PATH_MEDIA_GET    string = "/cgi/media/get"
	API_PATH_MEDIA_SEARCH string = "/cgi/media/search"
)

// Upload 上传素材文件
// mediaType: image/file/voice/video
// mediaName: 素材名称
// fileData: 文件二进制数据
// 返回素材文件ID
func (o *Media) Upload(mediaType string, mediaName string, fileData []byte) (string, error) {
	// 获取accessToken
	accessToken, err := Tools.GetAccessToken(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
	if err != nil {
		return "", fmt.Errorf("获取access_token失败: %v", err)
	}

	// 解码AES密钥
	aesKey, err := Tools.DecodeAESKey(o.EncodedAesKey)
	if err != nil {
		return "", err
	}

	// 加密 encrypt 字段（type + name）
	encryptData := struct {
		Type string `json:"type"`
		Name string `json:"name"`
	}{
		Type: mediaType,
		Name: mediaName,
	}
	encryptJSON, err := json.Marshal(encryptData)
	if err != nil {
		return "", fmt.Errorf("序列化加密数据失败: %v", err)
	}
	encrypt, err := Tools.AesEncrypt(encryptJSON, aesKey, o.AppId)
	if err != nil {
		return "", fmt.Errorf("加密素材信息失败: %v", err)
	}

	// 加密文件数据
	fileEncrypt, err := Tools.AesEncrypt(fileData, aesKey, o.AppId)
	if err != nil {
		return "", fmt.Errorf("加密文件数据失败: %v", err)
	}

	// 构造multipart表单
	url := fmt.Sprintf("%s%s?accessToken=%s", o.Server, API_PATH_MEDIA_UPLOAD, accessToken)
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// 添加 buin 字段
	_ = writer.WriteField("buin", fmt.Sprintf("%d", o.Buin))
	// 添加 appId 字段
	_ = writer.WriteField("appId", o.AppId)
	// 添加 encrypt 字段
	_ = writer.WriteField("encrypt", encrypt)
	// 添加 file 字段
	part, err := writer.CreateFormFile("file", mediaName)
	if err != nil {
		return "", fmt.Errorf("创建表单文件字段失败: %v", err)
	}
	if _, err := part.Write([]byte(fileEncrypt)); err != nil {
		return "", fmt.Errorf("写入文件数据失败: %v", err)
	}
	writer.Close()

	// 发送请求
	GetGlobalRateLimiter().Wait()
	client := getHTTPClient()
	resp, err := client.Post(url, writer.FormDataContentType(), &buf)
	if err != nil {
		return "", fmt.Errorf("上传素材文件失败: %v", err)
	}
	defer func() {
		if resp != nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应body失败: %v", err)
	}

	var result model.UniApiResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析响应数据失败: %v", err)
	}
	if result.ErrCode != 0 {
		return "", &APIError{Op: "cgi/media/upload", Code: result.ErrCode, Msg: result.ErrMsg}
	}

	// 解密返回的密文
	if result.Encrypt != "" {
		decrypt, err := Tools.AesDecrypt(result.Encrypt, aesKey, o.AppId)
		if err != nil {
			return "", fmt.Errorf("解密返回数据失败: %v", err)
		}
		var uploadResult model.MediaUploadResult
		if err := json.Unmarshal(decrypt.Data, &uploadResult); err != nil {
			return "", fmt.Errorf("解析上传结果失败: %v", err)
		}
		return uploadResult.MediaId, nil
	}

	return "", fmt.Errorf("上传素材文件返回数据为空")
}

// Download 下载素材文件
// 返回解密后的文件二进制数据和文件信息
func (o *Media) Download(mediaId string) ([]byte, *model.MediaDownloadInfo, error) {
	// 获取accessToken
	accessToken, err := Tools.GetAccessToken(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
	if err != nil {
		return nil, nil, fmt.Errorf("获取access_token失败: %v", err)
	}

	// 解码AES密钥
	aesKey, err := Tools.DecodeAESKey(o.EncodedAesKey)
	if err != nil {
		return nil, nil, err
	}

	// 构造请求
	url := fmt.Sprintf("%s%s?accessToken=%s", o.Server, API_PATH_MEDIA_GET, accessToken)
	reqData := struct {
		MediaId string `json:"mediaId"`
	}{
		MediaId: mediaId,
	}
	reqJSON, err := json.Marshal(reqData)
	if err != nil {
		return nil, nil, fmt.Errorf("序列化请求数据失败: %v", err)
	}

	encrypt, err := Tools.AesEncrypt(reqJSON, aesKey, o.AppId)
	if err != nil {
		return nil, nil, fmt.Errorf("加密请求数据失败: %v", err)
	}

	reqBody := model.UniApiRequest{
		Buin:    o.Buin,
		AppId:   o.AppId,
		Encrypt: encrypt,
	}
	reqBodyJSON, err := json.Marshal(reqBody)
	if err != nil {
		return nil, nil, fmt.Errorf("序列化请求体失败: %v", err)
	}

	// 发送请求
	GetGlobalRateLimiter().Wait()
	client := getHTTPClient()
	resp, err := client.Post(url, "application/json", bytes.NewReader(reqBodyJSON))
	if err != nil {
		return nil, nil, fmt.Errorf("下载素材文件失败: %v", err)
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
			return nil, nil, &APIError{Op: "cgi/media/get", Code: apiResp.ErrCode, Msg: apiResp.ErrMsg}
		}
		return nil, nil, fmt.Errorf("下载素材文件失败: 响应格式异常")
	}

	// 读取加密的文件数据
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("读取响应body失败: %v", err)
	}

	// 从header获取encrypt并解密文件信息
	encryptHeader := resp.Header.Get("encrypt")
	var info model.MediaDownloadInfo
	if encryptHeader != "" {
		decrypt, err := Tools.AesDecrypt(encryptHeader, aesKey, o.AppId)
		if err == nil {
			_ = json.Unmarshal(decrypt.Data, &info)
		}
	}

	return body, &info, nil
}

// Search 查询素材文件信息
func (o *Media) Search(mediaId string) (*model.MediaSearchResult, error) {
	api := API_PATH_MEDIA_SEARCH
	data := struct {
		MediaId string `json:"mediaId"`
	}{
		MediaId: mediaId,
	}
	resp, err := Tools.ApiRequest(o.Server, o.Buin, o.AppId, o.EncodedAesKey, api, data)
	if err != nil {
		return nil, err
	}
	var result model.MediaSearchResult
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
