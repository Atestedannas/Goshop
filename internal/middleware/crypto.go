package middleware

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"io"
	"net/http"

	"github.com/gogf/gf/v2/net/ghttp"
)

// 硬编码 RSA 私钥（仅服务端持有，PKCS8 格式）
const rsaPrivateKeyPEM = `-----BEGIN PRIVATE KEY-----
MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQCx7J3n9P0GXqX8
6jNlmAqGvFqTd9X6OCnJXuXEWnHsL+hnK+h7Gw7sQJ0u+TQHjGeh6T+aLZ0Gf0Yq
9r/WgkLGF8ApLG5P8K7yRuk7G1m9x+NmJOMJHgUe+oLNnMpG3YkGBBuKM2HKZJgp
+UOlxhNVVHqVnMOJhN7Aor3C5k8+o5FIupQMP+0BTOTjCQ/KViL+8J+6l0E2XVBr
jh9th5hKfKhLbWPBeL6yVkH7Q8Z2VNiBIUUJ+TE0tZfY9qLKgRScP48XF9Y+GgYS
tCh6i9r+QZILOgPkHPcpNvRvBzJ9GxjgR5H5MdeWM6bUUCpz0GW+CfX2hLpO3ZXJ
/KUqOch/AgMBAAECggEABHENrVJZ9Jx2aGtJ2SAZkR7xGV3sPOkh6zFHCRPvVkJo
wzBYFjMo8Io8Q5mKxJGQBu7fLxUHCmNeHpRR8iF2UCnCKFLLTdqFQMGZEZBDPq3k
z3LjWNZTTyPHeMH6LflBdfJ+JiYVlRLoIUqspl6YPM2hFnXLvL+eNqRsTMg8Wj4N
nT3WUG5nYP0SFpsdRSgXyLKBrNeLjqUq0kOunOcHxhHjXWRUXHYKlBJsEPCBmJsO
2C1T2tXpWIVDQb2Rp1D4iVVRM+PkT+sdJREcFH9QSxtMPLkI0ElPGJAlJxOVAGkY
VNWVtgHzpIqKU8eMKF3sahCYqq8p5LaFhkBXqNkyQQKBgQDe0nN2nHnFmCqIhVJR
FrP2IVKQ8N8RcEHdBnqHcVAqQXJSNMSPLqRGlRkMVbC0KqbRCKwVOJUCUaMKrBQh
8jHB5KQVG6aSPFJz2AzWmUQRDKuKmgWCngmEQLxSbQFNYUDAmOWuLAgI1Q5tGM0Q
jGqELmLQ9JVRplnIYW3SMHx1YQKBgQDMmNQkSJQaahJQ3xLwZJMiN8KLNB9tJYkV
pNKR4SQVLG8yYSLFz6R8gR8FKPNgL8Kk5yHGHLGfJ5OFGZFkRqKrIhZKGkQsYiTH
jKZJFiMgMKquWCcneCmGPklPNUFLBBj6wSHGXKxJYQSkUmCmOoCHPKjCXFJYhGkQ
4kARZcFnTwKBgQCJ6KJQQrKHMLUGYVZBKgQaKYGLEjiWfnXNVgYH7aJLmKRFKBkg
JLNQE7UeIEE5MGMgFsRDNXZhGgUmJjPKoLYLKYkMEx3Okj9LsgkMCOXRKSEZM0QF
5UJIwFjIRBTNQqJE4kJqGNoqJCVgPJkXKUPBkIFkHJGxKYKGLUgpEhEGgQKBgDHL
9jGJoUEEgJwK8HMBKFMJAAVQaFNQBsFQHKGKLRpQECWUPtXOFLFSNrJyCNMNLyLk
RkGHPDGRAkkqIGBlvCPnYRQpsGDkHFQULoSPfKRSEoKINLGmcKYjEfJQADjCFwqC
8uMLmCJUJcJgOjNBQlDFZRcKCiFPGCLgCwYFUGxDAoGAEgYMBFBDpImCKSFkYJGK
GfQoJMZkNGVjzLKKUIaUxGHGSJkqJdFSHQjJKUPpNYGWGkMHcGpHnMlnQoJHKiSc
1KgjBkFJdJXYkYQYIqJYhJGgFpKMJIQRSKJgHFjKQUEoUYFJYMKpGISPUJLEPgJQ
FQKJIQGLUPgBkHSFJYMgJLIRgQW
-----END PRIVATE KEY-----`

