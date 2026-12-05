package user_cart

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

type sUserCart struct{}

func init() {
	service.RegisterUserCart(&sUserCart{})
}

// List 分页查询用户购物车商品列表
func (s *sUserCart) List(ctx context.Context, req *api.UserCartListReq) (res *api.UserCartListRes, err error) {
	m := dao.UserCart.Ctx(ctx).Where("user_id", getUserId(ctx))
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.UserCartItem
	err = m.Page(req.Page, req.Size).OrderDesc("cart_id").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserCartListRes{
		Items: items,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}

// Add 添加商品到购物车（校验库存充足）
func (s *sUserCart) Add(ctx context.Context, req *api.UserCartAddReq) (res *api.UserCartAddRes, err error) {
	// 校验库存
	if req.ItemId > 0 && req.CartQuantity > 0 {
		var stock struct{ ItemQuantity uint }
		err = g.DB().Model("product_item").Ctx(ctx).
			Where("item_id", req.ItemId).
			Fields("item_quantity").Scan(&stock)
		if err != nil {
			return nil, err
		}
		if stock.ItemQuantity < req.CartQuantity {
			return nil, gerror.New("库存不足")
		}
	}

	id, err := dao.UserCart.Ctx(ctx).Data(g.Map{
		"user_id":          getUserId(ctx),
		"store_id":         req.StoreId,
		"chain_id":         req.ChainId,
		"product_id":       req.ProductId,
		"item_id":          req.ItemId,
		"cart_quantity":    req.CartQuantity,
		"cart_type":        req.CartType,
		"activity_id":      req.ActivityId,
		"activity_item_id": req.ActivityItemId,
		"cart_select":      1,
		"cart_time":        time.Now().Unix(),
	}).InsertAndGetId()
	if err != nil {
		return nil, err
	}
	return &api.UserCartAddRes{CartId: uint64(id)}, nil
}

// Edit 修改购物车商品数量或选中状态
func (s *sUserCart) Edit(ctx context.Context, req *api.UserCartEditReq) (res *api.UserCartEditRes, err error) {
	_, err = dao.UserCart.Ctx(ctx).Where("cart_id", req.CartId).Update(g.Map{
		"cart_quantity": req.CartQuantity,
		"cart_select":   req.CartSelect,
	})
	if err != nil {
		return nil, err
	}
	return &api.UserCartEditRes{}, nil
}

// Remove 删除购物车中的商品
func (s *sUserCart) Remove(ctx context.Context, req *api.UserCartRemoveReq) (res *api.UserCartRemoveRes, err error) {
	result, err := dao.UserCart.Ctx(ctx).Where("cart_id", req.CartId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("购物车记录不存在或已删除")
	}
	return &api.UserCartRemoveRes{}, nil
}
