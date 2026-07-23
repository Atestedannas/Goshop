// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderCommentDao is the data access object for the table order_comment.
type OrderCommentDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  OrderCommentColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// OrderCommentColumns defines and stores column names for the table order_comment.
type OrderCommentColumns struct {
	OrderId                    string // 订单编号
	StoreId                    string // 店铺编号
	StoreName                  string // 店铺名称
	UserId                     string // 买家编号
	UserName                   string // 用户账号
	CommentPoints              string // 评价积分
	CommentScores              string // 评价评分
	CommentContent             string // 评价内容
	CommentImage               string // 评价图片
	CommentHelpful             string // 有帮助
	CommentNohelpful           string // 无帮助
	CommentTime                string // 评价时间
	CommentIsAnonymous         string // 匿名评价
	CommentEnable              string // 评价可见
	CommentStoreDescCredit     string // 描述相符评分
	CommentStoreServiceCredit  string // 服务态度评分
	CommentStoreDeliveryCredit string // 发货速度评分
	SubsiteId                  string // 站点编号
}

// orderCommentColumns holds the columns for the table order_comment.
var orderCommentColumns = OrderCommentColumns{
	OrderId:                    "order_id",
	StoreId:                    "store_id",
	StoreName:                  "store_name",
	UserId:                     "user_id",
	UserName:                   "user_name",
	CommentPoints:              "comment_points",
	CommentScores:              "comment_scores",
	CommentContent:             "comment_content",
	CommentImage:               "comment_image",
	CommentHelpful:             "comment_helpful",
	CommentNohelpful:           "comment_nohelpful",
	CommentTime:                "comment_time",
	CommentIsAnonymous:         "comment_is_anonymous",
	CommentEnable:              "comment_enable",
	CommentStoreDescCredit:     "comment_store_desc_credit",
	CommentStoreServiceCredit:  "comment_store_service_credit",
	CommentStoreDeliveryCredit: "comment_store_delivery_credit",
	SubsiteId:                  "subsite_id",
}

// NewOrderCommentDao creates and returns a new DAO object for table data access.
func NewOrderCommentDao(handlers ...gdb.ModelHandler) *OrderCommentDao {
	return &OrderCommentDao{
		group:    "default",
		table:    "order_comment",
		columns:  orderCommentColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderCommentDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderCommentDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderCommentDao) Columns() OrderCommentColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderCommentDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderCommentDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *OrderCommentDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
