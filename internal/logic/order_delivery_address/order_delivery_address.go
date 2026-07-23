package order_delivery_address

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sOrderDeliveryAddress struct{}

func init() {
	service.RegisterOrderDeliveryAddress(&sOrderDeliveryAddress{})
}

// List 订单配送地址列表
func (s *sOrderDeliveryAddress) List(ctx context.Context, req *api.OrderDeliveryAddressListReq) (res *api.OrderDeliveryAddressListRes, err error) {
	m := dao.OrderDeliveryAddress.Ctx(ctx)
	if req.OrderId != "" {
		m = m.Where("order_id", req.OrderId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.OrderDeliveryAddressItem
	err = m.Page(req.Page, req.Size).ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.OrderDeliveryAddressListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Add 新增订单配送地址
func (s *sOrderDeliveryAddress) Add(ctx context.Context, req *api.OrderDeliveryAddressAddReq) (res *api.OrderDeliveryAddressAddRes, err error) {
	count, err := dao.OrderDeliveryAddress.Ctx(ctx).Where("order_id", req.OrderId).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("该订单配送地址已存在")
	}
	_, err = dao.OrderDeliveryAddress.Ctx(ctx).Data(do.OrderDeliveryAddress{
		OrderId:      req.OrderId,
		DaName:       req.DaName,
		DaIntl:       req.DaIntl,
		DaMobile:     req.DaMobile,
		DaTelephone:  req.DaTelephone,
		DaProvinceId: req.DaProvinceId,
		DaProvince:   req.DaProvince,
		DaCityId:     req.DaCityId,
		DaCity:       req.DaCity,
		DaCountyId:   req.DaCountyId,
		DaCounty:     req.DaCounty,
		DaAddress:    req.DaAddress,
		DaPostalcode: req.DaPostalcode,
		DaTagName:    req.DaTagName,
		DaLongitude:  req.DaLongitude,
		DaLatitude:   req.DaLatitude,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &api.OrderDeliveryAddressAddRes{OrderId: req.OrderId}, nil
}

// Edit 编辑订单配送地址
func (s *sOrderDeliveryAddress) Edit(ctx context.Context, req *api.OrderDeliveryAddressEditReq) (res *api.OrderDeliveryAddressEditRes, err error) {
	_, err = dao.OrderDeliveryAddress.Ctx(ctx).Where("order_id", req.OrderId).Data(do.OrderDeliveryAddress{
		DaName:       req.DaName,
		DaIntl:       req.DaIntl,
		DaMobile:     req.DaMobile,
		DaTelephone:  req.DaTelephone,
		DaProvinceId: req.DaProvinceId,
		DaProvince:   req.DaProvince,
		DaCityId:     req.DaCityId,
		DaCity:       req.DaCity,
		DaCountyId:   req.DaCountyId,
		DaCounty:     req.DaCounty,
		DaAddress:    req.DaAddress,
		DaPostalcode: req.DaPostalcode,
		DaTagName:    req.DaTagName,
		DaLongitude:  req.DaLongitude,
		DaLatitude:   req.DaLatitude,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.OrderDeliveryAddressEditRes{OrderId: req.OrderId}, nil
}

// Remove 删除订单配送地址
func (s *sOrderDeliveryAddress) Remove(ctx context.Context, req *api.OrderDeliveryAddressRemoveReq) (res *api.OrderDeliveryAddressRemoveRes, err error) {
	result, err := dao.OrderDeliveryAddress.Ctx(ctx).Where("order_id", req.OrderId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("订单配送地址不存在或已删除")
	}
	return &api.OrderDeliveryAddressRemoveRes{}, nil
}
