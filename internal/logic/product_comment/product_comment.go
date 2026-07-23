package product_comment

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// getUserId 从 Context 中获取当前登录用户 ID
func getUserId(ctx context.Context) uint {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return 0
	}
	return r.GetCtxVar("userId").Uint()
}

type sProductComment struct{}

func init() {
	service.RegisterProductComment(&sProductComment{})
}

func (s *sProductComment) List(ctx context.Context, req *api.ProductCommentListReq) (res *api.ProductCommentListRes, err error) {
	m := dao.ProductComment.Ctx(ctx)
	if req.ProductId > 0 {
		m = m.Where("product_id", req.ProductId)
	}
	if req.ItemId > 0 {
		m = m.Where("item_id", req.ItemId)
	}
	if req.StoreId > 0 {
		m = m.Where("store_id", req.StoreId)
	}
	if req.UserId > 0 {
		m = m.Where("user_id", getUserId(ctx))
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductCommentItem
	err = m.Page(req.Page, req.Size).Order("comment_id DESC").Scan(&items)
	if err != nil {
		return nil, err
	}
	return &api.ProductCommentListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductComment) Add(ctx context.Context, req *api.ProductCommentAddReq) (res *api.ProductCommentAddRes, err error) {
	result, err := dao.ProductComment.Ctx(ctx).Data(do.ProductComment{
		OrderId:            req.OrderId,
		ProductId:          req.ProductId,
		ItemId:             req.ItemId,
		ItemName:           req.ItemName,
		StoreId:            req.StoreId,
		StoreName:          req.StoreName,
		UserId:             getUserId(ctx),
		UserName:           req.UserName,
		CommentPoints:      req.CommentPoints,
		CommentScores:      req.CommentScores,
		CommentContent:     req.CommentContent,
		CommentImage:       req.CommentImage,
		CommentIsAnonymous: req.CommentIsAnonymous,
		CommentEnable:      req.CommentEnable,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.ProductCommentAddRes{CommentId: uint64(id)}, nil
}

func (s *sProductComment) Edit(ctx context.Context, req *api.ProductCommentEditReq) (res *api.ProductCommentEditRes, err error) {
	_, err = dao.ProductComment.Ctx(ctx).Where("comment_id", req.CommentId).Data(do.ProductComment{
		CommentContent:     req.CommentContent,
		CommentScores:      req.CommentScores,
		CommentImage:       req.CommentImage,
		CommentIsAnonymous: req.CommentIsAnonymous,
		CommentEnable:      req.CommentEnable,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductCommentEditRes{}, nil
}

func (s *sProductComment) Remove(ctx context.Context, req *api.ProductCommentRemoveReq) (res *api.ProductCommentRemoveRes, err error) {
	result, err := dao.ProductComment.Ctx(ctx).Where("comment_id", req.CommentId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("评论不存在或已删除")
	}
	return &api.ProductCommentRemoveRes{}, nil
}
