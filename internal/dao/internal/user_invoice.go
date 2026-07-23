// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserInvoiceDao is the data access object for the table user_invoice.
type UserInvoiceDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserInvoiceColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserInvoiceColumns defines and stores column names for the table user_invoice.
type UserInvoiceColumns struct {
	UserInvoiceId         string // 发票编号
	UserId                string // 所属用户
	InvoiceTitle          string // 发票抬头
	InvoiceCompanyCode    string // 纳税人识别号
	InvoiceContent        string // 发票内容
	InvoiceIsCompany      string // 公司开票:0-个人;1-公司
	InvoiceIsElectronic   string // 电子发票:0-纸质;1-电子
	InvoiceType           string // 发票类型:1-普通;2-增值税专用
	InvoiceDatetime       string // 添加时间
	InvoiceAddress        string // 单位地址
	InvoicePhone          string // 单位电话
	InvoiceBankname       string // 开户银行
	InvoiceBankaccount    string // 银行账号
	InvoiceContactMobile  string // 收票人手机
	InvoiceContactEmail   string // 收票人邮箱
	InvoiceIsDefault      string // 是否默认
	InvoiceContactName    string // 收票人
	InvoiceContactArea    string // 收票人地区
	InvoiceContactAddress string // 收票详细地址
}

// userInvoiceColumns holds the columns for the table user_invoice.
var userInvoiceColumns = UserInvoiceColumns{
	UserInvoiceId:         "user_invoice_id",
	UserId:                "user_id",
	InvoiceTitle:          "invoice_title",
	InvoiceCompanyCode:    "invoice_company_code",
	InvoiceContent:        "invoice_content",
	InvoiceIsCompany:      "invoice_is_company",
	InvoiceIsElectronic:   "invoice_is_electronic",
	InvoiceType:           "invoice_type",
	InvoiceDatetime:       "invoice_datetime",
	InvoiceAddress:        "invoice_address",
	InvoicePhone:          "invoice_phone",
	InvoiceBankname:       "invoice_bankname",
	InvoiceBankaccount:    "invoice_bankaccount",
	InvoiceContactMobile:  "invoice_contact_mobile",
	InvoiceContactEmail:   "invoice_contact_email",
	InvoiceIsDefault:      "invoice_is_default",
	InvoiceContactName:    "invoice_contact_name",
	InvoiceContactArea:    "invoice_contact_area",
	InvoiceContactAddress: "invoice_contact_address",
}

// NewUserInvoiceDao creates and returns a new DAO object for table data access.
func NewUserInvoiceDao(handlers ...gdb.ModelHandler) *UserInvoiceDao {
	return &UserInvoiceDao{
		group:    "default",
		table:    "user_invoice",
		columns:  userInvoiceColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserInvoiceDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserInvoiceDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserInvoiceDao) Columns() UserInvoiceColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserInvoiceDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserInvoiceDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *UserInvoiceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
