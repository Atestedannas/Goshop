package rbac

import (
	"sync"

	"github.com/casbin/casbin/v2"
	"github.com/gogf/gf/v2/frame/g"
)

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
		g.Log().Info(nil, "Casbin 初始化成功")
	})
	return initErr
}

// CheckPermission 检查用户对资源是否有操作权限
func CheckPermission(userId, obj, act string) (bool, error) {
	if enforcer == nil {
		return true, nil // 未初始化时默认放行
	}
	return enforcer.Enforce(userId, obj, act)
}
