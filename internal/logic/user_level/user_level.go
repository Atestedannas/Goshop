package user_level

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sUserLevel struct{}

func init() {
	service.RegisterUserLevel(&sUserLevel{})
}

// List 分页列出会员等级
func (s *sUserLevel) List(ctx context.Context, req *api.UserLevelListReq) (res *api.UserLevelListRes, err error) {
	m := dao.UserLevel.Ctx(ctx)
	if req.UserLevelName != "" {
		m = m.WhereLike("user_level_name", "%"+req.UserLevelName+"%")
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.UserLevelItem
	err = m.Page(req.Page, req.Size).OrderAsc("user_level_id").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserLevelListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Add 新增会员等级
func (s *sUserLevel) Add(ctx context.Context, req *api.UserLevelAddReq) (res *api.UserLevelAddRes, err error) {
	count, err := dao.UserLevel.Ctx(ctx).Where("user_level_name", req.UserLevelName).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("等级名称已存在")
	}
	result, err := dao.UserLevel.Ctx(ctx).Data(do.UserLevel{
		UserLevelName:      req.UserLevelName,
		UserLevelExp:       req.UserLevelExp,
		UserLevelSpend:     req.UserLevelSpend,
		UserLevelLogo:      req.UserLevelLogo,
		UserLevelRate:      req.UserLevelRate,
		UserLevelIsBuildin: req.UserLevelIsBuildin,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.UserLevelAddRes{UserLevelId: uint(id)}, nil
}

// Edit 编辑会员等级
func (s *sUserLevel) Edit(ctx context.Context, req *api.UserLevelEditReq) (res *api.UserLevelEditRes, err error) {
	_, err = dao.UserLevel.Ctx(ctx).Where("user_level_id", req.UserLevelId).Data(do.UserLevel{
		UserLevelName:      req.UserLevelName,
		UserLevelExp:       req.UserLevelExp,
		UserLevelSpend:     req.UserLevelSpend,
		UserLevelLogo:      req.UserLevelLogo,
		UserLevelRate:      req.UserLevelRate,
		UserLevelIsBuildin: req.UserLevelIsBuildin,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.UserLevelEditRes{}, nil
}

// Remove 删除会员等级
func (s *sUserLevel) Remove(ctx context.Context, req *api.UserLevelRemoveReq) (res *api.UserLevelRemoveRes, err error) {
	result, err := dao.UserLevel.Ctx(ctx).Where("user_level_id", req.UserLevelId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("等级不存在或已删除")
	}
	return &api.UserLevelRemoveRes{}, nil
}
