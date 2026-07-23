package service

import (
	"context"
	"goshop/api"
)

type IUserMessage interface {
	List(ctx context.Context, req *api.UserMessageListReq) (res *api.UserMessageListRes, err error)
	Read(ctx context.Context, req *api.UserMessageReadReq) (res *api.UserMessageReadRes, err error)
	Remove(ctx context.Context, req *api.UserMessageRemoveReq) (res *api.UserMessageRemoveRes, err error)
}

var localUserMessage IUserMessage

func UserMessage() IUserMessage {
	if localUserMessage == nil {
		panic("implement not found for IUserMessage")
	}
	return localUserMessage
}

func RegisterUserMessage(i IUserMessage) {
	localUserMessage = i
}
