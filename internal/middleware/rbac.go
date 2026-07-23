package middleware

import (
	"strconv"

	"github.com/gogf/gf/v2/net/ghttp"
	"goshop/internal/logic/rbac"
)

// RBAC Casbin RBAC 权限校验中间件
func RBAC(r *ghttp.Request) {
	userId := r.GetCtxVar("userId")
	if userId.IsNil() {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    401,
			Message: "请先登录",
		})
		r.Exit()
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
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    401,
			Message: "用户身份无效",
		})
		r.Exit()
		return
	}

	obj := r.Request.URL.Path
	act := r.Request.Method

	allowed, err := rbac.CheckPermission(uid, obj, act)
	if err != nil || !allowed {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    403,
			Message: "没有访问权限",
		})
		r.Exit()
		return
	}

	r.Middleware.Next()
}
