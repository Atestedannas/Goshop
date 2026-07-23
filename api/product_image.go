package api

import "github.com/gogf/gf/v2/frame/g"

// ProductImage 商品图片 API
type ProductImage struct {
	ListReq   ProductImageListReq
	ListRes   ProductImageListRes
	AddReq    ProductImageAddReq
	AddRes    ProductImageAddRes
	EditReq   ProductImageEditReq
	EditRes   ProductImageEditRes
	RemoveReq ProductImageRemoveReq
	RemoveRes ProductImageRemoveRes
}

type ProductImageListReq struct {
	g.Meta    `path:"/api/product/image/list" method:"GET" tags:"商品图片"`
	ProductId uint64 `json:"productId"`
	StoreId   uint   `json:"storeId"`
	ColorId   int64  `json:"colorId"`
	Page      int    `json:"page" d:"1"`
	Size      int    `json:"size" d:"20"`
}

type ProductImageListRes struct {
	Items []ProductImageItem `json:"items"`
	Total int                `json:"total"`
	Page  int                `json:"page"`
	Size  int                `json:"size"`
}

type ProductImageItem struct {
	ProductImageId   uint64 `json:"productImageId"`
	ProductId        uint64 `json:"productId"`
	StoreId          uint   `json:"storeId"`
	ColorId          int64  `json:"colorId"`
	ColorName        string `json:"colorName"`
	ItemImageDefault string `json:"itemImageDefault"`
	ItemImageOther   string `json:"itemImageOther"`
	ItemVideo        string `json:"itemVideo"`
}

type ProductImageAddReq struct {
	g.Meta           `path:"/api/product/image/add" method:"POST" tags:"商品图片"`
	ProductId        uint64 `json:"productId"`
	StoreId          uint   `json:"storeId"`
	ColorId          int64  `json:"colorId"`
	ColorName        string `json:"colorName"`
	ItemImageDefault string `json:"itemImageDefault"`
	ItemImageOther   string `json:"itemImageOther"`
	ItemVideo        string `json:"itemVideo"`
}

type ProductImageAddRes struct {
	ProductImageId uint64 `json:"productImageId"`
}

type ProductImageEditReq struct {
	g.Meta           `path:"/api/product/image/edit" method:"POST" tags:"商品图片"`
	ProductImageId   uint64 `json:"productImageId" v:"required#图片ID不能为空"`
	ProductId        uint64 `json:"productId"`
	StoreId          uint   `json:"storeId"`
	ColorId          int64  `json:"colorId"`
	ColorName        string `json:"colorName"`
	ItemImageDefault string `json:"itemImageDefault"`
	ItemImageOther   string `json:"itemImageOther"`
	ItemVideo        string `json:"itemVideo"`
}

type ProductImageEditRes struct{}

type ProductImageRemoveReq struct {
	g.Meta         `path:"/api/product/image/remove" method:"POST" tags:"商品图片"`
	ProductImageId uint64 `json:"productImageId" v:"required#图片ID不能为空"`
}

type ProductImageRemoveRes struct{}
