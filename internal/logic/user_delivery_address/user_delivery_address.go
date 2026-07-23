package user_delivery_address

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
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

type sUserDeliveryAddress struct{}

func init() {
	service.RegisterUserDeliveryAddress(&sUserDeliveryAddress{})
}

// List 获取用户所有收货地址
func (s *sUserDeliveryAddress) List(ctx context.Context, req *api.UserDeliveryAddressListReq) (res *api.UserDeliveryAddressListRes, err error) {
	var items []api.UserDeliveryAddressItem
	err = dao.UserDeliveryAddress.Ctx(ctx).
		Where("user_id", getUserId(ctx)).
		Order("ud_is_default DESC, ud_id ASC").
		Scan(&items)
	if err != nil {
		return nil, err
	}
	return &api.UserDeliveryAddressListRes{Items: items}, nil
}

// Add 新增收货地址
func (s *sUserDeliveryAddress) Add(ctx context.Context, req *api.UserDeliveryAddressAddReq) (res *api.UserDeliveryAddressAddRes, err error) {
	if req.UdIsDefault == 1 {
		_, err = dao.UserDeliveryAddress.Ctx(ctx).
			Where("user_id", getUserId(ctx)).
			Data("ud_is_default", 0).
			Update()
		if err != nil {
			return nil, err
		}
	}

	result, err := dao.UserDeliveryAddress.Ctx(ctx).Data(do.UserDeliveryAddress{
		UserId:       getUserId(ctx),
		UdName:       req.UdName,
		UdMobile:     req.UdMobile,
		UdProvince:   req.UdProvince,
		UdCity:       req.UdCity,
		UdCounty:     req.UdCounty,
		UdAddress:    req.UdAddress,
		UdPostalcode: req.UdPostalcode,
		UdIsDefault:  req.UdIsDefault,
		UdTagName:    req.UdTagName,
		UdLongitude:  req.UdLongitude,
		UdLatitude:   req.UdLatitude,
		UdIntl:       req.UdIntl,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.UserDeliveryAddressAddRes{UdId: uint(id)}, nil
}

// Edit 编辑收货地址
func (s *sUserDeliveryAddress) Edit(ctx context.Context, req *api.UserDeliveryAddressEditReq) (res *api.UserDeliveryAddressEditRes, err error) {
	if req.UdIsDefault == 1 {
		_, err = dao.UserDeliveryAddress.Ctx(ctx).
			Where("user_id", getUserId(ctx)).
			Data("ud_is_default", 0).
			Update()
		if err != nil {
			return nil, err
		}
	}

	_, err = dao.UserDeliveryAddress.Ctx(ctx).Where("ud_id", req.UdId).Data(do.UserDeliveryAddress{
		UdName:       req.UdName,
		UdMobile:     req.UdMobile,
		UdProvince:   req.UdProvince,
		UdCity:       req.UdCity,
		UdCounty:     req.UdCounty,
		UdAddress:    req.UdAddress,
		UdPostalcode: req.UdPostalcode,
		UdIsDefault:  req.UdIsDefault,
		UdTagName:    req.UdTagName,
		UdLongitude:  req.UdLongitude,
		UdLatitude:   req.UdLatitude,
		UdIntl:       req.UdIntl,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.UserDeliveryAddressEditRes{}, nil
}

// Remove 删除收货地址
func (s *sUserDeliveryAddress) Remove(ctx context.Context, req *api.UserDeliveryAddressRemoveReq) (res *api.UserDeliveryAddressRemoveRes, err error) {
	result, err := dao.UserDeliveryAddress.Ctx(ctx).Where("ud_id", req.UdId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("地址不存在或已删除")
	}
	return &api.UserDeliveryAddressRemoveRes{}, nil
}
