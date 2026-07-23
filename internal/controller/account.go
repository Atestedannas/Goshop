package controller

import (
	"context"
	"github.com/gogf/gf/v2/util/gconv"
	v1 "goshop/api"
	"goshop/internal/service"
)

type CAccount struct {
}

func NewAccount() *CAccount {
	return &CAccount{}

}

func (c *CAccount) GetBalance(ctx context.Context, req *v1.AccountGetBalanceReq) (res *v1.AccountGetBalanceRes, err error) {
	account, err := service.Account().GetBalance(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	return &v1.AccountGetBalanceRes{
		UserId:        account.UserId,
		Balance:       account.Balance,
		FrozenBalance: account.FrozenBalance,
		Points:        account.Points,
	}, nil

}

func (c *CAccount) Recharge(ctx context.Context, req *v1.AccountRechargeReq) (res *v1.AccountRechargeRes, err error) {

	account, err := service.Account().Recharge(ctx, req.UserId, req.Amount, req.Remark)
	if err != nil {
		return nil, err
	}
	// 充值前余额 = 充值后余额 - 充值金额
	before := account.Balance - req.Amount
	return &v1.AccountRechargeRes{
		Balance:      before,
		BalanceAfter: account.Balance,
	}, nil
}

func (c *CAccount) Consume(ctx context.Context, req *v1.AccountConsumeReq) (res *v1.AccountConsumeRes, err error) {

	account, err := service.Account().Consume(ctx, req.UserId, req.Amount, req.Remark)
	if err != nil {
		return nil, err
	}
	// 消费前余额 = 消费后余额 + 消费金额
	before := account.Balance + req.Amount
	return &v1.AccountConsumeRes{
		Balance:      before,
		BalanceAfter: account.Balance,
	}, nil
}

func (c *CAccount) GetLogs(ctx context.Context, req *v1.AccountGetLogsReq) (res *v1.AccountGetLogsRes, err error) {

	logs, total, err := service.Account().GetLogs(ctx, req.UserId, req.Page, req.Size)
	if err != nil {
		return nil, err
	}

	items := make([]v1.AccountLogItem, 0, len(logs))
	for _, log := range logs {
		items = append(items, v1.AccountLogItem{
			LogId:        log.LogId,
			UserId:       log.UserId,
			Type:         log.Type,
			Amount:       log.Amount,
			BalanceAfter: log.BalanceAfter,
			Remark:       log.Remark,
			CreatedAt:    gconv.String(log.CreatedAt),
		})
	}

	return &v1.AccountGetLogsRes{
		List:  items,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil

}
