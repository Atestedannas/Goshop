package functional

import (
	"encoding/json"
	"testing"

	"goshop/test/helper"
)

// TestFavoritesFlow 收藏完整流程：添加 → 列表 → 删除
func TestFavoritesFlow(t *testing.T) {
	// 1. 添加收藏
	var ar helper.ApiResponse
	err := client.PostJSON("/api/user/favorites/add", map[string]interface{}{
		"itemId": 1,
	}, &ar)
	if err != nil {
		t.Fatalf("添加收藏失败: %v", err)
	}
	if ar.Code != 0 {
		t.Fatalf("添加收藏返回错误: code=%d msg=%s", ar.Code, ar.Message)
	}
	var addRes struct {
		FavoritesItemId uint `json:"favoritesItemId"`
	}
	json.Unmarshal(ar.Data, &addRes)
	favId := addRes.FavoritesItemId
	if favId == 0 {
		t.Fatal("添加收藏返回 favoritesItemId 为 0")
	}
	t.Logf("添加收藏成功: favoritesItemId=%d", favId)

	// 2. 列表
	if err := client.GetJSON("/api/user/favorites/list?page=1&size=20", &ar); err != nil {
		t.Fatalf("收藏列表失败: %v", err)
	}
	if ar.Code != 0 {
		t.Fatalf("收藏列表返回错误: code=%d msg=%s", ar.Code, ar.Message)
	}
	var listRes struct {
		Items []struct {
			FavoritesItemId uint   `json:"favoritesItemId"`
			ItemId          uint64 `json:"itemId"`
		} `json:"items"`
		Total int `json:"total"`
	}
	json.Unmarshal(ar.Data, &listRes)
	t.Logf("收藏列表: total=%d", listRes.Total)

	// 3. 删除
	err = client.PostJSON("/api/user/favorites/remove", map[string]interface{}{
		"favoritesItemId": favId,
	}, &ar)
	if err != nil {
		t.Fatalf("删除收藏失败: %v", err)
	}
	if ar.Code != 0 {
		t.Fatalf("删除收藏返回错误: code=%d msg=%s", ar.Code, ar.Message)
	}
	t.Log("删除收藏成功")
}
