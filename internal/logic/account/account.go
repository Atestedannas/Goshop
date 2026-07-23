package account

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"goshop/internal/dao"
	"goshop/internal/model/entity"
	"goshop/internal/service"
)

type sAccount struct{}

func init() {
	service.RegisterAccount(&sAccount{})

}

// GetBalance 查询账户余额
func (s *sAccount) GetBalance(ctx context.Context, userId uint) (*entity.UserAccount, error) {
	var account entity.UserAccount
	err := dao.UserAccount.Ctx(ctx).Where("user_id", userId).Scan(&account)
	if err != nil {
		return nil, err
	}

	//fixme
	return &account, nil
}

// Recharge 充值：增加余额，写入流水
func (s *sAccount) Recharge(ctx context.Context, userId uint, amount float64, remark string) (*entity.UserAccount, error) {
	err := dao.UserAccount.Transaction(ctx, func(txCtx context.Context, tx gdb.TX) error {
		account, err := s.ensureAccountExists(txCtx, userId)
		if err != nil {
			return err
		}

		newBalance := account.Balance + amount
		_, err = dao.UserAccount.Ctx(txCtx).
			Where("user_id", userId).
			Data(g.Map{"balance": newBalance}).
			Update()
		if err != nil {
			return err
		}

		_, err = dao.AccountLog.Ctx(txCtx).Data(g.Map{
			"user_id":       userId,
			"type":          1,
			"amount":        amount,
			"balance_after": newBalance,
			"remark":        remark,
		}).Insert()
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.GetBalance(ctx, userId)
}

// Consume 消费：扣减余额，余额不足报错，写入流水
func (s *sAccount) Consume(ctx context.Context, userId uint, amount float64, remark string) (*entity.UserAccount, error) {
	err := dao.UserAccount.Transaction(ctx, func(txCtx context.Context, tx gdb.TX) error {
		account, err := s.ensureAccountExists(txCtx, userId)
		if err != nil {
			return err
		}
		if account.Balance < amount {
			return gerror.New("余额不足")
		}

		newBalance := account.Balance - amount
		_, err = dao.UserAccount.Ctx(txCtx).
			Where("user_id", userId).
			Data(g.Map{"balance": newBalance}).
			Update()
		if err != nil {
			return err
		}

		_, err = dao.AccountLog.Ctx(txCtx).Data(g.Map{
			"user_id":       userId,
			"type":          2,
			"amount":        -amount,
			"balance_after": newBalance,
			"remark":        remark,
		}).Insert()
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.GetBalance(ctx, userId)
}

// GetLogs 查询资金流水，按时间倒序分页
func (s *sAccount) GetLogs(ctx context.Context, userId uint, page, size int) ([]entity.AccountLog, int, error) {
	model := dao.AccountLog.Ctx(ctx).Where("user_id", userId)

	total, err := model.Count()
	if err != nil {
		return nil, 0, err
	}

	var logs []entity.AccountLog
	err = model.Order("created_at DESC").Page(page, size).Scan(&logs)
	if err != nil {
		return nil, 0, err
	}
	return logs, total, nil
}

// ensureAccountExists 确保账户存在：查得到直接返回，查不到自动创建
func (s *sAccount) ensureAccountExists(ctx context.Context, userId uint) (*entity.UserAccount, error) {
	var account entity.UserAccount
	err := dao.UserAccount.Ctx(ctx).Where("user_id", userId).Scan(&account)
	if err != nil {
		return nil, err
	}
	if account.UserId == 0 {
		_, err = dao.UserAccount.Ctx(ctx).Data(g.Map{
			"user_id":        userId,
			"balance":        0,
			"frozen_balance": 0,
			"points":         0,
		}).Insert()
		if err != nil {
			return nil, err
		}
		account.UserId = userId
	}
	return &account, nil
}
