// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderInvoiceDao is the data access object for the table order_invoice.
type OrderInvoiceDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  OrderInvoiceColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// OrderInvoiceColumns defines and stores column names for the table order_invoice.
type OrderInvoiceColumns struct {
	OrderInvoiceId        string // 发票编号
	OrderId               string // 订单编号
	UserId                string // 买家编号
	StoreId               string // 店铺编号
	InvoiceTitle          string // 发票抬头
	InvoiceContent        string // 发票内容
	InvoiceAmount         string // 发票金额
	InvoiceCompanyCode    string // 纳税人识别号
	InvoiceIsCompany      string // 公司发票
	InvoiceIsElectronic   string // 电子发票
	InvoiceType           string // 发票类型
	InvoiceStatus         string // 发票状态
	InvoiceImg            string // 发票图片
	InvoiceDatetime       string // 开票时间
	InvoiceAddress        string // 发票地址
	InvoicePhone          string // 发票电话
	InvoiceBankname       string // 开户银行
	InvoiceBankaccount    string // 银行账号
	InvoiceContactName    string // 联系人
	InvoiceContactArea    string // 联系地址
	InvoiceContactAddress string // 详细地址
	UserIntl              string // 国家代码
	UserMobile            string // 手机
	UserEmail             string // 邮箱
	OrderIsPaid           string // 是否已支付
	InvoiceTime           string // 开票时间
	InvoiceCancel         string // 发票取消
}

// orderInvoiceColumns holds the columns for the table order_invoice.
var orderInvoiceColumns = OrderInvoiceColumns{
	OrderInvoiceId:        "order_invoice_id",
	OrderId:               "order_id",
	UserId:                "user_id",
	StoreId:               "store_id",
	InvoiceTitle:          "invoice_title",
	InvoiceContent:        "invoice_content",
	InvoiceAmount:         "invoice_amount",
	InvoiceCompanyCode:    "invoice_company_code",
	InvoiceIsCompany:      "invoice_is_company",
	InvoiceIsElectronic:   "invoice_is_electronic",
	InvoiceType:           "invoice_type",
	InvoiceStatus:         "invoice_status",
	InvoiceImg:            "invoice_img",
	InvoiceDatetime:       "invoice_datetime",
	InvoiceAddress:        "invoice_address",
	InvoicePhone:          "invoice_phone",
	InvoiceBankname:       "invoice_bankname",
	InvoiceBankaccount:    "invoice_bankaccount",
	InvoiceContactName:    "invoice_contact_name",
	InvoiceContactArea:    "invoice_contact_area",
	InvoiceContactAddress: "invoice_contact_address",
	UserIntl:              "user_intl",
	UserMobile:            "user_mobile",
	UserEmail:             "user_email",
	OrderIsPaid:           "order_is_paid",
	InvoiceTime:           "invoice_time",
	InvoiceCancel:         "invoice_cancel",
}

// NewOrderInvoiceDao creates and returns a new DAO object for table data access.
func NewOrderInvoiceDao(handlers ...gdb.ModelHandler) *OrderInvoiceDao {
	return &OrderInvoiceDao{
		group:    "default",
		table:    "order_invoice",
		columns:  orderInvoiceColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderInvoiceDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderInvoiceDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderInvoiceDao) Columns() OrderInvoiceColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderInvoiceDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderInvoiceDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *OrderInvoiceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
