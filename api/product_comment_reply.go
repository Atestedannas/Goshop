package api

import "github.com/gogf/gf/v2/frame/g"

// ProductCommentReply 评论回复 API
type ProductCommentReply struct {
	ListReq   ProductCommentReplyListReq
	ListRes   ProductCommentReplyListRes
	AddReq    ProductCommentReplyAddReq
	AddRes    ProductCommentReplyAddRes
	EditReq   ProductCommentReplyEditReq
	EditRes   ProductCommentReplyEditRes
	RemoveReq ProductCommentReplyRemoveReq
	RemoveRes ProductCommentReplyRemoveRes
}

type ProductCommentReplyListReq struct {
	g.Meta    `path:"/api/product/comment/reply/list" method:"GET" tags:"评论回复"`
	CommentId uint64 `json:"commentId"`
	UserId    uint   `json:"userId"`
	Page      int    `json:"page" d:"1"`
	Size      int    `json:"size" d:"20"`
}

type ProductCommentReplyListRes struct {
	Items []ProductCommentReplyItem `json:"items"`
	Total int                       `json:"total"`
	Page  int                       `json:"page"`
	Size  int                       `json:"size"`
}

type ProductCommentReplyItem struct {
	CommentReplyId      uint64 `json:"commentReplyId"`
	CommentId           uint64 `json:"commentId"`
	UserId              uint   `json:"userId"`
	UserName            string `json:"userName"`
	UserIdTo            uint   `json:"userIdTo"`
	UserNameTo          string `json:"userNameTo"`
	CommentReplyContent string `json:"commentReplyContent"`
	CommentReplyTime    string `json:"commentReplyTime"`
	CommentReplyEnable  uint   `json:"commentReplyEnable"`
	CommentReplyIsadmin uint   `json:"commentReplyIsadmin"`
}

type ProductCommentReplyAddReq struct {
	g.Meta              `path:"/api/product/comment/reply/add" method:"POST" tags:"评论回复"`
	CommentId           uint64 `json:"commentId"`
	UserId              uint   `json:"userId"`
	UserName            string `json:"userName"`
	UserIdTo            uint   `json:"userIdTo"`
	UserNameTo          string `json:"userNameTo"`
	CommentReplyContent string `json:"commentReplyContent"`
	CommentReplyEnable  uint   `json:"commentReplyEnable"`
	CommentReplyIsadmin uint   `json:"commentReplyIsadmin"`
}

type ProductCommentReplyAddRes struct {
	CommentReplyId uint64 `json:"commentReplyId"`
}

type ProductCommentReplyEditReq struct {
	g.Meta              `path:"/api/product/comment/reply/edit" method:"POST" tags:"评论回复"`
	CommentReplyId      uint64 `json:"commentReplyId" v:"required#回复ID不能为空"`
	CommentReplyContent string `json:"commentReplyContent"`
	CommentReplyEnable  uint   `json:"commentReplyEnable"`
	CommentReplyIsadmin uint   `json:"commentReplyIsadmin"`
}

type ProductCommentReplyEditRes struct{}

type ProductCommentReplyRemoveReq struct {
	g.Meta         `path:"/api/product/comment/reply/remove" method:"POST" tags:"评论回复"`
	CommentReplyId uint64 `json:"commentReplyId" v:"required#回复ID不能为空"`
}

type ProductCommentReplyRemoveRes struct{}
