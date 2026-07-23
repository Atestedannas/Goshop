package product_comment_reply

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

type sProductCommentReply struct{}

func init() {
	service.RegisterProductCommentReply(&sProductCommentReply{})
}

func (s *sProductCommentReply) List(ctx context.Context, req *api.ProductCommentReplyListReq) (res *api.ProductCommentReplyListRes, err error) {
	m := dao.ProductCommentReply.Ctx(ctx)
	if req.CommentId > 0 {
		m = m.Where("comment_id", req.CommentId)
	}
	if req.UserId > 0 {
		m = m.Where("user_id", getUserId(ctx))
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductCommentReplyItem
	err = m.Page(req.Page, req.Size).Order("comment_reply_id ASC").Scan(&items)
	if err != nil {
		return nil, err
	}
	return &api.ProductCommentReplyListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductCommentReply) Add(ctx context.Context, req *api.ProductCommentReplyAddReq) (res *api.ProductCommentReplyAddRes, err error) {
	result, err := dao.ProductCommentReply.Ctx(ctx).Data(do.ProductCommentReply{
		CommentId:           req.CommentId,
		UserId:              getUserId(ctx),
		UserName:            req.UserName,
		UserIdTo:            req.UserIdTo,
		UserNameTo:          req.UserNameTo,
		CommentReplyContent: req.CommentReplyContent,
		CommentReplyEnable:  req.CommentReplyEnable,
		CommentReplyIsadmin: req.CommentReplyIsadmin,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.ProductCommentReplyAddRes{CommentReplyId: uint64(id)}, nil
}

func (s *sProductCommentReply) Edit(ctx context.Context, req *api.ProductCommentReplyEditReq) (res *api.ProductCommentReplyEditRes, err error) {
	_, err = dao.ProductCommentReply.Ctx(ctx).Where("comment_reply_id", req.CommentReplyId).Data(do.ProductCommentReply{
		CommentReplyContent: req.CommentReplyContent,
		CommentReplyEnable:  req.CommentReplyEnable,
		CommentReplyIsadmin: req.CommentReplyIsadmin,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductCommentReplyEditRes{}, nil
}

func (s *sProductCommentReply) Remove(ctx context.Context, req *api.ProductCommentReplyRemoveReq) (res *api.ProductCommentReplyRemoveRes, err error) {
	result, err := dao.ProductCommentReply.Ctx(ctx).Where("comment_reply_id", req.CommentReplyId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("回复不存在或已删除")
	}
	return &api.ProductCommentReplyRemoveRes{}, nil
}
