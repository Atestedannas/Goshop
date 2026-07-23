// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// UserMessage is the golang structure for table user_message.
type UserMessage struct {
	MessageId         uint   `json:"messageId"         orm:"message_id"          ` // 消息编号
	MessageParentId   uint   `json:"messageParentId"   orm:"message_parent_id"   ` // 上级编号
	UserId            uint   `json:"userId"            orm:"user_id"             ` // 所属用户:发送/接收者
	UserNickname      string `json:"userNickname"      orm:"user_nickname"       ` // 用户昵称
	MessageKind       int    `json:"messageKind"       orm:"message_kind"        ` // 消息种类:1-发送;2-接收
	UserOtherId       uint   `json:"userOtherId"       orm:"user_other_id"       ` // 相关用户
	UserOtherNickname string `json:"userOtherNickname" orm:"user_other_nickname" ` // 相关昵称
	MessageTitle      string `json:"messageTitle"      orm:"message_title"       ` // 消息标题
	MessageContent    string `json:"messageContent"    orm:"message_content"     ` // 消息内容
	MessageTime       int64  `json:"messageTime"       orm:"message_time"        ` // 发送时间
	MessageIsRead     int    `json:"messageIsRead"     orm:"message_is_read"     ` // 是否读取:0-未读;1-已读
	MessageIsDelete   int    `json:"messageIsDelete"   orm:"message_is_delete"   ` // 是否删除:0-正常;1-删除
	MessageType       int    `json:"messageType"       orm:"message_type"        ` // 消息类型:1-系统;2-用户
	MessageCat        string `json:"messageCat"        orm:"message_cat"         ` // 消息分类:text/img/video/file
	MessageDataType   int    `json:"messageDataType"   orm:"message_data_type"   ` // 数据分类:0-默认;1-公告;2-订单;3-商品
	MessageDataId     string `json:"messageDataId"     orm:"message_data_id"     ` // 消息数据:商品编号|订单编号
	MessageLength     int    `json:"messageLength"     orm:"message_length"      ` // 消息长度
	MessageW          uint   `json:"messageW"          orm:"message_w"           ` // 图片宽度
	MessageH          uint   `json:"messageH"          orm:"message_h"           ` // 图片高度
}
