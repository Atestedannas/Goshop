package user_bind_connect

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

type sUserBindConnect struct{}

func init() {
	service.RegisterUserBindConnect(&sUserBindConnect{})
}

// List 查询指定用户的绑定列表（分页）
func (s *sUserBindConnect) List(ctx context.Context, req *api.UserBindConnectListReq) (res *api.UserBindConnectListRes, err error) {
	m := dao.UserBindConnect.Ctx(ctx).Where("user_id", getUserId(ctx))
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.UserBindConnectItem
	err = m.Page(req.Page, req.Size).OrderDesc("bind_time").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserBindConnectListRes{
		Items: items,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}

// Remove 删除绑定
func (s *sUserBindConnect) Remove(ctx context.Context, req *api.UserBindConnectRemoveReq) (res *api.UserBindConnectRemoveRes, err error) {
	result, err := dao.UserBindConnect.Ctx(ctx).Where("bind_id", req.BindId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("绑定记录不存在或已删除")
	}
	return &api.UserBindConnectRemoveRes{}, nil
}
