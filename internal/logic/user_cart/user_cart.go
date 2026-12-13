package user_cart

import (
	"context"
	"time"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// getOwner 返回购物车归属：登录后用 user_id，游客用 guest_token_id。
func getOwner(ctx context.Context) (uint, string) {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return 0, ""
	}
	// 登录后仍保留 guestTokenId：购物车归属按 user_id，
	// 但 /cart/merge 需要它把游客数据并入账户。
	uid := r.GetCtxVar("userId").Uint()
	gid := r.GetCtxVar("guestTokenId").String()
	return uid, gid
}

// applyOwner 把归属条件挂到查询/更新模型上。
// 关键：Edit/Remove 必须带归属条件，否则游客可枚举 cartId 篡改他人购物车。
func applyOwner(m *gdb.Model, uid uint, gid string) *gdb.Model {
	if uid > 0 {
		return m.Where("user_id", uid)
	}
	if gid != "" {
		return m.Where("guest_token_id", gid).Where("user_id", 0)
	}
	return m.Where("1=0")
}

type sUserCart struct{}

func init() {
	service.RegisterUserCart(&sUserCart{})
}

// List 分页查询当前归属（用户或游客）的购物车商品列表
func (s *sUserCart) List(ctx context.Context, req *api.UserCartListReq) (res *api.UserCartListRes, err error) {
	uid, gid := getOwner(ctx)
	m := applyOwner(dao.UserCart.Ctx(ctx), uid, gid)
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.UserCartItem
	err = m.Clone().Page(req.Page, req.Size).OrderDesc("cart_id").Scan(&items)
	if err != nil {
		return nil, err
	}
	return &api.UserCartListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Add 添加商品到购物车（校验库存充足）
func (s *sUserCart) Add(ctx context.Context, req *api.UserCartAddReq) (res *api.UserCartAddRes, err error) {
	uid, gid := getOwner(ctx)
	if uid == 0 && gid == "" {
		return nil, gerror.New("无法识别购物车归属，请刷新页面重试")
	}
	if req.ItemId > 0 && req.CartQuantity > 0 {
		var stock struct{ ItemQuantity uint }
		err = g.DB().Model("product_item").Ctx(ctx).
			Where("item_id", req.ItemId).Fields("item_quantity").Scan(&stock)
		if err != nil {
			return nil, err
		}
		if stock.ItemQuantity < req.CartQuantity {
			return nil, gerror.New("库存不足")
		}
	}

	data := g.Map{
		"user_id":          uid,
		"guest_token_id":   gid,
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
	}
	id, err := dao.UserCart.Ctx(ctx).Data(data).InsertAndGetId()
	if err != nil {
		return nil, err
	}
	return &api.UserCartAddRes{CartId: uint64(id)}, nil
}

// Edit 修改购物车商品数量或选中状态（仅限当前归属）
func (s *sUserCart) Edit(ctx context.Context, req *api.UserCartEditReq) (res *api.UserCartEditRes, err error) {
	uid, gid := getOwner(ctx)
	result, err := applyOwner(dao.UserCart.Ctx(ctx), uid, gid).
		Where("cart_id", req.CartId).Update(g.Map{
		"cart_quantity": req.CartQuantity,
		"cart_select":   req.CartSelect,
	})
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("购物车记录不存在")
	}
	return &api.UserCartEditRes{}, nil
}

// Remove 删除购物车中的商品（仅限当前归属）
func (s *sUserCart) Remove(ctx context.Context, req *api.UserCartRemoveReq) (res *api.UserCartRemoveRes, err error) {
	uid, gid := getOwner(ctx)
	result, err := applyOwner(dao.UserCart.Ctx(ctx), uid, gid).
		Where("cart_id", req.CartId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("购物车记录不存在或已删除")
	}
	return &api.UserCartRemoveRes{}, nil
}

// Merge 登录后把游客购物车并入用户账户。
// 同商品+SKU 已存在时累加数量并删除游客记录，避免重复行。
func (s *sUserCart) Merge(ctx context.Context, req *api.UserCartMergeReq) (res *api.UserCartMergeRes, err error) {
	uid, gid := getOwner(ctx)
	if uid == 0 {
		return nil, gerror.New("请先登录")
	}
	if gid == "" {
		return &api.UserCartMergeRes{Merged: 0}, nil
	}

	var guestRows []struct {
		CartId    uint64 `orm:"cart_id"`
		ProductId uint64 `orm:"product_id"`
		ItemId    uint64 `orm:"item_id"`
		Quantity  uint   `orm:"cart_quantity"`
	}
	if err := g.DB().Model("user_cart").Ctx(ctx).
		Where("guest_token_id", gid).Where("user_id", 0).
		Fields("cart_id,product_id,item_id,cart_quantity").Scan(&guestRows); err != nil {
		return nil, err
	}
	if len(guestRows) == 0 {
		return &api.UserCartMergeRes{Merged: 0}, nil
	}

	merged := 0
	if err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, row := range guestRows {
			existVal, err := tx.Model("user_cart").
				Where("user_id", uid).
				Where("product_id", row.ProductId).
				Where("item_id", row.ItemId).
				Where("guest_token_id", "").
				Fields("cart_id").Value()
			if err != nil {
				return err
			}
			if !existVal.IsEmpty() {
				if _, err := tx.Model("user_cart").Where("cart_id", existVal.Uint64()).
					Increment("cart_quantity", row.Quantity); err != nil {
					return err
				}
				if _, err := tx.Model("user_cart").Where("cart_id", row.CartId).Delete(); err != nil {
					return err
				}
			} else {
				if _, err := tx.Model("user_cart").Where("cart_id", row.CartId).Data(g.Map{
					"user_id":        uid,
					"guest_token_id": "",
				}).Update(); err != nil {
					return err
				}
			}
			merged++
		}
		return nil
	}); err != nil {
		return nil, err
	}

	// 合并后游客令牌失效，避免重复合并。
	_, _ = g.Redis().Del(ctx, "goshop:guest:"+gid)
	return &api.UserCartMergeRes{Merged: merged}, nil
}
