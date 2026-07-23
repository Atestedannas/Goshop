package product_assist_index

import (
	"context"
	"fmt"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sProductAssistIndex struct{}

func init() {
	service.RegisterProductAssistIndex(&sProductAssistIndex{})
}

func (s *sProductAssistIndex) List(ctx context.Context, req *api.ProductAssistIndexListReq) (res *api.ProductAssistIndexListRes, err error) {
	m := dao.ProductAssistIndex.Ctx(ctx)
	if req.ProductId > 0 {
		m = m.Where("product_id", req.ProductId)
	}
	if req.AssistId > 0 {
		m = m.Where("assist_id", req.AssistId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductAssistIndexItem
	err = m.Page(req.Page, req.Size).ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.ProductAssistIndexListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductAssistIndex) Add(ctx context.Context, req *api.ProductAssistIndexAddReq) (res *api.ProductAssistIndexAddRes, err error) {
	id := fmt.Sprintf("%d-%d", req.ProductId, req.AssistId)
	_, err = dao.ProductAssistIndex.Ctx(ctx).Data(do.ProductAssistIndex{
		ProductAssistIndexId: id,
		ProductId:            req.ProductId,
		AssistId:             req.AssistId,
		AssistItemId:         req.AssistItemId,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &api.ProductAssistIndexAddRes{ProductAssistIndexId: id}, nil
}

func (s *sProductAssistIndex) Remove(ctx context.Context, req *api.ProductAssistIndexRemoveReq) (res *api.ProductAssistIndexRemoveRes, err error) {
	result, err := dao.ProductAssistIndex.Ctx(ctx).Where("product_assist_index_id", req.ProductAssistIndexId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("索引不存在或已删除")
	}
	return &api.ProductAssistIndexRemoveRes{}, nil
}
