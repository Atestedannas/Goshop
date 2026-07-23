// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderDeliveryAddressDao is the data access object for the table order_delivery_address.
type OrderDeliveryAddressDao struct {
	table    string                      // table is the underlying table name of the DAO.
	group    string                      // group is the database configuration group name of the current DAO.
	columns  OrderDeliveryAddressColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler          // handlers for customized model modification.
}

// OrderDeliveryAddressColumns defines and stores column names for the table order_delivery_address.
type OrderDeliveryAddressColumns struct {
	OrderId      string // 订单编号
	DaName       string // 收件人
	DaIntl       string // 国家代码
	DaMobile     string // 手机
	DaTelephone  string // 电话
	DaProvinceId string // 省编号
	DaProvince   string // 省
	DaCityId     string // 市编号
	DaCity       string // 市
	DaCountyId   string // 县编号
	DaCounty     string // 县
	DaAddress    string // 地址
	DaPostalcode string // 邮编
	DaTagName    string // 标签名
	DaTime       string // 时间
	DaLongitude  string // 经度
	DaLatitude   string // 纬度
}

// orderDeliveryAddressColumns holds the columns for the table order_delivery_address.
var orderDeliveryAddressColumns = OrderDeliveryAddressColumns{
	OrderId:      "order_id",
	DaName:       "da_name",
	DaIntl:       "da_intl",
	DaMobile:     "da_mobile",
	DaTelephone:  "da_telephone",
	DaProvinceId: "da_province_id",
	DaProvince:   "da_province",
	DaCityId:     "da_city_id",
	DaCity:       "da_city",
	DaCountyId:   "da_county_id",
	DaCounty:     "da_county",
	DaAddress:    "da_address",
	DaPostalcode: "da_postalcode",
	DaTagName:    "da_tag_name",
	DaTime:       "da_time",
	DaLongitude:  "da_longitude",
	DaLatitude:   "da_latitude",
}

// NewOrderDeliveryAddressDao creates and returns a new DAO object for table data access.
func NewOrderDeliveryAddressDao(handlers ...gdb.ModelHandler) *OrderDeliveryAddressDao {
	return &OrderDeliveryAddressDao{
		group:    "default",
		table:    "order_delivery_address",
		columns:  orderDeliveryAddressColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderDeliveryAddressDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderDeliveryAddressDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderDeliveryAddressDao) Columns() OrderDeliveryAddressColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderDeliveryAddressDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderDeliveryAddressDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *OrderDeliveryAddressDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
