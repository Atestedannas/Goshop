package api

import "github.com/gogf/gf/v2/frame/g"

// ProductMeta 商品元数据 API
type ProductMeta struct {
	ListReq   ProductMetaListReq
	ListRes   ProductMetaListRes
	AddReq    ProductMetaAddReq
	AddRes    ProductMetaAddRes
	EditReq   ProductMetaEditReq
	EditRes   ProductMetaEditRes
	RemoveReq ProductMetaRemoveReq
	RemoveRes ProductMetaRemoveRes
}

type ProductMetaListReq struct {
	g.Meta  `path:"/api/product/meta/list" method:"GET" tags:"商品元数据"`
	DataId  uint   `json:"dataId"`
	MetaKey string `json:"metaKey"`
	Page    int    `json:"page" d:"1"`
	Size    int    `json:"size" d:"20"`
}

type ProductMetaListRes struct {
	Items []ProductMetaItem `json:"items"`
	Total int               `json:"total"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
}

type ProductMetaItem struct {
	MetaId       string `json:"metaId"`
	DataId       uint   `json:"dataId"`
	MetaKey      string `json:"metaKey"`
	MetaValue    string `json:"metaValue"`
	MetaDatatype string `json:"metaDatatype"`
}

type ProductMetaAddReq struct {
	g.Meta       `path:"/api/product/meta/add" method:"POST" tags:"商品元数据"`
	MetaId       string `json:"metaId"`
	DataId       uint   `json:"dataId"`
	MetaKey      string `json:"metaKey"`
	MetaValue    string `json:"metaValue"`
	MetaDatatype string `json:"metaDatatype"`
}

type ProductMetaAddRes struct{}

type ProductMetaEditReq struct {
	g.Meta       `path:"/api/product/meta/edit" method:"POST" tags:"商品元数据"`
	MetaId       string `json:"metaId" v:"required#元数据ID不能为空"`
	MetaValue    string `json:"metaValue"`
	MetaDatatype string `json:"metaDatatype"`
}

type ProductMetaEditRes struct{}

type ProductMetaRemoveReq struct {
	g.Meta `path:"/api/product/meta/remove" method:"POST" tags:"商品元数据"`
	MetaId string `json:"metaId" v:"required#元数据ID不能为空"`
}

type ProductMetaRemoveRes struct{}
