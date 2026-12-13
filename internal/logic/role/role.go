package role

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"goshop/api"
	"goshop/internal/logic/rbac"
	"goshop/internal/logic/sysmenu"
	"goshop/internal/service"
)

type sRole struct{}

func init() {
	service.RegisterRole(&sRole{})
}

var roleCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)

type roleRow struct {
	RoleId      uint   `orm:"role_id"`
	RoleCode    string `orm:"role_code"`
	RoleName    string `orm:"role_name"`
	DataScope   int    `orm:"data_scope"`
	DeptId      uint   `orm:"dept_id"`
	Description string `orm:"description"`
	IsBuiltin   int    `orm:"is_builtin"`
	Sort        int    `orm:"sort"`
	Status      int    `orm:"status"`
	CreatedTime int64  `orm:"created_time"`
	MenuCount   int    `orm:"menu_count"`
	UserCount   int    `orm:"user_count"`
}

func toItem(r roleRow) api.RoleItem {
	return api.RoleItem{
		RoleId:      r.RoleId,
		RoleCode:    r.RoleCode,
		RoleName:    r.RoleName,
		DataScope:   r.DataScope,
		DeptId:      r.DeptId,
		Description: r.Description,
		IsBuiltin:   r.IsBuiltin,
		Sort:        r.Sort,
		Status:      r.Status,
		MenuCount:   r.MenuCount,
		UserCount:   r.UserCount,
		CreatedTime: r.CreatedTime,
	}
}

const roleFields = `r.role_id,r.role_code,r.role_name,r.data_scope,r.dept_id,
r.description,r.is_builtin,r.sort,r.status,r.created_time,
(SELECT COUNT(*) FROM sys_role_menu rm WHERE rm.role_id=r.role_id) AS menu_count,
(SELECT COUNT(*) FROM sys_user_role ur WHERE ur.role_id=r.role_id) AS user_count`

func findById(ctx context.Context, roleId uint) (*roleRow, error) {
	if roleId == 0 {
		return nil, gerror.New("角色ID不能为空")
	}
	var row roleRow
	err := g.DB().Model("sys_role r").Ctx(ctx).
		Fields(roleFields).Where("r.role_id", roleId).Scan(&row)
	if err != nil {
		return nil, err
	}
	if row.RoleId == 0 {
		return nil, gerror.New("角色不存在")
	}
	return &row, nil
}

func validateScope(scope int, deptId uint) error {
	if scope < 1 || scope > 4 {
		return gerror.New("数据范围只能是 1全部/2本部门/3仅本人/4自定义")
	}
	if scope == 4 && deptId == 0 {
		return gerror.New("自定义数据范围必须指定部门")
	}
	return nil
}

func (s *sRole) GetList(ctx context.Context, page, size int) ([]api.RoleItem, int, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 10
	}
	m := g.DB().Model("sys_role r").Ctx(ctx).Fields(roleFields)
	total, err := m.Clone().Count()
	if err != nil {
		return nil, 0, err
	}
	var rows []roleRow
	if err := m.Order("r.sort ASC, r.role_id ASC").Limit((page-1)*size, size).Scan(&rows); err != nil {
		return nil, 0, err
	}
	out := make([]api.RoleItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, toItem(r))
	}
	return out, total, nil
}

