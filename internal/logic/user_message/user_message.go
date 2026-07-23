package user_message

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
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

type sUserMessage struct{}

func init() {
	service.RegisterUserMessage(&sUserMessage{})
}

// List 获取用户消息列表（分页）
func (s *sUserMessage) List(ctx context.Context, req *api.UserMessageListReq) (res *api.UserMessageListRes, err error) {
	m := dao.UserMessage.Ctx(ctx).Where("user_id", getUserId(ctx))
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.UserMessageItem
	err = m.Page(req.Page, req.Size).OrderDesc("message_time").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserMessageListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Read 标记消息已读
func (s *sUserMessage) Read(ctx context.Context, req *api.UserMessageReadReq) (res *api.UserMessageReadRes, err error) {
	result, err := dao.UserMessage.Ctx(ctx).Where("message_id", req.MessageId).Data("message_is_read", 1).Update()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("消息不存在")
	}
	return &api.UserMessageReadRes{}, nil
}

// Remove 删除消息
func (s *sUserMessage) Remove(ctx context.Context, req *api.UserMessageRemoveReq) (res *api.UserMessageRemoveRes, err error) {
	result, err := dao.UserMessage.Ctx(ctx).Where("message_id", req.MessageId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("消息不存在或已删除")
	}
	return &api.UserMessageRemoveRes{}, nil
}
