package api

import "github.com/gogf/gf/v2/frame/g"

// ProductItemSeq 商品序号 API
type ProductItemSeq struct {
	ListReq   ProductItemSeqListReq
	ListRes   ProductItemSeqListRes
	AddReq    ProductItemSeqAddReq
	AddRes    ProductItemSeqAddRes
	EditReq   ProductItemSeqEditReq
	EditRes   ProductItemSeqEditRes
	RemoveReq ProductItemSeqRemoveReq
	RemoveRes ProductItemSeqRemoveRes
}

type ProductItemSeqListReq struct {
	g.Meta    `path:"/api/product/item/seq/list" method:"GET" tags:"商品序号"`
	ItemId    uint64 `json:"itemId"`
	ProductId uint64 `json:"productId"`
	Page      int    `json:"page" d:"1"`
	Size      int    `json:"size" d:"20"`
}

type ProductItemSeqListRes struct {
	Items []ProductItemSeqItem `json:"items"`
	Total int                  `json:"total"`
	Page  int                  `json:"page"`
	Size  int                  `json:"size"`
}

type ProductItemSeqItem struct {
	ProductItemSeqId  string `json:"productItemSeqId"`
	ProductItemSeqVal string `json:"productItemSeqVal"`
	ItemId            uint64 `json:"itemId"`
	ProductId         uint64 `json:"productId"`
}

type ProductItemSeqAddReq struct {
	g.Meta            `path:"/api/product/item/seq/add" method:"POST" tags:"商品序号"`
	ProductItemSeqId  string `json:"productItemSeqId"`
	ProductItemSeqVal string `json:"productItemSeqVal"`
	ItemId            uint64 `json:"itemId"`
	ProductId         uint64 `json:"productId"`
}

type ProductItemSeqAddRes struct{}

type ProductItemSeqEditReq struct {
	g.Meta            `path:"/api/product/item/seq/edit" method:"POST" tags:"商品序号"`
	ProductItemSeqId  string `json:"productItemSeqId" v:"required#编号不能为空"`
	ProductItemSeqVal string `json:"productItemSeqVal"`
	ItemId            uint64 `json:"itemId"`
	ProductId         uint64 `json:"productId"`
}

type ProductItemSeqEditRes struct{}

type ProductItemSeqRemoveReq struct {
	g.Meta           `path:"/api/product/item/seq/remove" method:"POST" tags:"商品序号"`
	ProductItemSeqId string `json:"productItemSeqId" v:"required#编号不能为空"`
}

type ProductItemSeqRemoveRes struct{}
