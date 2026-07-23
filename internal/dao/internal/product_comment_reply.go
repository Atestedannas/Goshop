// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductCommentReplyDao is the data access object for the table product_comment_reply.
type ProductCommentReplyDao struct {
	table    string                     // table is the underlying table name of the DAO.
	group    string                     // group is the database configuration group name of the current DAO.
	columns  ProductCommentReplyColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler         // handlers for customized model modification.
}

// ProductCommentReplyColumns defines and stores column names for the table product_comment_reply.
type ProductCommentReplyColumns struct {
	CommentReplyId      string // 评论回复编号
	CommentId           string // 评论编号
	UserId              string // 评论编号
	UserName            string // 买家评论者姓名
	UserIdTo            string // 回复用户
	UserNameTo          string // 回复用户名称
	CommentReplyContent string // 评论回复内容
	CommentReplyTime    string // 评论回复时间
	CommentReplyEnable  string // 允许显示
	CommentReplyIsadmin string // 管理员评价
}

// productCommentReplyColumns holds the columns for the table product_comment_reply.
var productCommentReplyColumns = ProductCommentReplyColumns{
	CommentReplyId:      "comment_reply_id",
	CommentId:           "comment_id",
	UserId:              "user_id",
	UserName:            "user_name",
	UserIdTo:            "user_id_to",
	UserNameTo:          "user_name_to",
	CommentReplyContent: "comment_reply_content",
	CommentReplyTime:    "comment_reply_time",
	CommentReplyEnable:  "comment_reply_enable",
	CommentReplyIsadmin: "comment_reply_isadmin",
}

// NewProductCommentReplyDao creates and returns a new DAO object for table data access.
func NewProductCommentReplyDao(handlers ...gdb.ModelHandler) *ProductCommentReplyDao {
	return &ProductCommentReplyDao{
		group:    "default",
		table:    "product_comment_reply",
		columns:  productCommentReplyColumns,
		handlers: handlers,
	}
}

// DB ...
func (dao *ProductCommentReplyDao) DB() gdb.DB                          { return g.DB(dao.group) }
func (dao *ProductCommentReplyDao) Table() string                       { return dao.table }
func (dao *ProductCommentReplyDao) Columns() ProductCommentReplyColumns { return dao.columns }
func (dao *ProductCommentReplyDao) Group() string                       { return dao.group }

// Ctx creates and returns a Model for the current DAO.
func (dao *ProductCommentReplyDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *ProductCommentReplyDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
