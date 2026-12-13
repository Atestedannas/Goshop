package controller

import (
	"context"
	v1 "goshop/api"
	"goshop/internal/service"
)

type cRole struct{}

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
	id, err := service.Role().Create(ctx, req.RoleCode, req.RoleName, req.DataScope, req.DeptId, req.Description, req.Sort)
	if err != nil {
		return nil, err
	}
	return &v1.RoleCreateRes{RoleId: id}, nil
}

func (c *cRole) Update(ctx context.Context, req *v1.RoleUpdateReq) (res *v1.RoleUpdateRes, err error) {
	if err := service.Role().Update(ctx, req.Id, req.RoleName, req.DataScope, req.DeptId, req.Description, req.Sort); err != nil {
		return nil, err
	}
	return &v1.RoleUpdateRes{}, nil
}

func (c *cRole) Delete(ctx context.Context, req *v1.RoleDeleteReq) (res *v1.RoleDeleteRes, err error) {
	if err := service.Role().Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.RoleDeleteRes{}, nil
}

func (c *cRole) PermList(ctx context.Context, req *v1.RolePermListReq) (res *v1.RolePermListRes, err error) {
	ids, menus, err := service.Role().GetPermList(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.RolePermListRes{MenuIds: ids, Menus: menus}, nil
}

func (c *cRole) Assign(ctx context.Context, req *v1.RoleAssignReq) (res *v1.RoleAssignRes, err error) {
	if err := service.Role().AssignPerm(ctx, req.Id, req.MenuIds); err != nil {
		return nil, err
	}
	return &v1.RoleAssignRes{}, nil
}
