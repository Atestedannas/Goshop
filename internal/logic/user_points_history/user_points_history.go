package user_points_history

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

type sUserPointsHistory struct{}

func init() {
	service.RegisterUserPointsHistory(&sUserPointsHistory{})
}

// List 查询指定用户的积分历史（分页）
func (s *sUserPointsHistory) List(ctx context.Context, req *api.UserPointsHistoryListReq) (res *api.UserPointsHistoryListRes, err error) {
	m := dao.UserPointsHistory.Ctx(ctx).Where("user_id", getUserId(ctx))
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var records []api.UserPointsHistoryItem
	err = m.Page(req.Page, req.Size).OrderDesc("points_log_time").ScanAndCount(&records, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserPointsHistoryListRes{
		Items: records,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}
