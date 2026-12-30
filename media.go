package youdu

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"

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
	if mediaType == "" {
		return "", fmt.Errorf("mediaType不能为空")
	}
	if mediaName == "" {
		return "", fmt.Errorf("mediaName不能为空")
	}
	c := o.client()

	encryptData := struct {
		Type string `json:"type"`
		Name string `json:"name"`
	}{Type: mediaType, Name: mediaName}
	encryptJSON, err := json.Marshal(encryptData)
	if err != nil {
		return "", fmt.Errorf("序列化加密数据失败: %w", err)
	}
	encrypt, err := c.encryptString(encryptJSON)
	if err != nil {
		return "", fmt.Errorf("加密素材信息失败: %w", err)
	}
	fileEncrypt, err := c.encryptString(fileData)
	if err != nil {
		return "", fmt.Errorf("加密文件数据失败: %w", err)
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	_ = writer.WriteField("buin", fmt.Sprintf("%d", c.cfg.Buin))
	_ = writer.WriteField("appId", c.cfg.AppId)
	_ = writer.WriteField("encrypt", encrypt)
	part, err := writer.CreateFormFile("file", mediaName)
	if err != nil {
		return "", fmt.Errorf("创建表单文件字段失败: %w", err)
	}
	if _, err := part.Write([]byte(fileEncrypt)); err != nil {
		return "", fmt.Errorf("写入文件数据失败: %w", err)
	}
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("关闭表单失败: %w", err)
	}

	res, err := c.send(o.context(), http.MethodPost, API_PATH_MEDIA_UPLOAD, buf.Bytes(), writer.FormDataContentType())
	if err != nil {
		return "", err
	}
	data, err := c.decodeAPIResult(res, "cgi/media/upload")
	if err != nil {
		return "", err
	}
	if len(data) == 0 {
		return "", fmt.Errorf("上传素材文件返回数据为空")
	}
	var uploadResult model.MediaUploadResult
	if err := json.Unmarshal(data, &uploadResult); err != nil {
		return "", fmt.Errorf("解析上传结果失败: %w", err)
	}
	return uploadResult.MediaId, nil
}

// Download 下载素材文件
// 默认返回解密后的文件二进制数据（Config.RawBinary=true 时返回原始密文）和文件信息
func (o *Media) Download(mediaId string) ([]byte, *model.MediaDownloadInfo, error) {
	if mediaId == "" {
		return nil, nil, fmt.Errorf("mediaId不能为空")
	}
	c := o.client()
	reqBody, err := c.standardBody(struct {
		MediaId string `json:"mediaId"`
	}{MediaId: mediaId})
	if err != nil {
		return nil, nil, err
	}
	res, err := c.send(o.context(), http.MethodPost, API_PATH_MEDIA_GET, reqBody, "application/json")
	if err != nil {
		return nil, nil, err
	}
	raw, err := c.decodeBinaryResponse(res, "cgi/media/get")
	if err != nil {
		return nil, nil, err
	}

	info := &model.MediaDownloadInfo{}
	if encryptHeader := res.Header.Get("encrypt"); encryptHeader != "" {
		data, derr := c.decryptString(encryptHeader)
		if derr != nil {
			return nil, nil, fmt.Errorf("解密素材信息响应头失败: %w", derr)
		}
		if uerr := json.Unmarshal(data, info); uerr != nil {
			return nil, nil, fmt.Errorf("解析素材信息失败: %w", uerr)
		}
	}
	return raw, info, nil
}

// Search 查询素材文件信息
func (o *Media) Search(mediaId string) (*model.MediaSearchResult, error) {
	if mediaId == "" {
		return nil, fmt.Errorf("mediaId不能为空")
	}
	data := struct {
		MediaId string `json:"mediaId"`
	}{MediaId: mediaId}
	resp, err := o.client().apiCall(o.context(), API_PATH_MEDIA_SEARCH, data)
	if err != nil {
		return nil, err
	}
	var result model.MediaSearchResult
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
