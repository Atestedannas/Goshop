package user_login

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

type sUserLogin struct{}

func init() {
	service.RegisterUserLogin(&sUserLogin{})
}

// List 分页列出所有用户登录信息
func (s *sUserLogin) List(ctx context.Context, req *api.UserLoginListReq) (res *api.UserLoginListRes, err error) {
	m := dao.UserLogin.Ctx(ctx)
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.UserLoginItem
	err = m.Page(req.Page, req.Size).OrderDesc("user_id").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserLoginListRes{
		Items: items,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}

// Get 获取指定用户的登录信息
func (s *sUserLogin) Get(ctx context.Context, req *api.UserLoginGetReq) (res *api.UserLoginGetRes, err error) {
	var item api.UserLoginItem
	err = dao.UserLogin.Ctx(ctx).Where("user_id", getUserId(ctx)).Scan(&item)
	if err != nil {
		return nil, err
	}
	if item.UserId == 0 {
		return nil, gerror.New("未找到该用户的登录信息")
	}
	return &api.UserLoginGetRes{UserLoginItem: item}, nil
}
