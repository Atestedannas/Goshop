package user_voucher_num

import (
	"context"

	"goshop/internal/dao"
	"goshop/internal/service"

	"goshop/api"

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

type sUserVoucherNum struct{}

func init() {
	service.RegisterUserVoucherNum(&sUserVoucherNum{})
}

// List 查询指定用户的所有领取记录
func (s *sUserVoucherNum) List(ctx context.Context, req *api.UserVoucherNumListReq) (res *api.UserVoucherNumListRes, err error) {
	var records []api.UserVoucherNumItem
	err = dao.UserVoucherNum.Ctx(ctx).Where("user_id", getUserId(ctx)).Scan(&records)
	if err != nil {
		return nil, err
	}
	return &api.UserVoucherNumListRes{Items: records}, nil
}

// Get 查询指定用户某活动的领取数量
func (s *sUserVoucherNum) Get(ctx context.Context, req *api.UserVoucherNumGetReq) (res *api.UserVoucherNumGetRes, err error) {
	record, err := dao.UserVoucherNum.Ctx(ctx).Where("user_id", getUserId(ctx)).Where("activity_id", req.ActivityId).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.New("未查询到领取记录")
	}
	var r api.UserVoucherNumGetRes
	if err = record.Struct(&r); err != nil {
		return nil, err
	}
	return &r, nil
}
