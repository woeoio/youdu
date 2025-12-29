package youdu

import "encoding/json"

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
