package user_tag_group

import (
	"context"

	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"goshop/api"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
)

type sUserTagGroup struct{}

func init() {
	service.RegisterUserTagGroup(&sUserTagGroup{})
}

// List 列出所有分组（分页）
func (s *sUserTagGroup) List(ctx context.Context, req *api.UserTagGroupListReq) (res *api.UserTagGroupListRes, err error) {
	m := dao.UserTagGroup.Ctx(ctx)
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var records []api.UserTagGroupItem
	err = m.Page(req.Page, req.Size).OrderAsc("tag_group_sort").ScanAndCount(&records, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserTagGroupListRes{
		Items: records,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}

// Add 新增分组
func (s *sUserTagGroup) Add(ctx context.Context, req *api.UserTagGroupAddReq) (res *api.UserTagGroupAddRes, err error) {
	result, err := dao.UserTagGroup.Ctx(ctx).Data(do.UserTagGroup{
		TagGroupName: req.TagGroupName,
		TagGroupSort: req.TagGroupSort,
		CreateTime:   gtime.Now(),
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.UserTagGroupAddRes{TagGroupId: uint(id)}, nil
}

// Edit 编辑分组
func (s *sUserTagGroup) Edit(ctx context.Context, req *api.UserTagGroupEditReq) (res *api.UserTagGroupEditRes, err error) {
	_, err = dao.UserTagGroup.Ctx(ctx).Where("tag_group_id", req.TagGroupId).Data(do.UserTagGroup{
		TagGroupName:   req.TagGroupName,
		TagGroupSort:   req.TagGroupSort,
		TagGroupEnable: req.TagGroupEnable,
		UpdateTime:     gtime.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.UserTagGroupEditRes{}, nil
}

// Remove 删除分组
func (s *sUserTagGroup) Remove(ctx context.Context, req *api.UserTagGroupRemoveReq) (res *api.UserTagGroupRemoveRes, err error) {
	result, err := dao.UserTagGroup.Ctx(ctx).Where("tag_group_id", req.TagGroupId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("分组不存在或已删除")
	}
	return &api.UserTagGroupRemoveRes{}, nil
}
