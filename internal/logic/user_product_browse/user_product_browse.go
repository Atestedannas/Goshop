package user_product_browse

import (
	"context"
	"database/sql"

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

type sUserProductBrowse struct{}

func init() {
	service.RegisterUserProductBrowse(&sUserProductBrowse{})
}

// List 查询用户浏览记录列表
func (s *sUserProductBrowse) List(ctx context.Context, req *api.UserProductBrowseListReq) (res *api.UserProductBrowseListRes, err error) {
	m := dao.UserProductBrowse.Ctx(ctx).Where("user_id", getUserId(ctx))
	var total int
	total, err = m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.UserProductBrowseItem
	err = m.Page(req.Page, req.Size).OrderDesc("product_browse_id").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserProductBrowseListRes{
		Items: items,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}

// Add 新增浏览记录
func (s *sUserProductBrowse) Add(ctx context.Context, req *api.UserProductBrowseAddReq) (res *api.UserProductBrowseAddRes, err error) {
	_, err = dao.UserProductBrowse.Ctx(ctx).Data(g.Map{
		"user_id":     getUserId(ctx),
		"item_id":     req.ItemId,
		"category_id": req.CategoryId,
		"browse_time": gtime.Now().Unix(),
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &api.UserProductBrowseAddRes{}, nil
}

// Remove 删除浏览记录
func (s *sUserProductBrowse) Remove(ctx context.Context, req *api.UserProductBrowseRemoveReq) (res *api.UserProductBrowseRemoveRes, err error) {
	var result sql.Result
	var affected int64
	result, err = dao.UserProductBrowse.Ctx(ctx).Where("item_id", req.ItemId).Where("user_id", getUserId(ctx)).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ = result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("浏览记录不存在或已删除")
	}
	return &api.UserProductBrowseRemoveRes{}, nil
}
