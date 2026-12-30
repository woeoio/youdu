package youdu

import (
	"fmt"
	"net/http"
)

const API_PATH_MSG_DOWNLOAD_ZIP string = "/cgi/session/msg/download.zip"

// DownloadZip 下载会话消息转出的zip压缩包
// fileId: 压缩包ID（从自定义菜单跳转URL的file_id参数获取）
// 默认返回解密后的 zip 二进制数据（Config.RawBinary=true 时返回原始密文）
func (o *MsgExport) DownloadZip(fileId string) ([]byte, error) {
	if fileId == "" {
		return nil, fmt.Errorf("fileId不能为空")
	}
	c := o.client()
	reqBody, err := c.standardBody(struct {
		FileId string `json:"file_id"`
	}{FileId: fileId})
	if err != nil {
		return nil, err
	}
	res, err := c.send(o.context(), http.MethodPost, API_PATH_MSG_DOWNLOAD_ZIP, reqBody, "application/json")
	if err != nil {
		return nil, err
	}
	return c.decodeBinaryResponse(res, "cgi/session/msg/download.zip")
}
