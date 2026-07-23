package api

import "github.com/gogf/gf/v2/frame/g"

// ProductSpecItem 规格值
type ProductSpecItem struct {
	ListReq   ProductSpecItemListReq
	ListRes   ProductSpecItemListRes
	AddReq    ProductSpecItemAddReq
	AddRes    ProductSpecItemAddRes
	EditReq   ProductSpecItemEditReq
	EditRes   ProductSpecItemEditRes
	RemoveReq ProductSpecItemRemoveReq
	RemoveRes ProductSpecItemRemoveRes
}

type ProductSpecItemListReq struct {
	g.Meta       `path:"/api/product/specItem/list" method:"GET" tags:"规格值"`
	SpecItemName string `json:"specItemName"` // 规格值名称模糊搜索
	SpecId       uint   `json:"specId"`
	CategoryId   uint   `json:"categoryId"`
	Page         int    `json:"page" d:"1"`
	Size         int    `json:"size" d:"20"`
}

type ProductSpecItemListRes struct {
	Items []ProductSpecItemItem `json:"items"`
	Total int                   `json:"total"`
	Page  int                   `json:"page"`
	Size  int                   `json:"size"`
}

type ProductSpecItemItem struct {
	SpecItemId     uint   `json:"specItemId"`
	StoreId        uint   `json:"storeId"`
	CategoryId     uint   `json:"categoryId"`
	SpecId         uint   `json:"specId"`
	SpecItemName   string `json:"specItemName"`
	SpecItemSort   uint   `json:"specItemSort"`
	SpecItemEnable bool   `json:"specItemEnable"`
}

type ProductSpecItemAddReq struct {
	g.Meta         `path:"/api/product/specItem/add" method:"POST" tags:"规格值"`
	StoreId        uint   `json:"storeId"`
	CategoryId     uint   `json:"categoryId"`
	SpecId         uint   `json:"specId"`
	SpecItemName   string `json:"specItemName" v:"required#规格值名称不能为空"`
	SpecItemSort   uint   `json:"specItemSort"`
	SpecItemEnable bool   `json:"specItemEnable"`
}

type ProductSpecItemAddRes struct {
	SpecItemId uint `json:"specItemId"`
}

type ProductSpecItemEditReq struct {
	g.Meta         `path:"/api/product/specItem/edit" method:"POST" tags:"规格值"`
	SpecItemId     uint   `json:"specItemId" v:"required#规格值ID不能为空"`
	StoreId        uint   `json:"storeId"`
	CategoryId     uint   `json:"categoryId"`
	SpecId         uint   `json:"specId"`
	SpecItemName   string `json:"specItemName"`
	SpecItemSort   uint   `json:"specItemSort"`
	SpecItemEnable bool   `json:"specItemEnable"`
}

type ProductSpecItemEditRes struct {
	SpecItemId uint `json:"specItemId"`
}

type ProductSpecItemRemoveReq struct {
	g.Meta     `path:"/api/product/specItem/remove" method:"POST" tags:"规格值"`
	SpecItemId uint `json:"specItemId" v:"required#规格值ID不能为空"`
}

type ProductSpecItemRemoveRes struct{}
