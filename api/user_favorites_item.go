package api

import "github.com/gogf/gf/v2/frame/g"

// UserFavoritesItem 用户收藏 API
type UserFavoritesItem struct {
	List      UserFavoritesItemListReq
	ListRes   UserFavoritesItemListRes
	Add       UserFavoritesItemAddReq
	AddRes    UserFavoritesItemAddRes
	Remove    UserFavoritesItemRemoveReq
	RemoveRes UserFavoritesItemRemoveRes
}

// --- 列表 ---
type UserFavoritesItemListReq struct {
	g.Meta `path:"/api/user/favorites/list" method:"GET" tags:"用户收藏"`
	UserId uint `json:"userId"`
	Page   int  `json:"page" d:"1"`
	Size   int  `json:"size" d:"20"`
}

type UserFavoritesItemListRes struct {
	Items []UserFavoritesItemItem `json:"items"`
	Total int                     `json:"total"`
	Page  int                     `json:"page"`
	Size  int                     `json:"size"`
}

type UserFavoritesItemItem struct {
	FavoritesItemId   uint   `json:"favoritesItemId"`
	UserId            uint   `json:"userId"`
	ItemId            uint64 `json:"itemId"`
	FavoritesItemTime uint64 `json:"favoritesItemTime"`
}

// --- 新增 ---
type UserFavoritesItemAddReq struct {
	g.Meta `path:"/api/user/favorites/add" method:"POST" tags:"用户收藏"`
	ItemId uint64 `json:"itemId" v:"required#商品ID不能为空"`
}

type UserFavoritesItemAddRes struct {
	FavoritesItemId uint `json:"favoritesItemId"`
}

// --- 删除 ---
type UserFavoritesItemRemoveReq struct {
	g.Meta          `path:"/api/user/favorites/remove" method:"POST" tags:"用户收藏"`
	FavoritesItemId uint `json:"favoritesItemId" v:"required#收藏ID不能为空"`
}

type UserFavoritesItemRemoveRes struct{}
