package functional

import (
	"encoding/json"
	"testing"

	"goshop/test/helper"
)

// TestAddressFlow 收货地址完整流程：添加 → 列表 → 编辑 → 删除
func TestAddressFlow(t *testing.T) {
	// 1. 添加
	var ar helper.ApiResponse
	err := client.PostJSON("/api/user/address/add", map[string]interface{}{
		"udName":       "张三",
		"udMobile":     "13800138000",
		"udProvinceId": 110000,
		"udProvince":   "北京市",
		"udCityId":     110100,
		"udCity":       "北京市",
		"udAddress":    "朝阳区测试路100号",
		"udIsDefault":  1,
	}, &ar)
	if err != nil {
		t.Fatalf("添加地址失败: %v", err)
	}
	if ar.Code != 0 {
		t.Fatalf("添加地址返回错误: code=%d msg=%s", ar.Code, ar.Message)
	}
	var addRes struct {
		UdId uint `json:"udId"`
	}
	json.Unmarshal(ar.Data, &addRes)
	addrId := addRes.UdId
	if addrId == 0 {
		t.Fatal("添加地址返回 udId 为 0")
	}
	t.Logf("添加地址成功: udId=%d", addrId)

	// 2. 列表
	if err := client.GetJSON("/api/user/address/list", &ar); err != nil {
		t.Fatalf("地址列表失败: %v", err)
	}
	if ar.Code != 0 {
		t.Fatalf("地址列表返回错误: code=%d msg=%s", ar.Code, ar.Message)
	}
	var listRes struct {
		Items []struct {
			UdId     uint   `json:"udId"`
			UdName   string `json:"udName"`
			UdMobile string `json:"udMobile"`
		} `json:"items"`
	}
	json.Unmarshal(ar.Data, &listRes)
	if len(listRes.Items) == 0 {
		t.Fatal("地址列表为空，预期至少 1 条")
	}
	t.Logf("地址列表: count=%d", len(listRes.Items))

	// 3. 编辑
	err = client.PostJSON("/api/user/address/edit", map[string]interface{}{
		"udId":     addrId,
		"udName":   "李四",
		"udMobile": "13900139000",
	}, &ar)
	if err != nil {
		t.Fatalf("编辑地址失败: %v", err)
	}
	if ar.Code != 0 {
		t.Fatalf("编辑地址返回错误: code=%d msg=%s", ar.Code, ar.Message)
	}
	t.Log("编辑地址成功")

	// 4. 删除
	err = client.PostJSON("/api/user/address/remove", map[string]interface{}{
		"udId": addrId,
	}, &ar)
	if err != nil {
		t.Fatalf("删除地址失败: %v", err)
	}
	if ar.Code != 0 {
		t.Fatalf("删除地址返回错误: code=%d msg=%s", ar.Code, ar.Message)
	}
	t.Log("删除地址成功")
}
