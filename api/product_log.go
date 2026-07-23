package api

import "github.com/gogf/gf/v2/frame/g"

// ProductLog 商品日志 API
type ProductLog struct {
	ListReq   ProductLogListReq
	ListRes   ProductLogListRes
	AddReq    ProductLogAddReq
	AddRes    ProductLogAddRes
	EditReq   ProductLogEditReq
	EditRes   ProductLogEditRes
	RemoveReq ProductLogRemoveReq
	RemoveRes ProductLogRemoveRes
}

type ProductLogListReq struct {
	g.Meta    `path:"/api/product/log/list" method:"GET" tags:"商品日志"`
	ProductId uint64 `json:"productId"`
	Page      int    `json:"page" d:"1"`
	Size      int    `json:"size" d:"20"`
}

type ProductLogListRes struct {
	Items []ProductLogItem `json:"items"`
	Total int              `json:"total"`
	Page  int              `json:"page"`
	Size  int              `json:"size"`
}

type ProductLogItem struct {
	LogId             uint64 `json:"logId"`
	ProductId         uint64 `json:"productId"`
	ProductStateId    uint   `json:"productStateId"`
	ProductStatePreId uint   `json:"productStatePreId"`
	ProductRemark     string `json:"productRemark"`
	OperateUserId     uint   `json:"operateUserId"`
	CreateTime        string `json:"createTime"`
}

type ProductLogAddReq struct {
	g.Meta            `path:"/api/product/log/add" method:"POST" tags:"商品日志"`
	ProductId         uint64 `json:"productId"`
	ProductStateId    uint   `json:"productStateId"`
	ProductStatePreId uint   `json:"productStatePreId"`
	ProductRemark     string `json:"productRemark"`
	OperateUserId     uint   `json:"operateUserId"`
}

type ProductLogAddRes struct{}

type ProductLogEditReq struct {
	g.Meta            `path:"/api/product/log/edit" method:"POST" tags:"商品日志"`
	LogId             uint64 `json:"logId" v:"required#日志ID不能为空"`
	ProductStateId    uint   `json:"productStateId"`
	ProductStatePreId uint   `json:"productStatePreId"`
	ProductRemark     string `json:"productRemark"`
	OperateUserId     uint   `json:"operateUserId"`
}

type ProductLogEditRes struct{}

type ProductLogRemoveReq struct {
	g.Meta `path:"/api/product/log/remove" method:"POST" tags:"商品日志"`
	LogId  uint64 `json:"logId" v:"required#日志ID不能为空"`
}

type ProductLogRemoveRes struct{}
