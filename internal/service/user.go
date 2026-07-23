package service

import (
	"context"
	"goshop/internal/model/entity"
)

type SUser interface {
	Login(ctx context.Context, userName string, pwd string) (*entity.UserBase, string, error)
	Register(ctx context.Context, userName string, pwd string) (uint, error)
	Info(ctx context.Context) (*entity.UserBase, error)
}

var localUser SUser

func User() SUser {
	if localUser == nil {
		panic("implement not found for interface SUser")
	}
	return localUser
}
func RegisterUser(i SUser) {
	localUser = i
}
