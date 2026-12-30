package youdu

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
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
	c := o.client()
	fileEncrypt, err := c.encryptString(fileData)
	if err != nil {
		return fmt.Errorf("加密头像数据失败: %w", err)
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", "avatar")
	if err != nil {
		return fmt.Errorf("创建表单文件字段失败: %w", err)
	}
	if _, err := part.Write([]byte(fileEncrypt)); err != nil {
		return fmt.Errorf("写入文件数据失败: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("关闭表单失败: %w", err)
	}

	apiPath := fmt.Sprintf("%s?userId=%s", API_PATH_AVATAR_SET, url.QueryEscape(userId))
	res, err := c.send(o.context(), http.MethodPost, apiPath, buf.Bytes(), writer.FormDataContentType())
	if err != nil {
		return err
	}
	_, err = c.decodeAPIResult(res, "cgi/avatar/set")
	return err
}

// Get 获取用户头像
// userId: 用户ID
// size: 头像大小，0-大头像，1-小头像
// 默认返回解密后的头像图片二进制数据（Config.RawBinary=true 时返回原始密文）
func (o *Avatar) Get(userId string, size int) ([]byte, error) {
	if userId == "" {
		return nil, fmt.Errorf("用户ID不能为空")
	}
	c := o.client()
	apiPath := fmt.Sprintf("%s?userId=%s&size=%d", API_PATH_AVATAR_GET, url.QueryEscape(userId), size)
	res, err := c.send(o.context(), http.MethodGet, apiPath, nil, "")
	if err != nil {
		return nil, err
	}
	return c.decodeBinaryResponse(res, "cgi/avatar/get")
}
