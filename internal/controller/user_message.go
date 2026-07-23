package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserMessage struct{}

func NewUserMessage() *cUserMessage { return &cUserMessage{} }

func (c *cUserMessage) List(ctx context.Context, req *api.UserMessageListReq) (res *api.UserMessageListRes, err error) {
	return service.UserMessage().List(ctx, req)
}
func (c *cUserMessage) Read(ctx context.Context, req *api.UserMessageReadReq) (res *api.UserMessageReadRes, err error) {
	return service.UserMessage().Read(ctx, req)
}
func (c *cUserMessage) Remove(ctx context.Context, req *api.UserMessageRemoveReq) (res *api.UserMessageRemoveRes, err error) {
	return service.UserMessage().Remove(ctx, req)
}
