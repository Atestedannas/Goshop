package order_comment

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

type sOrderComment struct{}

func init() {
	service.RegisterOrderComment(&sOrderComment{})
}

// List 订单评价列表
func (s *sOrderComment) List(ctx context.Context, req *api.OrderCommentListReq) (res *api.OrderCommentListRes, err error) {
	m := dao.OrderComment.Ctx(ctx)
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
	var items []api.OrderCommentItem
	err = m.Page(req.Page, req.Size).OrderDesc("comment_time").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.OrderCommentListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Add 新增订单评价
func (s *sOrderComment) Add(ctx context.Context, req *api.OrderCommentAddReq) (res *api.OrderCommentAddRes, err error) {
	count, err := dao.OrderComment.Ctx(ctx).Where("order_id", req.OrderId).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("该订单评价已存在")
	}
	_, err = dao.OrderComment.Ctx(ctx).Data(do.OrderComment{
		OrderId:                    req.OrderId,
		StoreId:                    req.StoreId,
		StoreName:                  req.StoreName,
		UserId:                     getUserId(ctx),
		UserName:                   req.UserName,
		CommentPoints:              req.CommentPoints,
		CommentScores:              req.CommentScores,
		CommentContent:             req.CommentContent,
		CommentImage:               req.CommentImage,
		CommentHelpful:             req.CommentHelpful,
		CommentNohelpful:           req.CommentNohelpful,
		CommentIsAnonymous:         req.CommentIsAnonymous,
		CommentEnable:              req.CommentEnable,
		CommentStoreDescCredit:     req.CommentStoreDescCredit,
		CommentStoreServiceCredit:  req.CommentStoreServiceCredit,
		CommentStoreDeliveryCredit: req.CommentStoreDeliveryCredit,
		SubsiteId:                  req.SubsiteId,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &api.OrderCommentAddRes{OrderId: req.OrderId}, nil
}

// Edit 编辑订单评价
func (s *sOrderComment) Edit(ctx context.Context, req *api.OrderCommentEditReq) (res *api.OrderCommentEditRes, err error) {
	_, err = dao.OrderComment.Ctx(ctx).Where("order_id", req.OrderId).Data(do.OrderComment{
		StoreId:                    req.StoreId,
		StoreName:                  req.StoreName,
		UserId:                     getUserId(ctx),
		UserName:                   req.UserName,
		CommentPoints:              req.CommentPoints,
		CommentScores:              req.CommentScores,
		CommentContent:             req.CommentContent,
		CommentImage:               req.CommentImage,
		CommentHelpful:             req.CommentHelpful,
		CommentNohelpful:           req.CommentNohelpful,
		CommentIsAnonymous:         req.CommentIsAnonymous,
		CommentEnable:              req.CommentEnable,
		CommentStoreDescCredit:     req.CommentStoreDescCredit,
		CommentStoreServiceCredit:  req.CommentStoreServiceCredit,
		CommentStoreDeliveryCredit: req.CommentStoreDeliveryCredit,
		SubsiteId:                  req.SubsiteId,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.OrderCommentEditRes{OrderId: req.OrderId}, nil
}

// Remove 删除订单评价
func (s *sOrderComment) Remove(ctx context.Context, req *api.OrderCommentRemoveReq) (res *api.OrderCommentRemoveRes, err error) {
	result, err := dao.OrderComment.Ctx(ctx).Where("order_id", req.OrderId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("订单评价不存在或已删除")
	}
	return &api.OrderCommentRemoveRes{}, nil
}
