package api

import "github.com/gogf/gf/v2/frame/g"

// OrderComment 订单评价
type OrderComment struct {
	ListReq   OrderCommentListReq
	ListRes   OrderCommentListRes
	AddReq    OrderCommentAddReq
	AddRes    OrderCommentAddRes
	EditReq   OrderCommentEditReq
	EditRes   OrderCommentEditRes
	RemoveReq OrderCommentRemoveReq
	RemoveRes OrderCommentRemoveRes
}

type OrderCommentListReq struct {
	g.Meta  `path:"/api/order/comment/list" method:"GET" tags:"订单评价"`
	StoreId uint `json:"storeId"` // 店铺编号
	UserId  uint `json:"userId"`  // 买家编号
	Page    int  `json:"page" d:"1"`
	Size    int  `json:"size" d:"20"`
}

type OrderCommentListRes struct {
	Items []OrderCommentItem `json:"items"`
	Total int                `json:"total"`
	Page  int                `json:"page"`
	Size  int                `json:"size"`
}

type OrderCommentItem struct {
	OrderId                    string  `json:"orderId"`
	StoreId                    uint    `json:"storeId"`
	StoreName                  string  `json:"storeName"`
	UserId                     uint    `json:"userId"`
	UserName                   string  `json:"userName"`
	CommentPoints              float64 `json:"commentPoints"`
	CommentScores              uint    `json:"commentScores"`
	CommentContent             string  `json:"commentContent"`
	CommentImage               string  `json:"commentImage"`
	CommentHelpful             uint    `json:"commentHelpful"`
	CommentNohelpful           uint    `json:"commentNohelpful"`
	CommentTime                string  `json:"commentTime"`
	CommentIsAnonymous         bool    `json:"commentIsAnonymous"`
	CommentEnable              bool    `json:"commentEnable"`
	CommentStoreDescCredit     uint    `json:"commentStoreDescCredit"`
	CommentStoreServiceCredit  uint    `json:"commentStoreServiceCredit"`
	CommentStoreDeliveryCredit uint    `json:"commentStoreDeliveryCredit"`
	SubsiteId                  uint    `json:"subsiteId"`
}

type OrderCommentAddReq struct {
	g.Meta                     `path:"/api/order/comment/add" method:"POST" tags:"订单评价"`
	OrderId                    string  `json:"orderId" v:"required#订单编号不能为空"`
	StoreId                    uint    `json:"storeId"`
	StoreName                  string  `json:"storeName"`
	UserId                     uint    `json:"userId"`
	UserName                   string  `json:"userName"`
	CommentPoints              float64 `json:"commentPoints"`
	CommentScores              uint    `json:"commentScores"`
	CommentContent             string  `json:"commentContent"`
	CommentImage               string  `json:"commentImage"`
	CommentHelpful             uint    `json:"commentHelpful"`
	CommentNohelpful           uint    `json:"commentNohelpful"`
	CommentIsAnonymous         bool    `json:"commentIsAnonymous"`
	CommentEnable              bool    `json:"commentEnable"`
	CommentStoreDescCredit     uint    `json:"commentStoreDescCredit"`
	CommentStoreServiceCredit  uint    `json:"commentStoreServiceCredit"`
	CommentStoreDeliveryCredit uint    `json:"commentStoreDeliveryCredit"`
	SubsiteId                  uint    `json:"subsiteId"`
}

type OrderCommentAddRes struct {
	OrderId string `json:"orderId"`
}

type OrderCommentEditReq struct {
	g.Meta                     `path:"/api/order/comment/edit" method:"POST" tags:"订单评价"`
	OrderId                    string  `json:"orderId" v:"required#订单编号不能为空"`
	StoreId                    uint    `json:"storeId"`
	StoreName                  string  `json:"storeName"`
	UserId                     uint    `json:"userId"`
	UserName                   string  `json:"userName"`
	CommentPoints              float64 `json:"commentPoints"`
	CommentScores              uint    `json:"commentScores"`
	CommentContent             string  `json:"commentContent"`
	CommentImage               string  `json:"commentImage"`
	CommentHelpful             uint    `json:"commentHelpful"`
	CommentNohelpful           uint    `json:"commentNohelpful"`
	CommentIsAnonymous         bool    `json:"commentIsAnonymous"`
	CommentEnable              bool    `json:"commentEnable"`
	CommentStoreDescCredit     uint    `json:"commentStoreDescCredit"`
	CommentStoreServiceCredit  uint    `json:"commentStoreServiceCredit"`
	CommentStoreDeliveryCredit uint    `json:"commentStoreDeliveryCredit"`
	SubsiteId                  uint    `json:"subsiteId"`
}

type OrderCommentEditRes struct {
	OrderId string `json:"orderId"`
}

type OrderCommentRemoveReq struct {
	g.Meta  `path:"/api/order/comment/remove" method:"POST" tags:"订单评价"`
	OrderId string `json:"orderId" v:"required#订单编号不能为空"`
}

type OrderCommentRemoveRes struct{}
