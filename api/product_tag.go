package api

import "github.com/gogf/gf/v2/frame/g"

// ProductTag 商品标签
type ProductTag struct {
	ListReq   ProductTagListReq
	ListRes   ProductTagListRes
	AddReq    ProductTagAddReq
	AddRes    ProductTagAddRes
	EditReq   ProductTagEditReq
	EditRes   ProductTagEditRes
	RemoveReq ProductTagRemoveReq
	RemoveRes ProductTagRemoveRes
}

type ProductTagListReq struct {
	g.Meta         `path:"/api/product/tag/list" method:"GET" tags:"商品标签"`
	ProductTagName string `json:"productTagName"` // 标签名称模糊搜索
	Page           int    `json:"page" d:"1"`
	Size           int    `json:"size" d:"20"`
}

type ProductTagListRes struct {
	Items []ProductTagItem `json:"items"`
	Total int              `json:"total"`
	Page  int              `json:"page"`
	Size  int              `json:"size"`
}

type ProductTagItem struct {
	ProductTagId   uint   `json:"productTagId"`
	ProductTagName string `json:"productTagName"`
	StoreId        uint   `json:"storeId"`
	CreateTime     string `json:"createTime"`
	ProductTagSort uint   `json:"productTagSort"`
}

type ProductTagAddReq struct {
	g.Meta         `path:"/api/product/tag/add" method:"POST" tags:"商品标签"`
	ProductTagName string `json:"productTagName" v:"required#标签名称不能为空"`
	StoreId        uint   `json:"storeId"`
	ProductTagSort uint   `json:"productTagSort"`
}

type ProductTagAddRes struct {
	ProductTagId uint `json:"productTagId"`
}

type ProductTagEditReq struct {
	g.Meta         `path:"/api/product/tag/edit" method:"POST" tags:"商品标签"`
	ProductTagId   uint   `json:"productTagId" v:"required#标签ID不能为空"`
	ProductTagName string `json:"productTagName"`
	StoreId        uint   `json:"storeId"`
	ProductTagSort uint   `json:"productTagSort"`
}

type ProductTagEditRes struct {
	ProductTagId uint `json:"productTagId"`
}

type ProductTagRemoveReq struct {
	g.Meta       `path:"/api/product/tag/remove" method:"POST" tags:"商品标签"`
	ProductTagId uint `json:"productTagId" v:"required#标签ID不能为空"`
}

type ProductTagRemoveRes struct{}
