package user_favorites_item

import (
	"context"
	"time"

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

type sUserFavoritesItem struct{}

func init() {
	service.RegisterUserFavoritesItem(&sUserFavoritesItem{})
}

// List 查询用户收藏列表
func (s *sUserFavoritesItem) List(ctx context.Context, req *api.UserFavoritesItemListReq) (res *api.UserFavoritesItemListRes, err error) {
	m := dao.UserFavoritesItem.Ctx(ctx).Where("user_id", getUserId(ctx))
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.UserFavoritesItemItem
	err = m.Page(req.Page, req.Size).OrderDesc("favorites_item_id").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserFavoritesItemListRes{
		Items: items,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}

// Add 添加收藏
func (s *sUserFavoritesItem) Add(ctx context.Context, req *api.UserFavoritesItemAddReq) (res *api.UserFavoritesItemAddRes, err error) {
	count, err := dao.UserFavoritesItem.Ctx(ctx).Where("user_id", getUserId(ctx)).Where("item_id", req.ItemId).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("已收藏该商品")
	}
	id, err := dao.UserFavoritesItem.Ctx(ctx).Data(g.Map{
		"user_id":             getUserId(ctx),
		"item_id":             req.ItemId,
		"favorites_item_time": time.Now().Unix(),
	}).InsertAndGetId()
	if err != nil {
		return nil, err
	}
	return &api.UserFavoritesItemAddRes{FavoritesItemId: uint(id)}, nil
}

// Remove 删除收藏（校验 user_id 防止越权）
func (s *sUserFavoritesItem) Remove(ctx context.Context, req *api.UserFavoritesItemRemoveReq) (res *api.UserFavoritesItemRemoveRes, err error) {
	result, err := dao.UserFavoritesItem.Ctx(ctx).
		Where("favorites_item_id", req.FavoritesItemId).
		Where("user_id", getUserId(ctx)).
		Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("收藏记录不存在或已删除")
	}
	return &api.UserFavoritesItemRemoveRes{}, nil
}
