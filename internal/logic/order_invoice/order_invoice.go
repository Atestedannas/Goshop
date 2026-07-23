package order_invoice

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

type sOrderInvoice struct{}

func init() {
	service.RegisterOrderInvoice(&sOrderInvoice{})
}

// List 订单发票列表
func (s *sOrderInvoice) List(ctx context.Context, req *api.OrderInvoiceListReq) (res *api.OrderInvoiceListRes, err error) {
	m := dao.OrderInvoice.Ctx(ctx)
	if req.OrderId != "" {
		m = m.Where("order_id", req.OrderId)
	}
	if req.UserId > 0 {
		m = m.Where("user_id", getUserId(ctx))
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.OrderInvoiceItem
	err = m.Page(req.Page, req.Size).ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.OrderInvoiceListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Add 新增订单发票
func (s *sOrderInvoice) Add(ctx context.Context, req *api.OrderInvoiceAddReq) (res *api.OrderInvoiceAddRes, err error) {
	result, err := dao.OrderInvoice.Ctx(ctx).Data(do.OrderInvoice{
		OrderId:               req.OrderId,
		UserId:                getUserId(ctx),
		StoreId:               req.StoreId,
		InvoiceTitle:          req.InvoiceTitle,
		InvoiceContent:        req.InvoiceContent,
		InvoiceAmount:         req.InvoiceAmount,
		InvoiceCompanyCode:    req.InvoiceCompanyCode,
		InvoiceIsCompany:      req.InvoiceIsCompany,
		InvoiceIsElectronic:   req.InvoiceIsElectronic,
		InvoiceType:           req.InvoiceType,
		InvoiceStatus:         req.InvoiceStatus,
		InvoiceImg:            req.InvoiceImg,
		InvoiceDatetime:       req.InvoiceDatetime,
		InvoiceAddress:        req.InvoiceAddress,
		InvoicePhone:          req.InvoicePhone,
		InvoiceBankname:       req.InvoiceBankname,
		InvoiceBankaccount:    req.InvoiceBankaccount,
		InvoiceContactName:    req.InvoiceContactName,
		InvoiceContactArea:    req.InvoiceContactArea,
		InvoiceContactAddress: req.InvoiceContactAddress,
		UserIntl:              req.UserIntl,
		UserMobile:            req.UserMobile,
		UserEmail:             req.UserEmail,
		OrderIsPaid:           req.OrderIsPaid,
		InvoiceTime:           req.InvoiceTime,
		InvoiceCancel:         req.InvoiceCancel,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.OrderInvoiceAddRes{OrderInvoiceId: int(id)}, nil
}

// Edit 编辑订单发票
func (s *sOrderInvoice) Edit(ctx context.Context, req *api.OrderInvoiceEditReq) (res *api.OrderInvoiceEditRes, err error) {
	_, err = dao.OrderInvoice.Ctx(ctx).Where("order_invoice_id", req.OrderInvoiceId).Data(do.OrderInvoice{
		OrderId:               req.OrderId,
		UserId:                getUserId(ctx),
		StoreId:               req.StoreId,
		InvoiceTitle:          req.InvoiceTitle,
		InvoiceContent:        req.InvoiceContent,
		InvoiceAmount:         req.InvoiceAmount,
		InvoiceCompanyCode:    req.InvoiceCompanyCode,
		InvoiceIsCompany:      req.InvoiceIsCompany,
		InvoiceIsElectronic:   req.InvoiceIsElectronic,
		InvoiceType:           req.InvoiceType,
		InvoiceStatus:         req.InvoiceStatus,
		InvoiceImg:            req.InvoiceImg,
		InvoiceDatetime:       req.InvoiceDatetime,
		InvoiceAddress:        req.InvoiceAddress,
		InvoicePhone:          req.InvoicePhone,
		InvoiceBankname:       req.InvoiceBankname,
		InvoiceBankaccount:    req.InvoiceBankaccount,
		InvoiceContactName:    req.InvoiceContactName,
		InvoiceContactArea:    req.InvoiceContactArea,
		InvoiceContactAddress: req.InvoiceContactAddress,
		UserIntl:              req.UserIntl,
		UserMobile:            req.UserMobile,
		UserEmail:             req.UserEmail,
		OrderIsPaid:           req.OrderIsPaid,
		InvoiceTime:           req.InvoiceTime,
		InvoiceCancel:         req.InvoiceCancel,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.OrderInvoiceEditRes{OrderInvoiceId: req.OrderInvoiceId}, nil
}

// Remove 删除订单发票
func (s *sOrderInvoice) Remove(ctx context.Context, req *api.OrderInvoiceRemoveReq) (res *api.OrderInvoiceRemoveRes, err error) {
	result, err := dao.OrderInvoice.Ctx(ctx).Where("order_invoice_id", req.OrderInvoiceId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("订单发票不存在或已删除")
	}
	return &api.OrderInvoiceRemoveRes{}, nil
}
