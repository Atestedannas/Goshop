package user_tag_base

import (
	"context"

	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"goshop/api"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sUserTagBase struct{}

func init() {
	service.RegisterUserTagBase(&sUserTagBase{})
}

// List 列出所有标签（可按分组筛选，分页）
func (s *sUserTagBase) List(ctx context.Context, req *api.UserTagBaseListReq) (res *api.UserTagBaseListRes, err error) {
	m := dao.UserTagBase.Ctx(ctx)
	if req.TagGroupId > 0 {
		m = m.Where("tag_group_id", req.TagGroupId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var records []api.UserTagBaseItem
	err = m.Page(req.Page, req.Size).OrderAsc("tag_sort").ScanAndCount(&records, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserTagBaseListRes{
		Items: records,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}

// Add 新增标签
func (s *sUserTagBase) Add(ctx context.Context, req *api.UserTagBaseAddReq) (res *api.UserTagBaseAddRes, err error) {
	result, err := dao.UserTagBase.Ctx(ctx).Data(do.UserTagBase{
		TagTitle:   req.TagTitle,
		TagGroupId: req.TagGroupId,
		TagSort:    req.TagSort,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.UserTagBaseAddRes{TagId: uint(id)}, nil
}

// Edit 编辑标签
func (s *sUserTagBase) Edit(ctx context.Context, req *api.UserTagBaseEditReq) (res *api.UserTagBaseEditRes, err error) {
	_, err = dao.UserTagBase.Ctx(ctx).Where("tag_id", req.TagId).Data(do.UserTagBase{
		TagTitle:   req.TagTitle,
		TagGroupId: req.TagGroupId,
		TagSort:    req.TagSort,
		TagEnable:  req.TagEnable,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.UserTagBaseEditRes{}, nil
}

// Remove 删除标签
func (s *sUserTagBase) Remove(ctx context.Context, req *api.UserTagBaseRemoveReq) (res *api.UserTagBaseRemoveRes, err error) {
	result, err := dao.UserTagBase.Ctx(ctx).Where("tag_id", req.TagId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("标签不存在或已删除")
	}
	return &api.UserTagBaseRemoveRes{}, nil
}
