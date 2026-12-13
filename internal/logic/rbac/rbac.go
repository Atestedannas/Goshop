package rbac

import (
	"bufio"
	"database/sql"
	"errors"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/casbin/casbin/v3"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

// ============================================================
// 统一权限内核
//
// 权限唯一数据源：sys_role / sys_menu / sys_role_menu / sys_user_role
// Casbin 只做执行引擎：把 sys_menu.service_url + service_method 转成 p 策略，
// 把 sys_user_role 转成 g 策略。CSV 仅保留内置角色层级（继承关系）。
//
// 兼容：CheckPermission / HasRole / UserRoles / RolePermissions /
//       AllPermissions 保持旧签名，既有业务代码无需改动。
// ============================================================

const (
	defaultRole = "user"
	ModelFile   = "manifest/config/rbac_model.conf"
	PolicyFile  = "manifest/config/rbac_policy.csv"
)

var (
	enforcer     *casbin.Enforcer
	enforcerOnce sync.Once
	mu           sync.RWMutex
)

// Permission 一条 (path, method) 权限，供旧角色接口返回。
type Permission struct {
	Path   string
	Method string
}

// Menu 权限资源节点（sys_menu 行）。
type Menu struct {
	MenuId        uint   `orm:"menu_id"`
	ParentId      uint   `orm:"parent_id"`
	MenuType      uint   `orm:"menu_type"`
	MenuName      string `orm:"menu_name"`
	PermCode      string `orm:"perm_code"`
	ServiceUrl    string `orm:"service_url"`
	ServiceMethod string `orm:"service_method"`
	RoutePath     string `orm:"route_path"`
	Component     string `orm:"component"`
	Icon          string `orm:"icon"`
	Sort          int    `orm:"sort"`
	Visible       int    `orm:"visible"`
	Children      []Menu `orm:"-" json:"children,omitempty"`
}

// InitEnforcer 初始化 Casbin，并从 sys_* 加载全部策略。
func InitEnforcer() error {
	var initErr error
	enforcerOnce.Do(func() {
		e, err := casbin.NewEnforcer(ModelFile)
		if err != nil {
			g.Log().Errorf(nil, "Casbin 初始化失败: %v", err)
			initErr = err
			return
		}
		enforcer = e
		if err := loadFromSys(); err != nil {
			g.Log().Warningf(nil, "加载 sys_* 权限策略失败: %v", err)
		}
		policies, _ := e.GetPolicy()
		g.Log().Info(nil, "权限内核初始化成功, 策略数:", len(policies))
	})
	return initErr
}

// loadFromSys 重新构建 Casbin 内存策略。
// 调用方必须持有 mu 写锁，或在 InitEnforcer 单线程阶段调用。
func loadFromSys() error {
	if enforcer == nil {
		return gerror.New("RBAC 未初始化")
	}
	ctx := gctx.New()

	// 1. 内置角色继承（CSV 中 g 策略的 subject 段，数字 userId 由 sys_user_role 提供）
	if f, err := os.Open(PolicyFile); err == nil {
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.Split(line, ",")
			if len(parts) < 3 || strings.TrimSpace(parts[0]) != "g" {
				continue
			}
			sub := strings.TrimSpace(parts[1])
			role := strings.TrimSpace(parts[2])
			if sub == "" || role == "" {
				continue
			}
			if _, err := strconv.ParseUint(sub, 10, 64); err == nil {
				continue // 数字 subject 由 sys_user_role 负责
			}
			_, _ = enforcer.AddGroupingPolicy(sub, role)
		}
		_ = f.Close()
	}

	// 2. p 策略：sys_menu.service_url + service_method，按角色授权
	var perms []struct {
		RoleCode string `orm:"role_code"`
		Url      string `orm:"service_url"`
		Method   string `orm:"service_method"`
	}
	err := g.DB().Model("sys_role_menu rm").Ctx(ctx).
		LeftJoin("sys_role r", "r.role_id=rm.role_id").
		LeftJoin("sys_menu m", "m.menu_id=rm.menu_id").
		Fields("r.role_code, m.service_url, m.service_method").
		Where("r.status", 1).Where("m.status", 1).
		Where("m.service_url<>''").
		Scan(&perms)
	if err != nil {
		return gerror.Wrap(err, "读取 sys_menu 权限策略失败")
	}
	for _, p := range perms {
		if p.RoleCode == "" || p.Url == "" || p.Method == "" {
			continue
		}
		_, _ = enforcer.AddPolicy(p.RoleCode, p.Url, p.Method)
	}

	// 3. g 策略：sys_user_role → userId 继承角色
	var binds []struct {
		UserId   uint   `orm:"user_id"`
		RoleCode string `orm:"role_code"`
	}
	if err := g.DB().Model("sys_user_role ur").Ctx(ctx).
		LeftJoin("sys_role r", "r.role_id=ur.role_id").
		Fields("ur.user_id, r.role_code").
		Where("r.status", 1).
		Scan(&binds); err != nil {
		return gerror.Wrap(err, "读取 sys_user_role 失败")
	}
	for _, b := range binds {
		if b.UserId == 0 || b.RoleCode == "" {
			continue
		}
		_, _ = enforcer.AddGroupingPolicy(strconv.FormatUint(uint64(b.UserId), 10), b.RoleCode)
	}
	return nil
}

