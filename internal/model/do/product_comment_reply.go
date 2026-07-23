// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductCommentReply is the golang structure of table product_comment_reply for DAO operations like Where/Data.
type ProductCommentReply struct {
	g.Meta              `orm:"table:product_comment_reply, do:true"`
	CommentReplyId      any // 评论回复编号
	CommentId           any // 评论编号
	UserId              any // 评论编号
	UserName            any // 买家评论者姓名
	UserIdTo            any // 回复用户
	UserNameTo          any // 回复用户名称
	CommentReplyContent any // 评论回复内容
	CommentReplyTime    any // 评论回复时间
	CommentReplyEnable  any // 允许显示
	CommentReplyIsadmin any // 管理员评价
}
