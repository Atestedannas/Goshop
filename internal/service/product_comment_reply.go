package service

import (
	"context"
	"goshop/api"
)

type IProductCommentReply interface {
	List(ctx context.Context, req *api.ProductCommentReplyListReq) (res *api.ProductCommentReplyListRes, err error)
	Add(ctx context.Context, req *api.ProductCommentReplyAddReq) (res *api.ProductCommentReplyAddRes, err error)
	Edit(ctx context.Context, req *api.ProductCommentReplyEditReq) (res *api.ProductCommentReplyEditRes, err error)
	Remove(ctx context.Context, req *api.ProductCommentReplyRemoveReq) (res *api.ProductCommentReplyRemoveRes, err error)
}

var localProductCommentReply IProductCommentReply

func ProductCommentReply() IProductCommentReply {
	if localProductCommentReply == nil {
		panic("implement not found for IProductCommentReply")
	}
	return localProductCommentReply
}

func RegisterProductCommentReply(i IProductCommentReply) {
	localProductCommentReply = i
}
