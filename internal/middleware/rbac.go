package middleware

import (
	"net/http"
	"strconv"

	"github.com/gogf/gf/v2/net/ghttp"
	"goshop/internal/logic/rbac"
	"goshop/utility/response"
)

// userIdFromCtx 从上下文取登录用户 ID（兼容 string/uint/int）。
func userIdFromCtx(r *ghttp.Request) (string, uint) {
	v := r.GetCtxVar("userId")
	if v.IsNil() {
		return "", 0
	}
	switch x := v.Val().(type) {
	case string:
		n, _ := strconv.ParseUint(x, 10, 64)
		return x, uint(n)
	case uint:
		return strconv.FormatUint(uint64(x), 10), x
	case int:
		return strconv.Itoa(x), uint(x)
	}
	return "", 0
}

// RBAC 权限校验中间件（三端统一最终防线）。
//
// 两道校验：
//  1. Casbin：按 sys_menu.service_url + service_method 拦截（路径级）
//  2. 权限码：按 sys_menu.perm_code 校验用户角色是否拥有该权限点（按钮级）
//
// 权限码缓存于 Redis perm:user:{id}，角色变更时主动失效。
func RBAC(r *ghttp.Request) {
	uid, uidNum := userIdFromCtx(r)
	if uid == "" || uidNum == 0 {
		response.Abort(r, http.StatusUnauthorized, http.StatusUnauthorized, "请先登录")
		return
	}

	obj := r.Request.URL.Path
	act := r.Request.Method

	allowed, err := rbac.CheckPermission(uid, obj, act)
	if err != nil || !allowed {
		response.Abort(r, http.StatusForbidden, http.StatusForbidden, "没有访问权限")
		return
	}

	// 按钮级权限点校验：接口未绑定权限码时跳过，保持旧接口兼容。
	if code := rbac.PermCodeForService(obj, act); code != "" {
		if !rbac.HasPermCode(uidNum, code) {
			response.Abort(r, http.StatusForbidden, http.StatusForbidden, "缺少权限码: "+code)
			return
		}
	}

	r.Middleware.Next()
}

// RequirePerm 显式要求指定权限码，用于按钮级操作的后端兜底校验。
// 前端 v-permission 只做体验优化，真正的拦截在这里。
func RequirePerm(code string) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		_, uid := userIdFromCtx(r)
		if uid == 0 {
			response.Abort(r, http.StatusUnauthorized, http.StatusUnauthorized, "请先登录")
			return
		}
		if code != "" && !rbac.HasPermCode(uid, code) {
			response.Abort(r, http.StatusForbidden, http.StatusForbidden, "缺少权限码: "+code)
			return
		}
		r.Middleware.Next()
	}
}

// RequireRole 限制接口只允许指定角色访问（含角色继承）。
func RequireRole(roles ...string) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		uid, _ := userIdFromCtx(r)
		if uid == "" {
			response.Abort(r, http.StatusUnauthorized, http.StatusUnauthorized, "请先登录")
			return
		}
		for _, role := range roles {
			if rbac.HasRole(uid, role) {
				r.Middleware.Next()
				return
			}
		}
		response.Abort(r, http.StatusForbidden, http.StatusForbidden, "需要管理员权限")
	}
}
