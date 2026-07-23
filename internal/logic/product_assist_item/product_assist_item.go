package product_assist_item

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sProductAssistItem struct{}

func init() {
	service.RegisterProductAssistItem(&sProductAssistItem{})
}

func (s *sProductAssistItem) List(ctx context.Context, req *api.ProductAssistItemListReq) (res *api.ProductAssistItemListRes, err error) {
	m := dao.ProductAssistItem.Ctx(ctx)
	if req.AssistItemName != "" {
		m = m.WhereLike("assist_item_name", "%"+req.AssistItemName+"%")
	}
	if req.AssistId > 0 {
		m = m.Where("assist_id", req.AssistId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductAssistItemItem
	err = m.Page(req.Page, req.Size).OrderAsc("assist_item_sort").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.ProductAssistItemListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductAssistItem) Add(ctx context.Context, req *api.ProductAssistItemAddReq) (res *api.ProductAssistItemAddRes, err error) {
	result, err := dao.ProductAssistItem.Ctx(ctx).Data(do.ProductAssistItem{
		AssistItemName: req.AssistItemName,
		AssistId:       req.AssistId,
		AssistItemSort: req.AssistItemSort,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.ProductAssistItemAddRes{AssistItemId: uint(id)}, nil
}

func (s *sProductAssistItem) Edit(ctx context.Context, req *api.ProductAssistItemEditReq) (res *api.ProductAssistItemEditRes, err error) {
	_, err = dao.ProductAssistItem.Ctx(ctx).Where("assist_item_id", req.AssistItemId).Data(do.ProductAssistItem{
		AssistItemName: req.AssistItemName,
		AssistId:       req.AssistId,
		AssistItemSort: req.AssistItemSort,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductAssistItemEditRes{AssistItemId: req.AssistItemId}, nil
}

func (s *sProductAssistItem) Remove(ctx context.Context, req *api.ProductAssistItemRemoveReq) (res *api.ProductAssistItemRemoveRes, err error) {
	result, err := dao.ProductAssistItem.Ctx(ctx).Where("assist_item_id", req.AssistItemId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("选项不存在或已删除")
	}
	return &api.ProductAssistItemRemoveRes{}, nil
}
