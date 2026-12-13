package api

import "github.com/gogf/gf/v2/frame/g"

// 用户购物车模块：管理用户的购物车商品
type UserCart struct {
	List      UserCartListReq
	ListRes   UserCartListRes
	Add       UserCartAddReq
	AddRes    UserCartAddRes
	Edit      UserCartEditReq
	EditRes   UserCartEditRes
	Remove    UserCartRemoveReq
	RemoveRes UserCartRemoveRes
	Merge     UserCartMergeReq
	MergeRes  UserCartMergeRes
}

// --- 登录后合并游客购物车 ---
type UserCartMergeReq struct {
	g.Meta `path:"/api/user/cart/merge" method:"POST" tags:"购物车"`
}
type UserCartMergeRes struct {
	Merged int `json:"merged"`
}

// --- 查询用户的购物车列表（分页） ---
type UserCartListReq struct {
	g.Meta `path:"/api/user/cart/list" method:"GET" tags:"购物车"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"20"`
}

type UserCartListRes struct {
	Items []UserCartItem `json:"items"`
	Total int            `json:"total"`
	Page  int            `json:"page"`
	Size  int            `json:"size"`
}

type UserCartItem struct {
	CartId         uint64 `json:"cartId"`
	UserId         uint   `json:"userId"`
	StoreId        uint   `json:"storeId"`
	ChainId        uint   `json:"chainId"`
	ProductId      uint64 `json:"productId"`
	ItemId         uint64 `json:"itemId"`
	CartQuantity   uint   `json:"cartQuantity"`
	CartType       uint   `json:"cartType"`
	ActivityId     uint   `json:"activityId"`
	ActivityItemId uint64 `json:"activityItemId"`
	CartSelect     int    `json:"cartSelect"`
	CartTtl        uint64 `json:"cartTtl"`
	CartTime       uint64 `json:"cartTime"`
	CartFile       string `json:"cartFile"`
	Version        uint   `json:"version"`
}

// --- 添加商品到购物车 ---
type UserCartAddReq struct {
	g.Meta         `path:"/api/user/cart/add" method:"POST" tags:"购物车"`
	UserId         uint   `json:"userId"`
	StoreId        uint   `json:"storeId" d:"0"`
	ChainId        uint   `json:"chainId" d:"0"`
	ProductId      uint64 `json:"productId" v:"required#产品ID不能为空"`
	ItemId         uint64 `json:"itemId" v:"required#商品ID不能为空"`
	CartQuantity   uint   `json:"cartQuantity" d:"1"`
	CartType       uint   `json:"cartType" d:"1"`
	ActivityId     uint   `json:"activityId" d:"0"`
	ActivityItemId uint64 `json:"activityItemId" d:"0"`
}

type UserCartAddRes struct {
	CartId uint64 `json:"cartId"`
}

// --- 修改购物车商品数量或选中状态 ---
type UserCartEditReq struct {
	g.Meta       `path:"/api/user/cart/edit" method:"POST" tags:"购物车"`
	CartId       uint64 `json:"cartId" v:"required#购物车ID不能为空"`
	CartQuantity uint   `json:"cartQuantity"`
	CartSelect   int    `json:"cartSelect"`
}

type UserCartEditRes struct{}

// --- 删除购物车中的商品 ---
type UserCartRemoveReq struct {
	g.Meta `path:"/api/user/cart/remove" method:"POST" tags:"购物车"`
	CartId uint64 `json:"cartId" v:"required#购物车ID不能为空"`
}

type UserCartRemoveRes struct{}
