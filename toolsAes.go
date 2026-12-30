package youdu

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

const (
	// PADDING 有度协议使用的 PKCS#7 填充块大小（32 字节）
	PADDING = 32
	// rawMsgHeaderSize 协议明文头部：16 字节随机串 + 4 字节长度
	rawMsgHeaderSize = 20
)

// DecryptedMessage 解密后的协议消息（Data 为业务明文，AppId 为校验通过的应用 ID）
type DecryptedMessage struct {
	Data   []byte
	Length int32
	AppId  string
}

// rawMsg 兼容旧代码的内部别名
type rawMsg = DecryptedMessage

func aesPadding(in []byte) []byte {
	padding := PADDING - (len(in) % PADDING)
	if padding == 0 {
		padding = PADDING
	}
	for i := 0; i < padding; i++ {
		in = append(in, byte(padding))
	}
	return in
}

func aesUnpadding(in []byte) []byte {
	if len(in) == 0 {
		return nil
	}
	padding := in[len(in)-1]
	if padding == 0 || int(padding) > len(in) || padding > PADDING {
		return nil
	}
	for i := len(in) - 1; i > len(in)-int(padding)-1; i-- {
		if in[i] != padding {
			return nil
		}
	}
	return in[:len(in)-int(padding)]
}

// AesEncrypt 加密数据并返回 Base64 密文。
// 明文结构：random(16B) + msgLen(4B, big-endian) + msg + appId；AES-CBC/PKCS7(32)，IV = key[:16]。
func (o *tools) AesEncrypt(text []byte, key []byte, appId string) (string, error) {
	if len(key) == 0 {
		return "", errors.New("AES 密钥为空")
	}
	all := make([]byte, 0, 16+4+len(text)+len(appId)+PADDING)
	randBs := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, randBs); err != nil {
		return "", fmt.Errorf("生成随机填充失败: %w", err)
	}
	lenBs := make([]byte, 4)
	binary.BigEndian.PutUint32(lenBs, uint32(len(text)))

	all = append(all, randBs...)        // 16 rand bytes
	all = append(all, lenBs...)         // 4 length bytes
	all = append(all, text...)          // msg content
	all = append(all, []byte(appId)...) // appId content

	enBs, err := aesEncrypt(all, key)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(enBs), nil
}

// EncryptBinary 加密为原始二进制密文（用于二进制下载/测试），不经过 Base64。
func EncryptBinary(text []byte, key []byte, appId string) ([]byte, error) {
	if len(key) == 0 {
		return nil, errors.New("AES 密钥为空")
	}
	randBs := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, randBs); err != nil {
		return nil, fmt.Errorf("生成随机填充失败: %w", err)
	}
	lenBs := make([]byte, 4)
	binary.BigEndian.PutUint32(lenBs, uint32(len(text)))

	all := make([]byte, 0, 16+4+len(text)+len(appId)+PADDING)
	all = append(all, randBs...)
	all = append(all, lenBs...)
	all = append(all, text...)
	all = append(all, []byte(appId)...)
	return aesEncrypt(all, key)
}

// DecryptBinary 解密原始二进制密文（media/get、avatar/get、download.zip 的 body）。
// 同时兼容二进制密文与 Base64 文本形态的密文（先尝试二进制，失败再尝试 Base64）。
func DecryptBinary(cipherData []byte, key []byte, appId string) ([]byte, error) {
	if len(cipherData) == 0 {
		return nil, errors.New("密文为空")
	}
	raw, err := aesDecrypt(cipherData, key)
	if err == nil {
		if m, e := parseRawMsg(raw, appId); e == nil {
			return m.Data, nil
		}
	}
	// 兼容 Base64 形态
	if text, decErr := base64.StdEncoding.DecodeString(strings.TrimSpace(string(cipherData))); decErr == nil && len(text) > 0 {
		if raw2, e := aesDecrypt(text, key); e == nil {
			if m, e2 := parseRawMsg(raw2, appId); e2 == nil {
				return m.Data, nil
			}
		}
	}
	if err != nil {
		return nil, fmt.Errorf("解密二进制密文失败: %w", err)
	}
	return nil, errors.New("解密二进制密文失败: 内容校验未通过")
}

