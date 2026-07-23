package api

import "github.com/gogf/gf/v2/frame/g"

// ProductSpec 商品规格
type ProductSpec struct {
	ListReq   ProductSpecListReq
	ListRes   ProductSpecListRes
	AddReq    ProductSpecAddReq
	AddRes    ProductSpecAddRes
	EditReq   ProductSpecEditReq
	EditRes   ProductSpecEditRes
	RemoveReq ProductSpecRemoveReq
	RemoveRes ProductSpecRemoveRes
}

type ProductSpecListReq struct {
	g.Meta     `path:"/api/product/spec/list" method:"GET" tags:"商品规格"`
	SpecName   string `json:"specName"` // 规格名称模糊搜索
	CategoryId uint   `json:"categoryId"`
	Page       int    `json:"page" d:"1"`
	Size       int    `json:"size" d:"20"`
}

type ProductSpecListRes struct {
	Items []ProductSpecInfo `json:"items"`
	Total int               `json:"total"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
}

type ProductSpecInfo struct {
	SpecId      uint   `json:"specId"`
	SpecName    string `json:"specName"`
	SpecRemark  string `json:"specRemark"`
	SpecFormat  string `json:"specFormat"`
	SpecSort    uint   `json:"specSort"`
	CategoryId  uint   `json:"categoryId"`
	SpecBuildin bool   `json:"specBuildin"`
}

type ProductSpecAddReq struct {
	g.Meta      `path:"/api/product/spec/add" method:"POST" tags:"商品规格"`
	SpecName    string `json:"specName" v:"required#规格名称不能为空"`
	SpecRemark  string `json:"specRemark"`
	SpecFormat  string `json:"specFormat"`
	SpecSort    uint   `json:"specSort"`
	CategoryId  uint   `json:"categoryId"`
	SpecBuildin bool   `json:"specBuildin"`
}

type ProductSpecAddRes struct {
	SpecId uint `json:"specId"`
}

type ProductSpecEditReq struct {
	g.Meta      `path:"/api/product/spec/edit" method:"POST" tags:"商品规格"`
	SpecId      uint   `json:"specId" v:"required#规格ID不能为空"`
	SpecName    string `json:"specName"`
	SpecRemark  string `json:"specRemark"`
	SpecFormat  string `json:"specFormat"`
	SpecSort    uint   `json:"specSort"`
	CategoryId  uint   `json:"categoryId"`
	SpecBuildin bool   `json:"specBuildin"`
}

type ProductSpecEditRes struct {
	SpecId uint `json:"specId"`
}

type ProductSpecRemoveReq struct {
	g.Meta `path:"/api/product/spec/remove" method:"POST" tags:"商品规格"`
	SpecId uint `json:"specId" v:"required#规格ID不能为空"`
}

type ProductSpecRemoveRes struct{}
