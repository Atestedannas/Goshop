package user_login_history

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/service"
)

// getUserId 从 Context 中获取当前登录用户 ID
func getUserId(ctx context.Context) uint {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return 0
	}
	return r.GetCtxVar("userId").Uint()
}

type sUserLoginHistory struct{}

func init() {
	service.RegisterUserLoginHistory(&sUserLoginHistory{})
}

// List 分页查询指定用户的登录历史记录
func (s *sUserLoginHistory) List(ctx context.Context, req *api.UserLoginHistoryListReq) (res *api.UserLoginHistoryListRes, err error) {
	m := dao.UserLoginHistory.Ctx(ctx).Where("user_id", getUserId(ctx))
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.UserLoginHistoryItem
	err = m.Page(req.Page, req.Size).OrderDesc("user_login_history_id").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserLoginHistoryListRes{
		Items: items,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}
