package user_exp_history

import (
	"context"

	"goshop/internal/dao"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/frame/g"
	"goshop/api"
)

// getUserId 从 Context 中获取当前登录用户 ID
func getUserId(ctx context.Context) uint {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return 0
	}
	return r.GetCtxVar("userId").Uint()
}

type sUserExpHistory struct{}

func init() {
	service.RegisterUserExpHistory(&sUserExpHistory{})
}

// List 查询指定用户的经验历史（分页）
func (s *sUserExpHistory) List(ctx context.Context, req *api.UserExpHistoryListReq) (res *api.UserExpHistoryListRes, err error) {
	m := dao.UserExpHistory.Ctx(ctx).Where("user_id", getUserId(ctx))
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var records []api.UserExpHistoryItem
	err = m.Page(req.Page, req.Size).OrderDesc("exp_log_time").ScanAndCount(&records, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserExpHistoryListRes{
		Items: records,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}
