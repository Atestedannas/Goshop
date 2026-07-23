package functional

import (
	"encoding/json"
	"testing"

	"goshop/test/helper"
)

// TestCartFlow 购物车完整流程：添加 → 列表 → 修改 → 删除
func TestCartFlow(t *testing.T) {
	// 1. 添加购物车
	var ar helper.ApiResponse
	err := client.PostJSON("/api/user/cart/add", map[string]interface{}{
		"productId":    1,
		"itemId":       1,
		"cartQuantity": 2,
	}, &ar)
	if err != nil {
		t.Fatalf("添加购物车失败: %v", err)
	}
	if ar.Code != 0 {
		t.Fatalf("添加购物车返回错误: code=%d msg=%s", ar.Code, ar.Message)
	}
	var addRes struct {
		CartId uint64 `json:"cartId"`
	}
	json.Unmarshal(ar.Data, &addRes)
	cartId := addRes.CartId
	if cartId == 0 {
		t.Fatal("添加购物车返回 cartId 为 0")
	}
	t.Logf("添加购物车成功: cartId=%d", cartId)

	// 2. 列表
	if err := client.GetJSON("/api/user/cart/list?page=1&size=20", &ar); err != nil {
		t.Fatalf("购物车列表失败: %v", err)
	}
	if ar.Code != 0 {
		t.Fatalf("购物车列表返回错误: code=%d msg=%s", ar.Code, ar.Message)
	}
	var listRes struct {
		Items []struct {
			CartId       uint64 `json:"cartId"`
			CartQuantity uint   `json:"cartQuantity"`
			ProductId    uint64 `json:"productId"`
		} `json:"items"`
		Total int `json:"total"`
	}
	json.Unmarshal(ar.Data, &listRes)
	if listRes.Total == 0 {
		t.Fatal("购物车列表为空，预期至少 1 条")
	}
	t.Logf("购物车列表: total=%d", listRes.Total)

	// 3. 修改数量
	err = client.PostJSON("/api/user/cart/edit", map[string]interface{}{
		"cartId":       cartId,
		"cartQuantity": 5,
	}, &ar)
	if err != nil {
		t.Fatalf("修改购物车失败: %v", err)
	}
	if ar.Code != 0 {
		t.Fatalf("修改购物车返回错误: code=%d msg=%s", ar.Code, ar.Message)
	}
	t.Log("修改购物车成功")

	// 4. 删除
	err = client.PostJSON("/api/user/cart/remove", map[string]interface{}{
		"cartId": cartId,
	}, &ar)
	if err != nil {
		t.Fatalf("删除购物车失败: %v", err)
	}
	if ar.Code != 0 {
		t.Fatalf("删除购物车返回错误: code=%d msg=%s", ar.Code, ar.Message)
	}

	t.Log("删除购物车成功")
}
