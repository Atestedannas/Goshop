package api

import "github.com/gogf/gf/v2/frame/g"

// ProductComment 商品评论 API
type ProductComment struct {
	ListReq   ProductCommentListReq
	ListRes   ProductCommentListRes
	AddReq    ProductCommentAddReq
	AddRes    ProductCommentAddRes
	EditReq   ProductCommentEditReq
	EditRes   ProductCommentEditRes
	RemoveReq ProductCommentRemoveReq
	RemoveRes ProductCommentRemoveRes
}

type ProductCommentListReq struct {
	g.Meta    `path:"/api/product/comment/list" method:"GET" tags:"商品评论"`
	ProductId uint64 `json:"productId"`
	ItemId    uint64 `json:"itemId"`
	StoreId   uint   `json:"storeId"`
	UserId    uint   `json:"userId"`
	Page      int    `json:"page" d:"1"`
	Size      int    `json:"size" d:"20"`
}

type ProductCommentListRes struct {
	Items []ProductCommentItem `json:"items"`
	Total int                  `json:"total"`
	Page  int                  `json:"page"`
	Size  int                  `json:"size"`
}

type ProductCommentItem struct {
	CommentId          uint64  `json:"commentId"`
	OrderId            string  `json:"orderId"`
	ProductId          uint64  `json:"productId"`
	ItemId             uint64  `json:"itemId"`
	ItemName           string  `json:"itemName"`
	StoreId            uint    `json:"storeId"`
	StoreName          string  `json:"storeName"`
	UserId             uint    `json:"userId"`
	UserName           string  `json:"userName"`
	CommentPoints      float64 `json:"commentPoints"`
	CommentScores      uint    `json:"commentScores"`
	CommentContent     string  `json:"commentContent"`
	CommentImage       string  `json:"commentImage"`
	CommentHelpful     uint    `json:"commentHelpful"`
	CommentNohelpful   uint    `json:"commentNohelpful"`
	CommentTime        string  `json:"commentTime"`
	CommentIsAnonymous bool    `json:"commentIsAnonymous"`
	CommentEnable      bool    `json:"commentEnable"`
}

type ProductCommentAddReq struct {
	g.Meta             `path:"/api/product/comment/add" method:"POST" tags:"商品评论"`
	OrderId            string  `json:"orderId"`
	ProductId          uint64  `json:"productId"`
	ItemId             uint64  `json:"itemId"`
	ItemName           string  `json:"itemName"`
	StoreId            uint    `json:"storeId"`
	StoreName          string  `json:"storeName"`
	UserId             uint    `json:"userId"`
	UserName           string  `json:"userName"`
	CommentPoints      float64 `json:"commentPoints"`
	CommentScores      uint    `json:"commentScores"`
	CommentContent     string  `json:"commentContent"`
	CommentImage       string  `json:"commentImage"`
	CommentIsAnonymous bool    `json:"commentIsAnonymous"`
	CommentEnable      bool    `json:"commentEnable"`
}

type ProductCommentAddRes struct {
	CommentId uint64 `json:"commentId"`
}

type ProductCommentEditReq struct {
	g.Meta             `path:"/api/product/comment/edit" method:"POST" tags:"商品评论"`
	CommentId          uint64 `json:"commentId" v:"required#评论ID不能为空"`
	CommentContent     string `json:"commentContent"`
	CommentScores      uint   `json:"commentScores"`
	CommentImage       string `json:"commentImage"`
	CommentIsAnonymous bool   `json:"commentIsAnonymous"`
	CommentEnable      bool   `json:"commentEnable"`
}

type ProductCommentEditRes struct{}

type ProductCommentRemoveReq struct {
	g.Meta    `path:"/api/product/comment/remove" method:"POST" tags:"商品评论"`
	CommentId uint64 `json:"commentId" v:"required#评论ID不能为空"`
}

type ProductCommentRemoveRes struct{}
