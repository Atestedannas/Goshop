package user_role

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"goshop/internal/service"
)

type sUserRole struct{}

func init() {
	service.RegisterUserRole(&sUserRole{})
}

func (s *sUserRole) GetRoles(ctx context.Context, userId uint) ([]string, error) {
	return nil, gerror.New("角色分配模块尚未完成")
}

func (s *sUserRole) Assign(ctx context.Context, userId, roleId uint) error {
	return gerror.New("角色分配模块尚未完成")
}

func (s *sUserRole) Remove(ctx context.Context, userId, roleId uint) error {
	return gerror.New("角色分配模块尚未完成")
}