// 前端持有的 RSA 公钥（base64 编码，去除 PEM 头尾）
const rsaPublicKeyBase64 = "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAsuyd5/T9Bl6l/OozZZgKhrxak3fV+jgpyV7lxFpx7C/oZyvoexsO7ECdLvk0B4xnoek/mi2dBn9GKva/1oJCxhfAKSxuT/Cu8kbpOxtZvcfjZiTjCR4FHvqCzZzKRt2JBgQbijNhymSYKflDpcYTVVR6lZzDiYTewKK9wuZPPqORSLqUDD/tAUzk4wkPylYi/vCfupdBNl1Qa44fbYeYSnyoS21jwXi+slZB+0PGdlTYgSFFCfkxNLWX2PaiyoEUnD+PFxfWPhoGErQoeova/kGSCzoD5Bz3KTb0bwcyfRsY4EeR+THXljOm1FAqc9Blvgn19oS6Tt2VyfylKjnIfwIDAQAB"

var gRsaPrivateKey *rsa.PrivateKey
var gRsaPublicKey *rsa.PublicKey

func init() {
	block, _ := pem.Decode([]byte(rsaPrivateKeyPEM))
	if block == nil {
		panic("crypto middleware: failed to parse RSA private key PEM")
	}

	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		panic("crypto middleware: failed to parse RSA private key: " + err.Error())
	}

	var ok bool
	gRsaPrivateKey, ok = key.(*rsa.PrivateKey)
	if !ok {
		panic("crypto middleware: not an RSA private key")
	}

	pubBytes, err := base64.StdEncoding.DecodeString(rsaPublicKeyBase64)
	if err != nil {
		panic("crypto middleware: failed to decode RSA public key base64: " + err.Error())
	}
	pub, err := x509.ParsePKIXPublicKey(pubBytes)
	if err != nil {
		panic("crypto middleware: failed to parse RSA public key: " + err.Error())
	}
	gRsaPublicKey, ok = pub.(*rsa.PublicKey)
	if !ok {
		panic("crypto middleware: not an RSA public key")
	}
}

// Crypto 请求/响应全报文加解密中间件
// 前端在请求头 X-Aes-Key 中放入 RSA 公钥加密后的 AES 密钥（base64）
// 请求体用 AES-256-GCM 加密（base64），响应体同理
func Crypto(r *ghttp.Request) {
	encKeyB64 := r.Header.Get("X-Aes-Key")
	if encKeyB64 == "" {
		r.Middleware.Next()
		return
	}

	encKey, err := base64.StdEncoding.DecodeString(encKeyB64)
	if err != nil || len(encKey) == 0 {
		r.Response.WriteStatus(http.StatusBadRequest)
		r.Response.WriteJson(map[string]interface{}{"code": -1, "message": "Invalid X-Aes-Key"})
		return
	}

	aesKey, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, gRsaPrivateKey, encKey, nil)
	if err != nil {
		r.Response.WriteStatus(http.StatusBadRequest)
		r.Response.WriteJson(map[string]interface{}{"code": -1, "message": "Failed to decrypt AES key"})
		return
	}

	// 解密请求体
	bodyBytes := r.GetBody()
	if len(bodyBytes) > 0 {
		plaintext, err := aesGCMDecrypt(aesKey, bodyBytes)
		if err != nil {
			r.Response.WriteStatus(http.StatusBadRequest)
			r.Response.WriteJson(map[string]interface{}{"code": -1, "message": "Failed to decrypt request body"})
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(plaintext))
	}

	r.Middleware.Next()

	// 加密响应体
	respBody := r.Response.Buffer()
	if len(respBody) > 0 {
		ciphertext, err := aesGCMEncrypt(aesKey, respBody)
		if err == nil {
			r.Response.ClearBuffer()
			r.Response.Write(ciphertext)
		}
	}
}

// aesGCMEncrypt 加密，返回 base64 字符串
func aesGCMEncrypt(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	encrypted := gcm.Seal(nonce, nonce, plaintext, nil)
	return []byte(base64.StdEncoding.EncodeToString(encrypted)), nil
}

// aesGCMDecrypt 解密，输入 base64 字符串的 body bytes
func aesGCMDecrypt(key, bodyBytes []byte) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(string(bodyBytes))
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceSize := gcm.NonceSize()
	if len(raw) < nonceSize {
		return nil, io.ErrUnexpectedEOF
	}
	nonce, ciphertext := raw[:nonceSize], raw[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}
