// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserMessageDao is the data access object for the table user_message.
type UserMessageDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserMessageColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserMessageColumns defines and stores column names for the table user_message.
type UserMessageColumns struct {
	MessageId         string // 消息编号
	MessageParentId   string // 上级编号
	UserId            string // 所属用户:发送/接收者
	UserNickname      string // 用户昵称
	MessageKind       string // 消息种类:1-发送;2-接收
	UserOtherId       string // 相关用户
	UserOtherNickname string // 相关昵称
	MessageTitle      string // 消息标题
	MessageContent    string // 消息内容
	MessageTime       string // 发送时间
	MessageIsRead     string // 是否读取:0-未读;1-已读
	MessageIsDelete   string // 是否删除:0-正常;1-删除
	MessageType       string // 消息类型:1-系统;2-用户
	MessageCat        string // 消息分类:text/img/video/file
	MessageDataType   string // 数据分类:0-默认;1-公告;2-订单;3-商品
	MessageDataId     string // 消息数据:商品编号|订单编号
	MessageLength     string // 消息长度
	MessageW          string // 图片宽度
	MessageH          string // 图片高度
}

// userMessageColumns holds the columns for the table user_message.
var userMessageColumns = UserMessageColumns{
	MessageId:         "message_id",
	MessageParentId:   "message_parent_id",
	UserId:            "user_id",
	UserNickname:      "user_nickname",
	MessageKind:       "message_kind",
	UserOtherId:       "user_other_id",
	UserOtherNickname: "user_other_nickname",
	MessageTitle:      "message_title",
	MessageContent:    "message_content",
	MessageTime:       "message_time",
	MessageIsRead:     "message_is_read",
	MessageIsDelete:   "message_is_delete",
	MessageType:       "message_type",
	MessageCat:        "message_cat",
	MessageDataType:   "message_data_type",
	MessageDataId:     "message_data_id",
	MessageLength:     "message_length",
	MessageW:          "message_w",
	MessageH:          "message_h",
}

// NewUserMessageDao creates and returns a new DAO object for table data access.
func NewUserMessageDao(handlers ...gdb.ModelHandler) *UserMessageDao {
	return &UserMessageDao{
		group:    "default",
		table:    "user_message",
		columns:  userMessageColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserMessageDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserMessageDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserMessageDao) Columns() UserMessageColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserMessageDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserMessageDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserMessageDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
