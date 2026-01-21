package youdu

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

const API_PATH_USER_SET_AUTH = "/cgi/user/setauth"

// SetAuthRequest 设置认证信息请求
type SetAuthRequest struct {
	UserId   string `json:"userId"`
	AuthType int    `json:"authType"` // 0本地认证，2第三方认证
	Passwd   string `json:"passwd"`   // 原始密码md5加密后转32进制的小写字符串
}

// SetAuth 设置用户认证信息
func (o *ThirdAuth) SetAuth(userId string, authType int, password string) error {
	api := API_PATH_USER_SET_AUTH

	// 检查用户Id是否为空
	if userId == "" {
		return fmt.Errorf("用户ID不能为空")
	}

	// 对密码进行MD5加密并转换为32位小写字符串
	hasher := md5.New()
	hasher.Write([]byte(password))
	passwd := hex.EncodeToString(hasher.Sum(nil))

	data := SetAuthRequest{
		UserId:   userId,
		AuthType: authType,
		Passwd:   passwd,
	}

	GetGlobalRateLimiter().Wait()
	_, err := Tools.ApiRequest(o.Server, o.Buin, o.AppId, o.EncodedAesKey, api, data)
	return err
}

// 第三方认证数据结构体
/*
{
    "fromUser": "fakeacc",
    "createTime": 1348831860,
    "packageId":  1234567890,
    "msgType": "auth",
    "passwd": ${passwd}
}
*/
type tThirdAuthData struct {
	FromUser   string `json:"fromUser"`
	CreateTime int64  `json:"createTime"`
	PackageId  string `json:"packageId"`
	MsgType    string `json:"msgType"`
	Password   string `json:"passwd"`
}

func (o *ThirdAuth) DecodeAuthData(encrypt string) (tThirdAuthData, error) {
	raw, err := Tools.AesDecryptByBase64Key(encrypt, o.EncodedAesKey, o.AppId)
	if err != nil {
		return tThirdAuthData{}, err
	}
	var data tThirdAuthData
	err = json.Unmarshal(raw.Data, &data)
	if err != nil {
		return tThirdAuthData{}, err
	}
	return data, nil
}
