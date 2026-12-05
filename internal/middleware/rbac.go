package middleware

import (
	"net/http"
	"strconv"

	"github.com/gogf/gf/v2/net/ghttp"
	"goshop/internal/logic/rbac"
	"goshop/utility/response"
)

// RBAC Casbin RBAC 权限校验中间件
func RBAC(r *ghttp.Request) {
	userId := r.GetCtxVar("userId")
	if userId.IsNil() {
		response.Abort(r, http.StatusUnauthorized, http.StatusUnauthorized, "请先登录")
		return
	}

	uid := ""
	switch v := userId.Val().(type) {
	case string:
		uid = v
	case uint:
		uid = strconv.FormatUint(uint64(v), 10)
	case int:
		uid = strconv.Itoa(v)
	}

	if uid == "" {
		response.Abort(r, http.StatusUnauthorized, http.StatusUnauthorized, "用户身份无效")
		return
	}

	obj := r.Request.URL.Path
	act := r.Request.Method

	allowed, err := rbac.CheckPermission(uid, obj, act)
	if err != nil || !allowed {
		response.Abort(r, http.StatusForbidden, http.StatusForbidden, "没有访问权限")
		return
	}

	r.Middleware.Next()
}
