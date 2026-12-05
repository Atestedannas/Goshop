package rbac

import (
	"strconv"
	"strings"
	"sync"

	"github.com/casbin/casbin/v2"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// 默认角色：任何已登录用户至少拥有 user 角色。
// 管理员/超管通过 rbac_policy.csv 中的 g 策略按 userId 授权。
const defaultRole = "user"

var (
	enforcer     *casbin.Enforcer
	enforcerOnce sync.Once
)

// InitEnforcer 初始化 Casbin Enforcer，仅在首次调用时执行
func InitEnforcer() error {
	var initErr error
	enforcerOnce.Do(func() {
		e, err := casbin.NewEnforcer("manifest/config/rbac_model.conf", "manifest/config/rbac_policy.csv")
		if err != nil {
			g.Log().Errorf(nil, "Casbin 初始化失败: %v", err)
			initErr = err
			return
		}
		enforcer = e
		policies, _ := e.GetPolicy()
		g.Log().Info(nil, "Casbin 初始化成功, 策略数:", len(policies))
	})
	return initErr
}

// resolveSubject 把 userId 解析成 Casbin subject（角色名）。
//
// Casbin 的 g 策略支持两种写法，这里都兼容：
//   - 直接按 userId 映射：g, 1, admin   → subject="1"，继承链由 Casbin 处理
//   - 按角色名映射：g, admin, user
//
// 策略中没有显式映射时，回落到 defaultRole（user），
// 确保新注册用户至少能访问前端个人业务接口。
func resolveSubject(userId string) string {
	if enforcer == nil {
		return userId
	}
	uid := strings.TrimSpace(userId)
	if uid == "" {
		return defaultRole
	}

	// 若该 userId 已被显式授予角色（如 g, 1, admin），直接用 userId 作为 subject，
	// 让 Casbin 通过 g(r.sub, p.sub) 走继承链。
	roles, _ := enforcer.GetRolesForUser(uid)
	if len(roles) > 0 {
		return uid
	}

	// 数字 userId 且无任何显式角色 → 默认 user
	if _, err := strconv.ParseUint(uid, 10, 64); err == nil {
		return defaultRole
	}

	// 非数字（理论上不会出现，Auth 注入的是 uint）→ 原样透传
	return uid
}

// CheckPermission 检查用户对资源是否有操作权限。
//
// 安全约定：enforcer 未初始化时拒绝访问（fail-closed），
// 避免配置错误导致所有鉴权被绕过。
func CheckPermission(userId, obj, act string) (bool, error) {
	if enforcer == nil {
		return false, gerror.New("RBAC 未初始化，拒绝访问")
	}
	subject := resolveSubject(userId)
	return enforcer.Enforce(subject, obj, act)
}
