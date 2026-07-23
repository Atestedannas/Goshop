package api

import "github.com/gogf/gf/v2/frame/g"

// ProductItem 商品SKU
type ProductItem struct {
	ListReq   ProductItemListReq
	ListRes   ProductItemListRes
	AddReq    ProductItemAddReq
	AddRes    ProductItemAddRes
	EditReq   ProductItemEditReq
	EditRes   ProductItemEditRes
	RemoveReq ProductItemRemoveReq
	RemoveRes ProductItemRemoveRes
}

type ProductItemListReq struct {
	g.Meta    `path:"/api/product/item/list" method:"GET" tags:"商品SKU"`
	ItemName  string `json:"itemName"` // SKU名称模糊搜索
	ProductId uint64 `json:"productId"`
	StoreId   uint   `json:"storeId"`
	Page      int    `json:"page" d:"1"`
	Size      int    `json:"size" d:"20"`
}

type ProductItemListRes struct {
	Items []ProductItemItem `json:"items"`
	Total int               `json:"total"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
}

type ProductItemItem struct {
	ItemId             uint64  `json:"itemId"`
	ItemName           string  `json:"itemName"`
	ItemIndex          string  `json:"itemIndex"`
	ProductId          uint64  `json:"productId"`
	ColorId            int64   `json:"colorId"`
	ItemIsDefault      bool    `json:"itemIsDefault"`
	ItemNumber         string  `json:"itemNumber"`
	ItemBarcode        string  `json:"itemBarcode"`
	ItemCostPrice      float64 `json:"itemCostPrice"`
	ItemUnitPrice      float64 `json:"itemUnitPrice"`
	ItemMarketPrice    float64 `json:"itemMarketPrice"`
	ItemUnitPoints     float64 `json:"itemUnitPoints"`
	ItemQuantity       uint    `json:"itemQuantity"`
	ItemQuantityFrozen uint    `json:"itemQuantityFrozen"`
	ItemWarnQuantity   uint    `json:"itemWarnQuantity"`
	ItemEnable         uint    `json:"itemEnable"`
	ItemWeight         float64 `json:"itemWeight"`
	ItemVolume         float64 `json:"itemVolume"`
	ItemSrcId          int64   `json:"itemSrcId"`
	StoreId            uint    `json:"storeId"`
	Version            uint    `json:"version"`
}

type ProductItemAddReq struct {
	g.Meta             `path:"/api/product/item/add" method:"POST" tags:"商品SKU"`
	ProductId          uint64  `json:"productId" v:"required#产品ID不能为空"`
	ItemName           string  `json:"itemName"`
	ItemNumber         string  `json:"itemNumber"`
	ItemBarcode        string  `json:"itemBarcode"`
	ItemCostPrice      float64 `json:"itemCostPrice"`
	ItemUnitPrice      float64 `json:"itemUnitPrice"`
	ItemMarketPrice    float64 `json:"itemMarketPrice"`
	ItemUnitPoints     float64 `json:"itemUnitPoints"`
	ItemQuantity       uint    `json:"itemQuantity"`
	ItemQuantityFrozen uint    `json:"itemQuantityFrozen"`
	ItemWarnQuantity   uint    `json:"itemWarnQuantity"`
	ColorId            int64   `json:"colorId"`
	ItemIsDefault      bool    `json:"itemIsDefault"`
	ItemEnable         uint    `json:"itemEnable" d:"1001"`
	ItemWeight         float64 `json:"itemWeight"`
	ItemVolume         float64 `json:"itemVolume"`
	ItemFxCommission   float64 `json:"itemFxCommission"`
	ItemRebate         float64 `json:"itemRebate"`
	CategoryId         uint    `json:"categoryId"`
	StoreId            uint    `json:"storeId"`
}

type ProductItemAddRes struct {
	ItemId uint64 `json:"itemId"`
}

type ProductItemEditReq struct {
	g.Meta             `path:"/api/product/item/edit" method:"POST" tags:"商品SKU"`
	ItemId             uint64  `json:"itemId" v:"required#SKU ID不能为空"`
	ItemName           string  `json:"itemName"`
	ItemNumber         string  `json:"itemNumber"`
	ItemBarcode        string  `json:"itemBarcode"`
	ItemCostPrice      float64 `json:"itemCostPrice"`
	ItemUnitPrice      float64 `json:"itemUnitPrice"`
	ItemMarketPrice    float64 `json:"itemMarketPrice"`
	ItemUnitPoints     float64 `json:"itemUnitPoints"`
	ItemQuantity       uint    `json:"itemQuantity"`
	ItemQuantityFrozen uint    `json:"itemQuantityFrozen"`
	ItemWarnQuantity   uint    `json:"itemWarnQuantity"`
	ColorId            int64   `json:"colorId"`
	ItemIsDefault      bool    `json:"itemIsDefault"`
	ItemEnable         uint    `json:"itemEnable"`
	ItemWeight         float64 `json:"itemWeight"`
	ItemVolume         float64 `json:"itemVolume"`
	CategoryId         uint    `json:"categoryId"`
	StoreId            uint    `json:"storeId"`
}

type ProductItemEditRes struct {
	ItemId uint64 `json:"itemId"`
}

type ProductItemRemoveReq struct {
	g.Meta `path:"/api/product/item/remove" method:"POST" tags:"商品SKU"`
	ItemId uint64 `json:"itemId" v:"required#SKU ID不能为空"`
}

type ProductItemRemoveRes struct{}