// Reload 重建全部内存策略并清空权限缓存，admin 分配权限后立即生效。
func Reload() error {
	mu.Lock()
	defer mu.Unlock()
	if enforcer == nil {
		return gerror.New("RBAC 未初始化，拒绝重载")
	}
	if err := enforcer.LoadPolicy(); err != nil {
		return gerror.Wrap(err, "重载 Casbin 策略失败")
	}
	if err := loadFromSys(); err != nil {
		return err
	}
	ClearAllPermCache()
	ClearPermCodeCache()
	return nil
}

// resolveSubject 把 userId 解析成 Casbin subject。
// 无显式角色映射的数字 userId 回落到 user，保证新注册用户能访问个人业务。
func resolveSubject(userId string) string {
	if enforcer == nil {
		return userId
	}
	uid := strings.TrimSpace(userId)
	if uid == "" {
		return defaultRole
	}
	roles, _ := enforcer.GetRolesForUser(uid)
	if len(roles) > 0 {
		return uid
	}
	if _, err := strconv.ParseUint(uid, 10, 64); err == nil {
		return defaultRole
	}
	return uid
}

// CheckPermission 校验用户对接口 (path, method) 的权限。
// enforcer 未初始化时 fail-closed，避免鉴权被绕过。
func CheckPermission(userId, obj, act string) (bool, error) {
	mu.RLock()
	defer mu.RUnlock()
	if enforcer == nil {
		return false, gerror.New("RBAC 未初始化，拒绝访问")
	}
	return enforcer.Enforce(resolveSubject(userId), obj, act)
}

// HasRole 判断用户是否拥有某角色（含继承链）。
func HasRole(userId, role string) bool {
	mu.RLock()
	defer mu.RUnlock()
	if enforcer == nil || userId == "" || role == "" {
		return false
	}
	return hasRoleRecursive(userId, role, 0)
}

func hasRoleRecursive(user, role string, depth int) bool {
	if depth > 8 {
		return false
	}
	roles, _ := enforcer.GetRolesForUser(user)
	for _, r := range roles {
		if r == role {
			return true
		}
		if hasRoleRecursive(r, role, depth+1) {
			return true
		}
	}
	return false
}

// UserRoles 返回用户直接拥有的角色（旧接口兼容）。
func UserRoles(userId string) []string {
	mu.RLock()
	defer mu.RUnlock()
	if enforcer == nil {
		return nil
	}
	roles, _ := enforcer.GetRolesForUser(userId)
	return roles
}

// roleMenusFromSys 读取指定角色绑定的 (path, method)。
func roleMenusFromSys(roleCode string) []Permission {
	out := make([]Permission, 0)
	ctx := gctx.New()
	var rows []struct {
		Url    string `orm:"service_url"`
		Method string `orm:"service_method"`
	}
	err := g.DB().Model("sys_role_menu rm").Ctx(ctx).
		LeftJoin("sys_role r", "r.role_id=rm.role_id").
		LeftJoin("sys_menu m", "m.menu_id=rm.menu_id").
		Fields("m.service_url, m.service_method").
		Where("r.role_code", roleCode).
		Where("m.service_url<>''").
		Scan(&rows)
	if errors.Is(err, sql.ErrNoRows) {
		return out
	}
	if err != nil {
		g.Log().Warningf(ctx, "读取角色 %s 权限失败: %v", roleCode, err)
		return out
	}
	seen := make(map[string]struct{})
	for _, r := range rows {
		key := r.Url + "|" + r.Method
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, Permission{Path: r.Url, Method: r.Method})
	}
	return out
}

// RolePermissions 返回指定角色已分配的路径+方法。
func RolePermissions(roleCode string) []Permission {
	return roleMenusFromSys(roleCode)
}

// AllPermissions 返回系统全部可分配权限（去重）。
func AllPermissions() []Permission {
	out := make([]Permission, 0)
	ctx := gctx.New()
	var rows []struct {
		Url    string `orm:"service_url"`
		Method string `orm:"service_method"`
	}
	if err := g.DB().Model("sys_menu").Ctx(ctx).
		Fields("service_url, service_method").
		Where("service_url<>''").Where("status", 1).
		Scan(&rows); err != nil {
		return out
	}
	seen := make(map[string]struct{})
	for _, r := range rows {
		key := r.Url + "|" + r.Method
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, Permission{Path: r.Url, Method: r.Method})
	}
	return out
}
