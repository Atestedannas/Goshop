// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductCommentDao is the data access object for the table product_comment.
type ProductCommentDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  ProductCommentColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// ProductCommentColumns defines and stores column names for the table product_comment.
type ProductCommentColumns struct {
	CommentId          string // 评价编号
	OrderId            string // 订单编号
	ProductId          string // 产品编号
	ItemId             string // 商品编号
	ItemName           string // 商品规格
	StoreId            string // 店铺编号
	StoreName          string // 店铺名称
	UserId             string // 买家编号
	UserName           string // 买家姓名
	CommentPoints      string // 获得积分
	CommentScores      string // 评价星级
	CommentContent     string // 评价内容
	CommentImage       string // 评论上传的图片
	CommentHelpful     string // 有帮助
	CommentNohelpful   string // 无帮助
	CommentTime        string // 评价时间
	CommentIsAnonymous string // 匿名评价
	CommentEnable      string // 评价信息的状态
	ChainId            string // 门店编号
	SubsiteId          string // 所属分站
}

// productCommentColumns holds the columns for the table product_comment.
var productCommentColumns = ProductCommentColumns{
	CommentId:          "comment_id",
	OrderId:            "order_id",
	ProductId:          "product_id",
	ItemId:             "item_id",
	ItemName:           "item_name",
	StoreId:            "store_id",
	StoreName:          "store_name",
	UserId:             "user_id",
	UserName:           "user_name",
	CommentPoints:      "comment_points",
	CommentScores:      "comment_scores",
	CommentContent:     "comment_content",
	CommentImage:       "comment_image",
	CommentHelpful:     "comment_helpful",
	CommentNohelpful:   "comment_nohelpful",
	CommentTime:        "comment_time",
	CommentIsAnonymous: "comment_is_anonymous",
	CommentEnable:      "comment_enable",
	ChainId:            "chain_id",
	SubsiteId:          "subsite_id",
}

// NewProductCommentDao creates and returns a new DAO object for table data access.
func NewProductCommentDao(handlers ...gdb.ModelHandler) *ProductCommentDao {
	return &ProductCommentDao{
		group:    "default",
		table:    "product_comment",
		columns:  productCommentColumns,
		handlers: handlers,
	}
}

// DB ...
func (dao *ProductCommentDao) DB() gdb.DB                     { return g.DB(dao.group) }
func (dao *ProductCommentDao) Table() string                  { return dao.table }
func (dao *ProductCommentDao) Columns() ProductCommentColumns { return dao.columns }
func (dao *ProductCommentDao) Group() string                  { return dao.group }

// Ctx creates and returns a Model for the current DAO.
func (dao *ProductCommentDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *ProductCommentDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
