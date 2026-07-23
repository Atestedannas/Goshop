package helper

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"

	"github.com/gogf/gf/v2/frame/g"
)

// BaseURL 测试服务器地址
var BaseURL = "http://localhost:8000"

// ApiResponse GoFrame 统一响应格式
type ApiResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// TestClient 封装 HTTP 客户端，自动管理 Token 和 JSON 请求
type TestClient struct {
	BaseURL string
	Token   string
	client  *http.Client
}

// NewClient 创建测试客户端
func NewClient() *TestClient {
	return &TestClient{
		BaseURL: BaseURL,
		client:  &http.Client{},
	}
}

// SetToken 手动设置 Token
func (c *TestClient) SetToken(token string) {
	c.Token = token
}

// ClearToken 清除 Token
func (c *TestClient) ClearToken() {
	c.Token = ""
}

// Login 用账号密码登录，自动保存 Token
func (c *TestClient) Login(account, password string) (*ApiResponse, error) {
	var ar ApiResponse
	if err := c.PostJSON("/api/user/login", g.Map{
		"account":  account,
		"password": password,
	}, &ar); err != nil {
		return nil, fmt.Errorf("登录请求失败: %w", err)
	}
	if ar.Code != 0 {
		return &ar, nil
	}
	// 从 Data 中提取 Token 并自动保存
	var data struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(ar.Data, &data); err == nil && data.Token != "" {
		c.SetToken(data.Token)
	}
	return &ar, nil
}

// Register 注册新用户
func (c *TestClient) Register(account, password, nickname string) (*ApiResponse, error) {
	var ar ApiResponse
	err := c.PostJSON("/api/user/register", g.Map{
		"account":  account,
		"password": password,
		"nickname": nickname,
	}, &ar)
	return &ar, err
}

// GetInfo 获取当前用户信息
func (c *TestClient) GetInfo() (*ApiResponse, error) {
	var ar ApiResponse
	err := c.GetJSON("/api/user/info", &ar)
	return &ar, err
}

// PostJSON 发送 POST JSON 请求，将响应 JSON 解码到 result
func (c *TestClient) PostJSON(url string, body, result interface{}) error {
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("序列化请求体失败: %w", err)
	}
	req, err := http.NewRequestWithContext(context.Background(), "POST", c.BaseURL+url, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("请求 %s 失败: %w", url, err)
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(result)
}

// GetJSON 发送 GET 请求，将响应 JSON 解码到 result
func (c *TestClient) GetJSON(url string, result interface{}) error {
	req, err := http.NewRequestWithContext(context.Background(), "GET", c.BaseURL+url, nil)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("请求 %s 失败: %w", url, err)
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(result)
}

// RawGet 返回原始 *http.Response 和响应体字节（用于检查 StatusCode）
func (c *TestClient) RawGet(url string) (*http.Response, []byte, error) {
	req, err := http.NewRequestWithContext(context.Background(), "GET", c.BaseURL+url, nil)
	if err != nil {
		return nil, nil, err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, body, err
}

// RawPost 返回原始 *http.Response 和响应体字节（用于检查 StatusCode）
func (c *TestClient) RawPost(url string, body interface{}) (*http.Response, []byte, error) {
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, nil, err
	}
	req, err := http.NewRequestWithContext(context.Background(), "POST", c.BaseURL+url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	bodyResp, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, bodyResp, err
}

// AssertCode 断言响应 Code
func AssertCode(ar *ApiResponse, wantCode int) error {
	if ar.Code != wantCode {
		return fmt.Errorf("期望 code=%d, 实际 code=%d, message=%s", wantCode, ar.Code, ar.Message)
	}
	return nil
}

// AssertOK 断言响应成功 (code=0)
func AssertOK(ar *ApiResponse) error {
	return AssertCode(ar, 0)
}

// AssertFail 断言响应失败
func AssertFail(ar *ApiResponse) error {
	if ar.Code == 0 {
		return fmt.Errorf("期望失败但成功返回, message=%s", ar.Message)
	}
	return nil
}

// RandomAccount 生成随机测试账号
func RandomAccount() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(9999999999))
	return fmt.Sprintf("test_%010d", n.Int64())
}

// RandomString 生成随机字符串
func RandomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		idx, _ := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		b[i] = letters[idx.Int64()]
	}
	return string(b)
}
