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
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"goshop/utility/response"
)

// RSA 密钥从文件加载，不再硬编码在源码里（私钥绝不入库）。
// 路径相对 manifest/config 配置目录，GoFrame 会自动定位。
const (
	rsaPrivateKeyFile = "keys/rsa_private.pem" // PKCS8 PEM，仅服务端持有
	rsaPublicKeyFile  = "keys/rsa_public.der"  // PKIX DER，可分发给前端
)

var gRsaPrivateKey *rsa.PrivateKey
var gRsaPublicKey *rsa.PublicKey

// init 只加载密钥，不再因密钥问题直接 panic 拖垮整个服务。
// 真正的"是否必须启用加密"由 Crypto() 中的 crypto.enabled 开关决定：
//   - enabled=false：即使密钥加载失败也照常明文启动
//   - enabled=true ：Crypto() 里检查到密钥缺失会明确拒绝请求
func init() {
	if err := loadRSAKeys(); err != nil {
		fmt.Printf("[crypto] 警告：RSA 密钥加载失败（crypto.enabled=false 时可忽略）：%v\n", err)
	}
}

func loadRSAKeys() error {
	// g.Cfg() 的目录由 GoFrame 管理，这里用 gfile 从配置目录读取，
	// 兼容"源码目录直跑"和"编译后二进制 + manifest 同级部署"两种场景。
	pemBytes, err := readConfigFile(rsaPrivateKeyFile)
	if err != nil {
		return fmt.Errorf("读取私钥失败: %w", err)
	}
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return fmt.Errorf("私钥 PEM 格式无效")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return fmt.Errorf("解析 PKCS8 私钥失败: %w", err)
	}
	priv, ok := key.(*rsa.PrivateKey)
	if !ok {
		return fmt.Errorf("私钥不是 RSA 类型")
	}

	pubBytes, err := readConfigFile(rsaPublicKeyFile)
	if err != nil {
		return fmt.Errorf("读取公钥失败: %w", err)
	}
	pub, err := x509.ParsePKIXPublicKey(pubBytes)
	if err != nil {
		return fmt.Errorf("解析 PKIX 公钥失败: %w", err)
	}
	pubKey, ok := pub.(*rsa.PublicKey)
	if !ok {
		return fmt.Errorf("公钥不是 RSA 类型")
	}

	// 校验公私钥是否配对，防止放错文件导致全站加解密失败
	if priv.PublicKey.N.Cmp(pubKey.N) != 0 || priv.PublicKey.E != pubKey.E {
		return fmt.Errorf("RSA 公私钥不匹配，请检查密钥文件")
	}

	gRsaPrivateKey, gRsaPublicKey = priv, pubKey
	return nil
}

// readConfigFile 读取密钥文件。init() 阶段 g.Cfg() 尚未初始化，
// 因此从当前目录逐级向上查找 manifest/config/<relative>，
// 兼容"源码直跑""go test 在子包运行""二进制在 bin/ 下运行"三种场景。
func readConfigFile(relative string) ([]byte, error) {
	// 环境变量可指定密钥文件路径（K8s Secret 挂载、Vault Agent 落盘场景）。
	// 这是大厂常见做法：密钥内容由外部注入，应用只拿到一个路径。
	if envKey := os.Getenv("GOSHOP_RSA_KEY_DIR"); envKey != "" {
		if data, e := os.ReadFile(envKey + "/" + filepath.Base(relative)); e == nil {
			return data, nil
		}
	}

	dir, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	var lastErr error
	for i := 0; i < 6; i++ { // 最多向上 6 级，防止无限循环
		// 优先 manifest/config/<relative>，其次当前目录下直接放密钥
		for _, p := range []string{dir + "/manifest/config/" + relative, dir + "/" + relative} {
			if data, e := os.ReadFile(p); e == nil {
				return data, nil
			} else {
				lastErr = e
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return nil, fmt.Errorf("未找到密钥文件 %s（已从当前目录向上查找 6 级）: %w", relative, lastErr)
}

// Crypto 请求/响应全报文加解密中间件
// 配置文件中 crypto.enabled 控制是否启用：false 时所有请求明文透传
// 启用时前端在请求头 X-Aes-Key 中放入 RSA 公钥加密后的 AES 密钥（base64）
// 请求体用 AES-256-GCM 加密（base64），响应体同理
func Crypto(r *ghttp.Request) {
	// 配置关闭时直接透传。
	// 配置缺失时默认按 false 处理（明文透传），但打警告日志提示补全配置，
	// 避免单个配置项遗漏导致整个服务启动即 panic。
	v := g.Cfg().MustGet(r.Context(), "crypto.enabled")
	if v.IsNil() {
		g.Log().Warning(r.Context(), "crypto.enabled 未配置，默认按 false（明文透传）处理，请检查 config.yaml")
		r.Middleware.Next()
		return
	}
	if !v.Bool() {
		g.Log().Error(r.Context(), "crypto.enabled=false, requests are PLAINTEXT!")
		r.Middleware.Next()
		return
	}

	// 启用加密但密钥未就绪时，明确拒绝而不是 nil 指针 panic
	if gRsaPrivateKey == nil || gRsaPublicKey == nil {
		response.Abort(r, http.StatusInternalServerError, -1, "服务端加密密钥未正确加载")
		return
	}

	encKeyB64 := r.Header.Get("X-Aes-Key")
	//强制要求该头
	if encKeyB64 == "" {
		response.Abort(r, http.StatusBadRequest, -1, "Missing X-Aes-Key header")
		return
	}

	encKey, err := base64.StdEncoding.DecodeString(encKeyB64)
	if err != nil || len(encKey) == 0 {
		response.Abort(r, http.StatusBadRequest, -1, "Invalid X-Aes-Key")
		return
	}

	aesKey, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, gRsaPrivateKey, encKey, nil)
	if err != nil {
		response.Abort(r, http.StatusBadRequest, -1, "Failed to decrypt AES key")
		return
	}

	// 解密请求体
	bodyBytes := r.GetBody()
	if len(bodyBytes) > 0 {
		plaintext, err := aesGCMDecrypt(aesKey, bodyBytes)
		if err != nil {
			response.Abort(r, http.StatusBadRequest, -1, "Failed to decrypt request body")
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
