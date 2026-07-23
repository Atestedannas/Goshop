package role

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"goshop/api"
	"goshop/internal/model/entity"
	"goshop/internal/service"
)

type sRole struct{}

func init() {
	service.RegisterRole(&sRole{})
}

func (s *sRole) GetList(ctx context.Context, page, size int) (list []entity.Role, total int, err error) {
	err = gerror.New("角色管理模块尚未完成")
	return
}

func (s *sRole) Detail(ctx context.Context, roleId uint) (*entity.Role, error) {
	return nil, gerror.New("角色管理模块尚未完成")
}

func (s *sRole) Create(ctx context.Context, roleName, description string) (uint, error) {
	return 0, gerror.New("角色管理模块尚未完成")
}

func (s *sRole) Update(ctx context.Context, roleId uint, roleName, description string) error {
	return gerror.New("角色管理模块尚未完成")
}

func (s *sRole) Delete(ctx context.Context, roleId uint) error {
	return gerror.New("角色管理模块尚未完成")
}

func (s *sRole) GetPermList(ctx context.Context, roleId uint) ([]api.PermItem, error) {
	return nil, gerror.New("角色管理模块尚未完成")
}

func (s *sRole) AssignPerm(ctx context.Context, roleId uint, perms []api.PermItem) error {
	return gerror.New("角色管理模块尚未完成")
}

func (s *sRole) GetPermOptions(ctx context.Context) ([]api.PermItem, error) {
	return nil, gerror.New("角色管理模块尚未完成")
}
