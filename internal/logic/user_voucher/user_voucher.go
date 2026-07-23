package user_voucher

import (
	"context"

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

type sUserVoucher struct{}

func init() {
	service.RegisterUserVoucher(&sUserVoucher{})
}

// List 获取用户优惠券列表（分页，支持按状态筛选）
func (s *sUserVoucher) List(ctx context.Context, req *api.UserVoucherListReq) (res *api.UserVoucherListRes, err error) {
	m := dao.UserVoucher.Ctx(ctx).Where("user_id", getUserId(ctx))
	if req.VoucherStateId > 0 {
		m = m.Where("voucher_state_id", req.VoucherStateId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.UserVoucherItem
	err = m.Page(req.Page, req.Size).OrderDesc("user_voucher_id").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserVoucherListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Remove 删除优惠券
func (s *sUserVoucher) Remove(ctx context.Context, req *api.UserVoucherRemoveReq) (res *api.UserVoucherRemoveRes, err error) {
	result, err := dao.UserVoucher.Ctx(ctx).Where("user_voucher_id", req.UserVoucherId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("优惠券不存在或已删除")
	}
	return &api.UserVoucherRemoveRes{}, nil
}
