// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserDeliveryAddressDao is the data access object for the table user_delivery_address.
type UserDeliveryAddressDao struct {
	table    string                     // table is the underlying table name of the DAO.
	group    string                     // group is the database configuration group name of the current DAO.
	columns  UserDeliveryAddressColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler         // handlers for customized model modification.
}

// UserDeliveryAddressColumns defines and stores column names for the table user_delivery_address.
type UserDeliveryAddressColumns struct {
	UdId         string // 地址编号
	UserId       string // 用户编号
	UdName       string // 联系人
	UdIntl       string // 国家编码
	UdMobile     string // 手机号码
	UdTelephone  string // 联系电话
	UdProvinceId string // 省编号
	UdProvince   string // 省份
	UdCityId     string // 市编号
	UdCity       string // 市
	UdCountyId   string // 县
	UdCounty     string // 县区
	UdAddress    string // 详细地址
	UdPostalcode string // 邮政编码
	UdTagName    string // 地址标签:1001-家里;1002-公司
	UdLongitude  string // 经度
	UdLatitude   string // 纬度
	UdTime       string // 添加时间
	UdIsDefault  string // 是否默认:0-否;1-是
}

// userDeliveryAddressColumns holds the columns for the table user_delivery_address.
var userDeliveryAddressColumns = UserDeliveryAddressColumns{
	UdId:         "ud_id",
	UserId:       "user_id",
	UdName:       "ud_name",
	UdIntl:       "ud_intl",
	UdMobile:     "ud_mobile",
	UdTelephone:  "ud_telephone",
	UdProvinceId: "ud_province_id",
	UdProvince:   "ud_province",
	UdCityId:     "ud_city_id",
	UdCity:       "ud_city",
	UdCountyId:   "ud_county_id",
	UdCounty:     "ud_county",
	UdAddress:    "ud_address",
	UdPostalcode: "ud_postalcode",
	UdTagName:    "ud_tag_name",
	UdLongitude:  "ud_longitude",
	UdLatitude:   "ud_latitude",
	UdTime:       "ud_time",
	UdIsDefault:  "ud_is_default",
}

// NewUserDeliveryAddressDao creates and returns a new DAO object for table data access.
func NewUserDeliveryAddressDao(handlers ...gdb.ModelHandler) *UserDeliveryAddressDao {
	return &UserDeliveryAddressDao{
		group:    "default",
		table:    "user_delivery_address",
		columns:  userDeliveryAddressColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserDeliveryAddressDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserDeliveryAddressDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserDeliveryAddressDao) Columns() UserDeliveryAddressColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserDeliveryAddressDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserDeliveryAddressDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserDeliveryAddressDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