// aesEncrypt AES-CBC 加密，IV 固定取密钥前 16 字节（与官方 Java SDK 一致）。
func aesEncrypt(data []byte, key []byte) ([]byte, error) {
	if len(key) < aes.BlockSize {
		return nil, fmt.Errorf("AES 密钥长度不足（%d 字节）", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	data = aesPadding(data)
	blockMode := cipher.NewCBCEncrypter(block, key[:aes.BlockSize])
	enBs := make([]byte, len(data))
	blockMode.CryptBlocks(enBs, data)
	return enBs, nil
}

// aesDecrypt AES-CBC 解密，IV 固定取密钥前 16 字节。
func aesDecrypt(data []byte, key []byte) ([]byte, error) {
	if len(key) < aes.BlockSize {
		return nil, fmt.Errorf("AES 密钥长度不足（%d 字节）", len(key))
	}
	if len(data) == 0 || len(data)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("密文长度 %d 不是 AES 块大小的整数倍", len(data))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	rawData := make([]byte, len(data))
	blockMode := cipher.NewCBCDecrypter(block, key[:aes.BlockSize])
	blockMode.CryptBlocks(rawData, data)
	rawData = aesUnpadding(rawData)
	if rawData == nil {
		return nil, errors.New("unpadding failed")
	}
	return rawData, nil
}

// parseRawMsg 校验并解析协议明文（random16 + len4 + msg + appId）。
func parseRawMsg(rawData []byte, appId string) (*DecryptedMessage, error) {
	if len(rawData) < rawMsgHeaderSize {
		return nil, errors.New("error content length")
	}
	msgLen := uint64(binary.BigEndian.Uint32(rawData[16:20]))
	if msgLen > uint64(len(rawData)-rawMsgHeaderSize) {
		return nil, fmt.Errorf("error content length: msgLen=%d 超出密文长度", msgLen)
	}
	body := rawData[rawMsgHeaderSize : rawMsgHeaderSize+int(msgLen)]
	gotAppId := string(rawData[rawMsgHeaderSize+int(msgLen):])
	if gotAppId != appId {
		return nil, errors.New("appId not match")
	}
	return &DecryptedMessage{
		Data:   body,
		Length: int32(msgLen),
		AppId:  gotAppId,
	}, nil
}

// AesDecryptByBase64Key 使用 Base64 编码的 AES 密钥解密。
func (o *tools) AesDecryptByBase64Key(encText string, key string, appId string) (*DecryptedMessage, error) {
	aesKey, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return nil, fmt.Errorf("AESKey解码失败: %w", err)
	}
	return o.AesDecrypt(encText, aesKey, appId)
}

// AesDecrypt 解密 Base64 密文。
func (o *tools) AesDecrypt(encText string, key []byte, appId string) (*DecryptedMessage, error) {
	cipherData, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encText))
	if err != nil {
		return nil, fmt.Errorf("密文 Base64 解码失败: %w", err)
	}
	rawData, err := aesDecrypt(cipherData, key)
	if err != nil {
		return nil, err
	}
	return parseRawMsg(rawData, appId)
}

// DecryptBinary 解密原始二进制密文（等价于包级函数 DecryptBinary）。
func (o *tools) DecryptBinary(cipherData []byte, key []byte, appId string) ([]byte, error) {
	return DecryptBinary(cipherData, key, appId)
}

// GenerateSignature 生成回调消息签名：sha1(sort(token, timestamp, nonce, msgEncrypt) 拼接)。
func (o *tools) GenerateSignature(token, timestamp, nonce, msgEncrypt string) string {
	params := []string{token, timestamp, nonce, msgEncrypt}
	sort.Strings(params)
	h := sha1.New()
	h.Write([]byte(strings.Join(params, "")))
	return hex.EncodeToString(h.Sum(nil))
}

// VerifySignature 校验回调签名，使用常数时间比较，避免时序侧信道。
func (o *tools) VerifySignature(token, timestamp, nonce, msgEncrypt, signature string) bool {
	if token == "" || signature == "" {
		return false
	}
	expected := o.GenerateSignature(token, timestamp, nonce, msgEncrypt)
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(expected)), []byte(strings.ToLower(signature))) == 1
}

// VerifySignature 包级签名校验（等价于 Tools.VerifySignature）。
func VerifySignature(token, timestamp, nonce, msgEncrypt, signature string) bool {
	return Tools.VerifySignature(token, timestamp, nonce, msgEncrypt, signature)
}

// DecodeAESKey 将 Base64 编码的 AESKey 解码为原始字节。
func (o *tools) DecodeAESKey(encodedAESKey string) ([]byte, error) {
	aesKey, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encodedAESKey))
	if err != nil {
		return nil, fmt.Errorf("AESKey解码失败: %w", err)
	}
	return aesKey, nil
}
