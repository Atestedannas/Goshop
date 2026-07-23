// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// UserMessage is the golang structure of table user_message for DAO operations like Where/Data.
type UserMessage struct {
	g.Meta            `orm:"table:user_message, do:true"`
	MessageId         any // 消息编号
	MessageParentId   any // 上级编号
	UserId            any // 所属用户:发送/接收者
	UserNickname      any // 用户昵称
	MessageKind       any // 消息种类:1-发送;2-接收
	UserOtherId       any // 相关用户
	UserOtherNickname any // 相关昵称
	MessageTitle      any // 消息标题
	MessageContent    any // 消息内容
	MessageTime       any // 发送时间
	MessageIsRead     any // 是否读取:0-未读;1-已读
	MessageIsDelete   any // 是否删除:0-正常;1-删除
	MessageType       any // 消息类型:1-系统;2-用户
	MessageCat        any // 消息分类:text/img/video/file
	MessageDataType   any // 数据分类:0-默认;1-公告;2-订单;3-商品
	MessageDataId     any // 消息数据:商品编号|订单编号
	MessageLength     any // 消息长度
	MessageW          any // 图片宽度
	MessageH          any // 图片高度
}
