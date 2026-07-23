package service

import (
	"context"
	"goshop/internal/model/entity"
)

type SAccount interface {
	GetBalance(ctx context.Context, userId uint) (*entity.UserAccount, error)
	Recharge(ctx context.Context, userId uint, amount float64, remark string) (*entity.UserAccount, error)
	Consume(ctx context.Context, userId uint, amount float64, remark string) (*entity.UserAccount, error)
	GetLogs(ctx context.Context, userId uint, page, size int) ([]entity.AccountLog, int, error)
}

var localAccount SAccount

func Account() SAccount {
	if localAccount == nil {
		{
			panic("implement not found for interface IProduct") // ✅ 有保护
		}
	}
	return localAccount
}

func RegisterAccount(i SAccount) {
	localAccount = i
}
