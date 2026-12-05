package middleware

import (
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"goshop/utility/response"
)

// 公开接口白名单（无需登录）
var publicPaths = map[string]struct{}{
	"/api/user/register": {},
	"/api/user/login":    {},
}

// Auth 登录认证中间件：从 Header 取 Token，Redis 查 userId，注入 Context
func Auth(r *ghttp.Request) {
	// 白名单放行
	if _, ok := publicPaths[r.URL.Path]; ok {
		r.Middleware.Next()
		return
	}

	ctx := r.Context()

	// 从 Authorization Header 取 Token（兼容 Bearer 前缀）
	token := r.Header.Get("Authorization")
	token = strings.TrimPrefix(token, "Bearer ")
	token = strings.TrimSpace(token)

	if token == "" {
		response.Abort(r, http.StatusUnauthorized, http.StatusUnauthorized, "未登录")
		return
	}

	// Redis GET goshop:token:{token} → userId
	result, err := g.Redis().Get(ctx, "goshop:token:"+token)
	if err != nil || result.IsNil() || result.IsEmpty() {
		response.Abort(r, http.StatusUnauthorized, http.StatusUnauthorized, "Token 无效或已过期")
		return
	}

	// 注入 Context，续期 Token
	r.SetCtxVar("userId", result.Uint())
	_, _ = g.Redis().Expire(ctx, "goshop:token:"+token, 7200)

	r.Middleware.Next()
}
