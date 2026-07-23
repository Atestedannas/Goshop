package user_pay

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/service"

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

type sUserPay struct{}

func init() {
	service.RegisterUserPay(&sUserPay{})
}

// Get 检查指定用户是否已设置支付密码
func (s *sUserPay) Get(ctx context.Context, req *api.UserPayGetReq) (res *api.UserPayGetRes, err error) {
	count, err := dao.UserPay.Ctx(ctx).Where("user_id", getUserId(ctx)).Count()
	if err != nil {
		return nil, err
	}
	return &api.UserPayGetRes{Exists: count > 0}, nil
}

// Set 设置或更新支付密码（存在则更新，不存在则插入）
func (s *sUserPay) Set(ctx context.Context, req *api.UserPaySetReq) (res *api.UserPaySetRes, err error) {
	count, err := dao.UserPay.Ctx(ctx).Where("user_id", getUserId(ctx)).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		_, err = dao.UserPay.Ctx(ctx).Where("user_id", getUserId(ctx)).Update(g.Map{
			"user_pay_passwd": req.UserPayPasswd,
			"user_pay_salt":   req.UserPaySalt,
		})
	} else {
		_, err = dao.UserPay.Ctx(ctx).Insert(g.Map{
			"user_id":         getUserId(ctx),
			"user_pay_passwd": req.UserPayPasswd,
			"user_pay_salt":   req.UserPaySalt,
		})
	}
	if err != nil {
		return nil, err
	}
	return &api.UserPaySetRes{}, nil
}

// Remove 删除支付密码
func (s *sUserPay) Remove(ctx context.Context, req *api.UserPayRemoveReq) (res *api.UserPayRemoveRes, err error) {
	_, err = dao.UserPay.Ctx(ctx).Where("user_id", getUserId(ctx)).Delete()
	if err != nil {
		return nil, err
	}
	return &api.UserPayRemoveRes{}, nil
}
