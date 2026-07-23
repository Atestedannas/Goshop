package service

import (
	"context"
	"goshop/api"
)

type IProductComment interface {
	List(ctx context.Context, req *api.ProductCommentListReq) (res *api.ProductCommentListRes, err error)
	Add(ctx context.Context, req *api.ProductCommentAddReq) (res *api.ProductCommentAddRes, err error)
	Edit(ctx context.Context, req *api.ProductCommentEditReq) (res *api.ProductCommentEditRes, err error)
	Remove(ctx context.Context, req *api.ProductCommentRemoveReq) (res *api.ProductCommentRemoveRes, err error)
}

var localProductComment IProductComment

func ProductComment() IProductComment {
	if localProductComment == nil {
		panic("implement not found for IProductComment")
	}
	return localProductComment
}

func RegisterProductComment(i IProductComment) {
	localProductComment = i
}
