package product_assist

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sProductAssist struct{}

func init() {
	service.RegisterProductAssist(&sProductAssist{})
}

func (s *sProductAssist) List(ctx context.Context, req *api.ProductAssistListReq) (res *api.ProductAssistListRes, err error) {
	m := dao.ProductAssist.Ctx(ctx)
	if req.AssistName != "" {
		m = m.WhereLike("assist_name", "%"+req.AssistName+"%")
	}
	if req.TypeId > 0 {
		m = m.Where("type_id", req.TypeId)
	}
	if req.CategoryId > 0 {
		m = m.Where("category_id", req.CategoryId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductAssistInfo
	err = m.Page(req.Page, req.Size).OrderAsc("assist_sort").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.ProductAssistListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductAssist) Add(ctx context.Context, req *api.ProductAssistAddReq) (res *api.ProductAssistAddRes, err error) {
	result, err := dao.ProductAssist.Ctx(ctx).Data(do.ProductAssist{
		AssistName:     req.AssistName,
		TypeId:         req.TypeId,
		CategoryId:     req.CategoryId,
		AssistItem:     req.AssistItem,
		AssistFormat:   req.AssistFormat,
		AssistIsSearch: req.AssistIsSearch,
		AssistSort:     req.AssistSort,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.ProductAssistAddRes{AssistId: uint(id)}, nil
}

func (s *sProductAssist) Edit(ctx context.Context, req *api.ProductAssistEditReq) (res *api.ProductAssistEditRes, err error) {
	_, err = dao.ProductAssist.Ctx(ctx).Where("assist_id", req.AssistId).Data(do.ProductAssist{
		AssistName:     req.AssistName,
		TypeId:         req.TypeId,
		CategoryId:     req.CategoryId,
		AssistItem:     req.AssistItem,
		AssistFormat:   req.AssistFormat,
		AssistIsSearch: req.AssistIsSearch,
		AssistSort:     req.AssistSort,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductAssistEditRes{AssistId: req.AssistId}, nil
}

func (s *sProductAssist) Remove(ctx context.Context, req *api.ProductAssistRemoveReq) (res *api.ProductAssistRemoveRes, err error) {
	result, err := dao.ProductAssist.Ctx(ctx).Where("assist_id", req.AssistId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("辅助属性不存在或已删除")
	}
	return &api.ProductAssistRemoveRes{}, nil
}
