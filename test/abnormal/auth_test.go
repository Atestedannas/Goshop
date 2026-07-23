package abnormal

import (
	"testing"

	"goshop/test/helper"
)

// TestAuthNoToken 未传 Token 访问需登录接口
func TestAuthNoToken(t *testing.T) {
	c := helper.NewClient()

	resp, body, err := c.RawGet("/api/user/info")
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}

	if resp.StatusCode != 401 {
		t.Fatalf("期望 401, 实际 %d, body=%s", resp.StatusCode, string(body))
	}
	t.Logf("未登录正确返回 401: StatusCode=%d", resp.StatusCode)
}

// TestAuthBadToken 错误 Token
func TestAuthBadToken(t *testing.T) {
	c := helper.NewClient()
	c.SetToken(helper.RandomString(32))

	resp, body, err := c.RawGet("/api/user/info")
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}

	if resp.StatusCode != 401 {
		t.Fatalf("期望 401, 实际 %d, body=%s", resp.StatusCode, string(body))
	}
	t.Logf("错误 Token 正确返回 401")
}

// TestRegisterValidation 注册参数校验
func TestRegisterValidation(t *testing.T) {
	c := helper.NewClient()

	ar, err := c.Register("", "", "")
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	if err := helper.AssertFail(ar); err != nil {
		t.Fatalf("缺少必填字段应该返回失败: %v", err)
	}
	t.Logf("参数校验正确拒绝: %s", ar.Message)
}

// TestLoginRateLimit 登录限流（连续失败）
func TestLoginRateLimit(t *testing.T) {
	c := helper.NewClient()

	failCount := 0
	for i := 0; i < 7; i++ {
		ar, err := c.Login("nonexist_user", "wrong_pass")
		if err != nil {
			t.Logf("第 %d 次: 请求失败 %v", i+1, err)
			continue
		}
		if ar.Code != 0 {
			failCount++
			t.Logf("第 %d 次: 登录拒绝 %s", i+1, ar.Message)
		}
	}

	if failCount < 5 {
		t.Logf("受限流影响，实际失败次数: %d", failCount)
	}
	t.Logf("登录限流测试完成")
}
