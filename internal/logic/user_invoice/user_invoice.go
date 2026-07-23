package user_invoice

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

type sUserInvoice struct{}

func init() {
	service.RegisterUserInvoice(&sUserInvoice{})
}

// List 获取用户所有发票抬头
func (s *sUserInvoice) List(ctx context.Context, req *api.UserInvoiceListReq) (res *api.UserInvoiceListRes, err error) {
	var items []api.UserInvoiceItem
	err = dao.UserInvoice.Ctx(ctx).
		Where("user_id", getUserId(ctx)).
		Order("invoice_is_default DESC, user_invoice_id ASC").
		Scan(&items)
	if err != nil {
		return nil, err
	}
	return &api.UserInvoiceListRes{Items: items}, nil
}

// Add 新增发票抬头
func (s *sUserInvoice) Add(ctx context.Context, req *api.UserInvoiceAddReq) (res *api.UserInvoiceAddRes, err error) {
	if req.InvoiceIsDefault == 1 {
		_, err = dao.UserInvoice.Ctx(ctx).
			Where("user_id", getUserId(ctx)).
			Data("invoice_is_default", 0).
			Update()
		if err != nil {
			return nil, err
		}
	}

	result, err := dao.UserInvoice.Ctx(ctx).Data(do.UserInvoice{
		UserId:                getUserId(ctx),
		InvoiceTitle:          req.InvoiceTitle,
		InvoiceCompanyCode:    req.InvoiceCompanyCode,
		InvoiceContent:        req.InvoiceContent,
		InvoiceIsCompany:      req.InvoiceIsCompany,
		InvoiceIsElectronic:   req.InvoiceIsElectronic,
		InvoiceType:           req.InvoiceType,
		InvoiceAddress:        req.InvoiceAddress,
		InvoicePhone:          req.InvoicePhone,
		InvoiceBankname:       req.InvoiceBankname,
		InvoiceBankaccount:    req.InvoiceBankaccount,
		InvoiceContactMobile:  req.InvoiceContactMobile,
		InvoiceContactEmail:   req.InvoiceContactEmail,
		InvoiceIsDefault:      req.InvoiceIsDefault,
		InvoiceContactName:    req.InvoiceContactName,
		InvoiceContactArea:    req.InvoiceContactArea,
		InvoiceContactAddress: req.InvoiceContactAddress,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.UserInvoiceAddRes{UserInvoiceId: int(id)}, nil
}

// Edit 编辑发票抬头
func (s *sUserInvoice) Edit(ctx context.Context, req *api.UserInvoiceEditReq) (res *api.UserInvoiceEditRes, err error) {
	if req.InvoiceIsDefault == 1 {
		_, err = dao.UserInvoice.Ctx(ctx).
			Where("user_id", getUserId(ctx)).
			Data("invoice_is_default", 0).
			Update()
		if err != nil {
			return nil, err
		}
	}

	_, err = dao.UserInvoice.Ctx(ctx).Where("user_invoice_id", req.UserInvoiceId).Data(do.UserInvoice{
		InvoiceTitle:          req.InvoiceTitle,
		InvoiceCompanyCode:    req.InvoiceCompanyCode,
		InvoiceContent:        req.InvoiceContent,
		InvoiceIsCompany:      req.InvoiceIsCompany,
		InvoiceIsElectronic:   req.InvoiceIsElectronic,
		InvoiceType:           req.InvoiceType,
		InvoiceAddress:        req.InvoiceAddress,
		InvoicePhone:          req.InvoicePhone,
		InvoiceBankname:       req.InvoiceBankname,
		InvoiceBankaccount:    req.InvoiceBankaccount,
		InvoiceContactMobile:  req.InvoiceContactMobile,
		InvoiceContactEmail:   req.InvoiceContactEmail,
		InvoiceIsDefault:      req.InvoiceIsDefault,
		InvoiceContactName:    req.InvoiceContactName,
		InvoiceContactArea:    req.InvoiceContactArea,
		InvoiceContactAddress: req.InvoiceContactAddress,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.UserInvoiceEditRes{UserInvoiceId: req.UserInvoiceId}, nil
}

// Remove 删除发票抬头
func (s *sUserInvoice) Remove(ctx context.Context, req *api.UserInvoiceRemoveReq) (res *api.UserInvoiceRemoveRes, err error) {
	result, err := dao.UserInvoice.Ctx(ctx).Where("user_invoice_id", req.UserInvoiceId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("发票不存在或已删除")
	}
	return &api.UserInvoiceRemoveRes{}, nil
}