func (s *sRole) Detail(ctx context.Context, roleId uint) (*api.RoleItem, error) {
	row, err := findById(ctx, roleId)
	if err != nil {
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

func (s *sRole) Create(ctx context.Context, roleCode, roleName string, dataScope int, deptId uint, description string, sort int) (uint, error) {
	roleCode = strings.ToLower(strings.TrimSpace(roleCode))
	roleName = strings.TrimSpace(roleName)
	if !roleCodePattern.MatchString(roleCode) {
		return 0, gerror.New("角色编码只能由小写字母、数字和下划线组成，且以字母开头")
	}
	if roleName == "" {
		return 0, gerror.New("角色名不能为空")
	}
	if err := validateScope(dataScope, deptId); err != nil {
		return 0, err
	}
	switch roleCode {
	case "admin", "super_admin", "user", "member":
		return 0, gerror.New("内置角色编码不能重复创建")
	}
	n, err := g.DB().Model("sys_role").Ctx(ctx).Where("role_code", roleCode).Count()
	if err != nil {
		return 0, err
	}
	if n > 0 {
		return 0, gerror.Newf("角色编码 %s 已存在", roleCode)
	}
	now := time.Now().Unix()
	id, err := g.DB().Model("sys_role").Ctx(ctx).Data(g.Map{
		"role_code":    roleCode,
		"role_name":    roleName,
		"data_scope":   dataScope,
		"dept_id":      deptId,
		"description":  description,
		"sort":         sort,
		"is_builtin":   0,
		"status":       1,
		"created_time": now,
		"updated_time": now,
	}).InsertAndGetId()
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

func (s *sRole) Update(ctx context.Context, roleId uint, roleName string, dataScope int, deptId uint, description string, sort int) error {
	var err error
	if _, err = findById(ctx, roleId); err != nil {
		return err
	}
	if err = validateScope(dataScope, deptId); err != nil {
		return err
	}
	_, err = g.DB().Model("sys_role").Ctx(ctx).Where("role_id", roleId).Data(g.Map{
		"role_name":    strings.TrimSpace(roleName),
		"data_scope":   dataScope,
		"dept_id":      deptId,
		"description":  description,
		"sort":         sort,
		"updated_time": time.Now().Unix(),
	}).Update()
	return err
}

func (s *sRole) Delete(ctx context.Context, roleId uint) error {
	row, err := findById(ctx, roleId)
	if err != nil {
		return err
	}
	if row.IsBuiltin == 1 {
		return gerror.New("内置角色禁止删除")
	}
	if err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model("sys_role_menu").Where("role_id", roleId).Delete(); err != nil {
			return err
		}
		if _, err := tx.Model("sys_user_role").Where("role_id", roleId).Delete(); err != nil {
			return err
		}
		if _, err := tx.Model("sys_role").Where("role_id", roleId).Delete(); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	// 事务提交后清缓存 + 重建策略
	_ = rbac.InvalidateRolePerm(roleId)
	return rbac.Reload()
}

func (s *sRole) GetPermList(ctx context.Context, roleId uint) ([]uint, []api.SysMenuSimple, error) {
	if _, err := findById(ctx, roleId); err != nil {
		return nil, nil, err
	}
	ids := rbac.RoleMenuIds(roleId)
	if len(ids) == 0 {
		return []uint{}, []api.SysMenuSimple{}, nil
	}
	var rows []rbac.Menu
	if err := g.DB().Model("sys_menu").Ctx(ctx).
		WhereIn("menu_id", ids).Order("sort ASC, menu_id ASC").Scan(&rows); err != nil {
		return nil, nil, err
	}
	return ids, sysmenu.ToSimples(rows), nil
}

func (s *sRole) AssignPerm(ctx context.Context, roleId uint, menuIds []uint) error {
	row, err := findById(ctx, roleId)
	if err != nil {
		return err
	}
	if row.IsBuiltin == 1 {
		return gerror.New("内置角色权限由系统策略维护，禁止修改")
	}
	// 校验 menu_id 全部存在，防止脏关联
	if len(menuIds) > 0 {
		n, err := g.DB().Model("sys_menu").Ctx(ctx).WhereIn("menu_id", menuIds).Count()
		if err != nil {
			return err
		}
		if int(n) != len(dedup(menuIds)) {
			return gerror.New("存在无效的菜单/权限资源ID")
		}
	}
	return rbac.AssignRoleMenus(roleId, menuIds)
}

func (s *sRole) GetPermOptions(ctx context.Context) ([]api.SysMenuSimple, error) {
	return sysmenu.ToSimples(rbac.MenuTreeForUser(0)), nil
}

func dedup(ids []uint) []uint {
	seen := make(map[uint]struct{}, len(ids))
	out := make([]uint, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
