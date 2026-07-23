package functional

import (
	"encoding/json"
	"testing"

	"goshop/test/helper"
)

// TestUserInfo 测试用户全局信息
type TestUserInfo struct {
	Account  string
	Password string
	Nickname string
	Token    string
	UserId   uint64
}

var testUser TestUserInfo
var client *helper.TestClient

// TestMain 全局初始化：注册测试用户、登录获取 Token
func TestMain(m *testing.M) {
	client = helper.NewClient()

	account := helper.RandomAccount()
	password := "Test123456!"
	nickname := "测试用户"

	// 1. 注册新用户
	ar, err := client.Register(account, password, nickname)
	if err != nil {
		panic("注册失败: " + err.Error())
	}
	if ar.Code != 0 {
		// 如果注册失败（如账号已存在），尝试登录
		ar, err = client.Login(account, password)
		if err != nil || ar.Code != 0 {
			panic("登录失败: " + ar.Message)
		}
	} else {
		// 注册成功后登录获取 Token
		ar, err = client.Login(account, password)
		if err != nil || ar.Code != 0 {
			panic("登录失败: " + ar.Message)
		}
	}

	testUser.Account = account
	testUser.Password = password
	testUser.Nickname = nickname
	testUser.Token = client.Token

	// 2. 获取 UserId
	ar, err = client.GetInfo()
	if err == nil && ar.Code == 0 {
		var info struct {
			Id uint64 `json:"id"`
		}
		json.Unmarshal(ar.Data, &info)
		testUser.UserId = info.Id
	}

	m.Run()
}
