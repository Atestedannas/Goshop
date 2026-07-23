// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserInfoDao is the data access object for the table user_info.
type UserInfoDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserInfoColumns    // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserInfoColumns defines and stores column names for the table user_info.
type UserInfoColumns struct {
	UserId               string // 用户编号
	UserAccount          string // 用户账号
	UserNickname         string // 用户昵称
	UserAvatar           string // 用户头像
	UserState            string // 状态: 0-锁定 1-已激活 2-未激活
	UserMobile           string // 手机号码
	UserIntl             string // 国际区号
	UserGender           string // 性别: 0-保密 1-男 2-女
	UserBirthday         string // 生日
	UserEmail            string // 邮箱
	UserLevelId          string // 等级编号
	UserRealname         string // 真实姓名
	UserIdcard           string // 身份证
	UserIdcardImages     string // 身份证图片
	UserIsAuthentication string // 认证状态: 0-未认证 1-待审核 2-认证通过 3-认证失败
	TagIds               string // 用户标签
	UserFrom             string // 来源: 2310-其他 2311-PC 2312-H5 2313-APP 2314-小程序 2315-公众号
	UserNew              string // 新人标识: 0-不是 1-是
}

// userInfoColumns holds the columns for the table user_info.
var userInfoColumns = UserInfoColumns{
	UserId:               "user_id",
	UserAccount:          "user_account",
	UserNickname:         "user_nickname",
	UserAvatar:           "user_avatar",
	UserState:            "user_state",
	UserMobile:           "user_mobile",
	UserIntl:             "user_intl",
	UserGender:           "user_gender",
	UserBirthday:         "user_birthday",
	UserEmail:            "user_email",
	UserLevelId:          "user_level_id",
	UserRealname:         "user_realname",
	UserIdcard:           "user_idcard",
	UserIdcardImages:     "user_idcard_images",
	UserIsAuthentication: "user_is_authentication",
	TagIds:               "tag_ids",
	UserFrom:             "user_from",
	UserNew:              "user_new",
}

// NewUserInfoDao creates and returns a new DAO object for table data access.
func NewUserInfoDao(handlers ...gdb.ModelHandler) *UserInfoDao {
	return &UserInfoDao{
		group:    "default",
		table:    "user_info",
		columns:  userInfoColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserInfoDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserInfoDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserInfoDao) Columns() UserInfoColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserInfoDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserInfoDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserInfoDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
