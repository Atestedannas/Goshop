package user_admin

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// getUserId 从 Context 中获取当前登录用户 ID
func getUserId(ctx context.Context) uint {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return 0
	}
	return r.GetCtxVar("userId").Uint()
}

type sUserAdmin struct{}

func init() {
	service.RegisterUserAdmin(&sUserAdmin{})
}

// List 分页列出管理员列表
func (s *sUserAdmin) List(ctx context.Context, req *api.UserAdminListReq) (res *api.UserAdminListRes, err error) {
	m := dao.UserAdmin.Ctx(ctx)
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.UserAdminItem
	err = m.Page(req.Page, req.Size).OrderDesc("user_admin_ctime").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserAdminListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Add 新增管理员
func (s *sUserAdmin) Add(ctx context.Context, req *api.UserAdminAddReq) (res *api.UserAdminAddRes, err error) {
	count, err := dao.UserAdmin.Ctx(ctx).Where("user_id", getUserId(ctx)).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("该用户已是管理员")
	}
	_, err = dao.UserAdmin.Ctx(ctx).Data(map[string]interface{}{
		"user_id":            getUserId(ctx),
		"user_role_id":       req.UserRoleId,
		"user_admin_ctime":   gtime.Now(),
		"user_is_superadmin": req.UserIsSuperadmin,
		"role_id":            req.RoleId,
		"chain_id":           req.ChainId,
		"store_id":           req.StoreId,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &api.UserAdminAddRes{}, nil
}

// Edit 编辑管理员
func (s *sUserAdmin) Edit(ctx context.Context, req *api.UserAdminEditReq) (res *api.UserAdminEditRes, err error) {
	_, err = dao.UserAdmin.Ctx(ctx).Where("user_id", getUserId(ctx)).Data(map[string]interface{}{
		"user_role_id":       req.UserRoleId,
		"user_admin_utime":   gtime.Now(),
		"user_is_superadmin": req.UserIsSuperadmin,
		"role_id":            req.RoleId,
		"chain_id":           req.ChainId,
		"store_id":           req.StoreId,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.UserAdminEditRes{}, nil
}

// Remove 删除管理员
func (s *sUserAdmin) Remove(ctx context.Context, req *api.UserAdminRemoveReq) (res *api.UserAdminRemoveRes, err error) {
	_, err = dao.UserAdmin.Ctx(ctx).Where("user_id", getUserId(ctx)).Delete()
	if err != nil {
		return nil, err
	}
	return &api.UserAdminRemoveRes{}, nil
}
