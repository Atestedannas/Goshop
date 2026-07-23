package controller

import (
	"context"
	v1 "goshop/api"
	"goshop/internal/service"
)

type cRole struct {
}

func NewRole() *cRole {
	return &cRole{}
}

func (c *cRole) List(ctx context.Context, req *v1.RoleListReq) (res *v1.RoleListRes, err error) {
	list, total, err := service.Role().GetList(ctx, req.Page, req.Size)
	if err != nil {
		return nil, err
	}
	return &v1.RoleListRes{List: list, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (c *cRole) Detail(ctx context.Context, req *v1.RoleDetailReq) (res *v1.RoleDetailRes, err error) {
	item, err := service.Role().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.RoleDetailRes{Item: *item}, nil
}

func (c *cRole) Create(ctx context.Context, req *v1.RoleCreateReq) (res *v1.RoleCreateRes, err error) {
	id, err := service.Role().Create(ctx, req.RoleName, req.Description)
	if err != nil {
		return nil, err
	}
	return &v1.RoleCreateRes{RoleId: id}, nil
}

func (c *cRole) Update(ctx context.Context, req *v1.RoleUpdateReq) (res *v1.RoleUpdateRes, err error) {
	err = service.Role().Update(ctx, req.Id, req.RoleName, req.Description)
	if err != nil {
		return nil, err
	}
	return &v1.RoleUpdateRes{}, nil
}

func (c *cRole) Delete(ctx context.Context, req *v1.RoleDeleteReq) (res *v1.RoleDeleteRes, err error) {
	err = service.Role().Delete(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.RoleDeleteRes{}, nil
}

func (c *cRole) PermList(ctx context.Context, req *v1.RolePermListReq) (res *v1.RolePermListRes, err error) {
	list, err := service.Role().GetPermList(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.RolePermListRes{List: list}, nil
}

func (c *cRole) Assign(ctx context.Context, req *v1.RoleAssignReq) (res *v1.RoleAssignRes, err error) {
	err = service.Role().AssignPerm(ctx, req.Id, req.Perms)
	if err != nil {
		return nil, err
	}
	return &v1.RoleAssignRes{}, nil
}

// PermOptions 获取系统所有可分配的路由权限目录
func (c *cRole) PermOptions(ctx context.Context, req *v1.RolePermOptReq) (res *v1.RolePermOptRes, err error) {
	list, err := service.Role().GetPermOptions(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.RolePermOptRes{List: list}, nil
}
