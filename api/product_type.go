package api

import "github.com/gogf/gf/v2/frame/g"

// ProductType 商品类型
type ProductType struct {
	ListReq   ProductTypeListReq
	ListRes   ProductTypeListRes
	AddReq    ProductTypeAddReq
	AddRes    ProductTypeAddRes
	EditReq   ProductTypeEditReq
	EditRes   ProductTypeEditRes
	RemoveReq ProductTypeRemoveReq
	RemoveRes ProductTypeRemoveRes
}

type ProductTypeListReq struct {
	g.Meta     `path:"/api/product/type/list" method:"GET" tags:"商品类型"`
	TypeName   string `json:"typeName"` // 类型名称模糊搜索
	CategoryId uint   `json:"categoryId"`
	Page       int    `json:"page" d:"1"`
	Size       int    `json:"size" d:"20"`
}

type ProductTypeListRes struct {
	Items []ProductTypeItem `json:"items"`
	Total int               `json:"total"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
}

type ProductTypeItem struct {
	TypeId      uint   `json:"typeId"`
	TypeName    string `json:"typeName"`
	TypeRemark  string `json:"typeRemark"`
	CategoryId  uint   `json:"categoryId"`
	SpecIds     string `json:"specIds"`
	BrandIds    string `json:"brandIds"`
	AssistIds   string `json:"assistIds"`
	TypeIsDraft bool   `json:"typeIsDraft"`
	TypeBuildin bool   `json:"typeBuildin"`
}

type ProductTypeAddReq struct {
	g.Meta      `path:"/api/product/type/add" method:"POST" tags:"商品类型"`
	TypeName    string `json:"typeName" v:"required#类型名称不能为空"`
	TypeRemark  string `json:"typeRemark"`
	CategoryId  uint   `json:"categoryId"`
	SpecIds     string `json:"specIds"`
	BrandIds    string `json:"brandIds"`
	AssistIds   string `json:"assistIds"`
	TypeIsDraft bool   `json:"typeIsDraft"`
	TypeBuildin bool   `json:"typeBuildin"`
}

type ProductTypeAddRes struct {
	TypeId uint `json:"typeId"`
}

type ProductTypeEditReq struct {
	g.Meta      `path:"/api/product/type/edit" method:"POST" tags:"商品类型"`
	TypeId      uint   `json:"typeId" v:"required#类型ID不能为空"`
	TypeName    string `json:"typeName"`
	TypeRemark  string `json:"typeRemark"`
	CategoryId  uint   `json:"categoryId"`
	SpecIds     string `json:"specIds"`
	BrandIds    string `json:"brandIds"`
	AssistIds   string `json:"assistIds"`
	TypeIsDraft bool   `json:"typeIsDraft"`
	TypeBuildin bool   `json:"typeBuildin"`
}

type ProductTypeEditRes struct {
	TypeId uint `json:"typeId"`
}

type ProductTypeRemoveReq struct {
	g.Meta `path:"/api/product/type/remove" method:"POST" tags:"商品类型"`
	TypeId uint `json:"typeId" v:"required#类型ID不能为空"`
}

type ProductTypeRemoveRes struct{}
