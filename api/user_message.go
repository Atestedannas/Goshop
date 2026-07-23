package api

import "github.com/gogf/gf/v2/frame/g"

// UserMessage 用户消息 API
type UserMessage struct {
	List      UserMessageListReq
	ListRes   UserMessageListRes
	Read      UserMessageReadReq
	ReadRes   UserMessageReadRes
	Remove    UserMessageRemoveReq
	RemoveRes UserMessageRemoveRes
}

// --- 列表 ---
type UserMessageListReq struct {
	g.Meta `path:"/api/user/message/list" method:"GET" tags:"用户消息"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"20"`
}

type UserMessageListRes struct {
	Items []UserMessageItem `json:"items"`
	Total int               `json:"total"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
}

type UserMessageItem struct {
	MessageId         uint   `json:"messageId"`
	UserId            uint   `json:"userId"`
	UserNickname      string `json:"userNickname"`
	MessageKind       uint   `json:"messageKind"`
	UserOtherId       uint   `json:"userOtherId"`
	UserOtherNickname string `json:"userOtherNickname"`
	MessageTitle      string `json:"messageTitle"`
	MessageContent    string `json:"messageContent"`
	MessageTime       uint64 `json:"messageTime"`
	MessageIsRead     int    `json:"messageIsRead"`
	MessageType       uint   `json:"messageType"`
	MessageCat        string `json:"messageCat"`
	MessageDataType   uint   `json:"messageDataType"`
	MessageDataId     string `json:"messageDataId"`
}

// --- 标记已读 ---
type UserMessageReadReq struct {
	g.Meta    `path:"/api/user/message/read" method:"POST" tags:"用户消息"`
	MessageId uint `json:"messageId" v:"required#消息ID不能为空"`
}

type UserMessageReadRes struct{}

// --- 删除 ---
type UserMessageRemoveReq struct {
	g.Meta    `path:"/api/user/message/remove" method:"POST" tags:"用户消息"`
	MessageId uint `json:"messageId" v:"required#消息ID不能为空"`
}

type UserMessageRemoveRes struct{}
