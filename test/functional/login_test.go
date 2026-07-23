package functional

import (
	"testing"

	"goshop/test/helper"
)

// TestRegisterAndLogin 注册→登录→获取信息 全流程
func TestRegisterAndLogin(t *testing.T) {
	c := helper.NewClient()
	account := helper.RandomAccount()
	password := "test123456"
	nickname := "测试用户"

	// 1. 注册
	ar, err := c.Register(account, password, nickname)
	if err != nil {
		t.Fatalf("注册失败: %v", err)
	}
	if err := helper.AssertOK(ar); err != nil {
		t.Fatalf("注册响应异常: %v", err)
	}
	t.Logf("注册成功: account=%s, userId=%s", account, string(ar.Data))

	// 2. 重复注册 → 应失败
	ar, err = c.Register(account, password, nickname)
	if err != nil {
		t.Fatalf("重复注册请求失败: %v", err)
	}
	if err := helper.AssertFail(ar); err != nil {
		t.Fatalf("重复注册应该失败: %v", err)
	}
	t.Logf("重复注册正确拒绝: %s", ar.Message)

	// 3. 登录
	ar, err = c.Login(account, password)
	if err != nil {
		t.Fatalf("登录失败: %v", err)
	}
	if err := helper.AssertOK(ar); err != nil {
		t.Fatalf("登录响应异常: %v", err)
	}
	t.Logf("登录成功, Token 已自动保存")

	// 4. 获取用户信息（需登录）
	ar, err = c.GetInfo()
	if err != nil {
		t.Fatalf("获取用户信息失败: %v", err)
	}
	if err := helper.AssertOK(ar); err != nil {
		t.Fatalf("获取用户信息异常: %v", err)
	}
	t.Logf("获取用户信息成功: %s", string(ar.Data))
}

// TestLoginFail 错误密码场景
func TestLoginFail(t *testing.T) {
	c := helper.NewClient()

	ar, err := c.Login("nonexist_user", "wrong_pass")
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	if err := helper.AssertFail(ar); err != nil {
		t.Fatalf("错误密码应该返回失败: %v", err)
	}
	t.Logf("错误密码正确拒绝: %s", ar.Message)
}
