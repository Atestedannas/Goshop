// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ProductCommentReply is the golang structure for table product_comment_reply.
type ProductCommentReply struct {
	CommentReplyId      uint64      `json:"commentReplyId"      orm:"comment_reply_id"      ` // 评论回复编号
	CommentId           uint64      `json:"commentId"           orm:"comment_id"            ` // 评论编号
	UserId              uint        `json:"userId"              orm:"user_id"               ` // 评论编号
	UserName            string      `json:"userName"            orm:"user_name"             ` // 买家评论者姓名
	UserIdTo            uint        `json:"userIdTo"            orm:"user_id_to"            ` // 回复用户
	UserNameTo          string      `json:"userNameTo"          orm:"user_name_to"          ` // 回复用户名称
	CommentReplyContent string      `json:"commentReplyContent" orm:"comment_reply_content" ` // 评论回复内容
	CommentReplyTime    *gtime.Time `json:"commentReplyTime"    orm:"comment_reply_time"    ` // 评论回复时间
	CommentReplyEnable  uint        `json:"commentReplyEnable"  orm:"comment_reply_enable"  ` // 允许显示
	CommentReplyIsadmin uint        `json:"commentReplyIsadmin" orm:"comment_reply_isadmin" ` // 管理员评价
}
