package youdu

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"sort"
	"strings"
	"testing"
)

func TestAesEncryptDecryptRoundTrip(t *testing.T) {
	keys := [][]byte{
		[]byte("1234567890abcdef"),                // 16 bytes
		[]byte("1234567890abcdef12345678"),        // 24 bytes
		[]byte("1234567890abcdef1234567890abcdef"), // 32 bytes
	}
	for _, key := range keys {
		enc, err := Tools.AesEncrypt([]byte("hello 有度"), key, "app1")
		if err != nil {
			t.Fatalf("encrypt with key len %d: %v", len(key), err)
		}
		raw, err := Tools.AesDecrypt(enc, key, "app1")
		if err != nil {
			t.Fatalf("decrypt with key len %d: %v", len(key), err)
		}
		if string(raw.Data) != "hello 有度" || raw.AppId != "app1" {
			t.Fatalf("unexpected decrypt result: %q %q", raw.Data, raw.AppId)
		}
	}
}

// referenceEncrypt 用官方 Java SDK 的方式（IV = key[:16]）独立实现加密，验证与 SDK 互通。
func referenceEncrypt(t *testing.T, key, msg []byte, appID string) string {
	t.Helper()
	buf := bytes.NewBuffer(nil)
	buf.Write(bytes.Repeat([]byte("R"), 16))
	var lb [4]byte
	binary.BigEndian.PutUint32(lb[:], uint32(len(msg)))
	buf.Write(lb[:])
	buf.Write(msg)
	buf.WriteString(appID)
	padded := aesPadding(append([]byte(nil), buf.Bytes()...))
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, key[:16]).CryptBlocks(out, padded)
	return base64.StdEncoding.EncodeToString(out)
}

func TestAesDecryptInteropWithSpec(t *testing.T) {
	key := []byte("1234567890abcdef1234567890abcdef")
	msg := []byte(`{"toUser":"u1","msgType":"text","content":"hi"}`)
	enc := referenceEncrypt(t, key, msg, "app-xyz")
	raw, err := Tools.AesDecrypt(enc, key, "app-xyz")
	if err != nil {
		t.Fatalf("decrypt spec ciphertext: %v", err)
	}
	if string(raw.Data) != string(msg) {
		t.Fatalf("got %q want %q", raw.Data, msg)
	}
	// 错误的 appId 应被拒绝
	if _, err := Tools.AesDecrypt(enc, key, "other"); err == nil {
		t.Fatal("expected appId mismatch error")
	}
}

func TestAesDecryptCorruptedDataNoPanic(t *testing.T) {
	key := []byte("1234567890abcdef")
	bad := []byte("this is not a valid base64 ciphertext")
	if _, err := Tools.AesDecrypt(base64.StdEncoding.EncodeToString(bad), key, "app1"); err == nil {
		t.Fatal("expected error for corrupted ciphertext")
	}
	// 构造 msgLen 巨大的协议明文，校验不再越界 panic
	plain := make([]byte, 20)
	copy(plain[:16], bytes.Repeat([]byte{1}, 16))
	binary.BigEndian.PutUint32(plain[16:20], 0x7fffffff)
	padded := aesPadding(append(plain, []byte("app1")...))
	block, _ := aes.NewCipher(key)
	out := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, key[:16]).CryptBlocks(out, padded)
	if _, err := Tools.AesDecrypt(base64.StdEncoding.EncodeToString(out), key, "app1"); err == nil {
		t.Fatal("expected length validation error")
	}
	// 短数据
	if _, err := Tools.AesDecrypt(base64.StdEncoding.EncodeToString([]byte("short")), key, "app1"); err == nil {
		t.Fatal("expected error for non-block-aligned ciphertext")
	}
}

func TestDecryptBinary(t *testing.T) {
	key := []byte("1234567890123456")
	msg := []byte{0x89, 0x50, 0x4e, 0x47, 0x00, 0x01, 0x02} // 模拟二进制文件内容
	enc, err := EncryptBinary(msg, key, "app1")
	if err != nil {
		t.Fatalf("EncryptBinary: %v", err)
	}
	got, err := DecryptBinary(enc, key, "app1")
	if err != nil {
		t.Fatalf("DecryptBinary: %v", err)
	}
	if !bytes.Equal(got, msg) {
		t.Fatalf("got %v want %v", got, msg)
	}
	// 兼容 Base64 文本形态
	got2, err := DecryptBinary([]byte(base64.StdEncoding.EncodeToString(enc)), key, "app1")
	if err != nil || !bytes.Equal(got2, msg) {
		t.Fatalf("DecryptBinary base64 compat: %v %v", got2, err)
	}
	// 错误数据返回错误
	if _, err := DecryptBinary([]byte("not encrypted"), key, "app1"); err == nil {
		t.Fatal("expected error")
	}
}

func TestGenerateAndVerifySignature(t *testing.T) {
	token, ts, nonce, encrypt := "tok", "1700000000", "abc", "ENC"
	params := []string{token, ts, nonce, encrypt}
	sort.Strings(params)
	h := sha1.Sum([]byte(strings.Join(params, "")))
	want := hex.EncodeToString(h[:])

	if got := Tools.GenerateSignature(token, ts, nonce, encrypt); got != want {
		t.Fatalf("signature mismatch: %s != %s", got, want)
	}
	if !Tools.VerifySignature(token, ts, nonce, encrypt, want) {
		t.Fatal("VerifySignature should accept valid signature")
	}
	if !VerifySignature(token, ts, nonce, encrypt, strings.ToUpper(want)) {
		t.Fatal("VerifySignature should accept uppercase hex")
	}
	if Tools.VerifySignature(token, ts, nonce, encrypt, "deadbeef") {
		t.Fatal("VerifySignature should reject invalid signature")
	}
	if Tools.VerifySignature("", ts, nonce, encrypt, want) {
		t.Fatal("VerifySignature should reject empty token")
	}
}
