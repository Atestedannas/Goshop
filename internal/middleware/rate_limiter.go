package middleware

import (
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// RateLimit 全局限流中间件（Redis String 固定窗口）
// maxRequests：窗口内允许的最大请求数
// windowSeconds：窗口时长（秒）
func RateLimit(maxRequests int, windowSeconds int) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		ctx := r.Context()
		ip := r.GetClientIp()
		key := fmt.Sprintf("goshop:ratelimit:%s", ip)

		// INCR 原子计数
		result, err := g.Redis().Do(ctx, "INCR", key)
		if err != nil {
			// Redis 异常放行，避免全站不可用
			r.Middleware.Next()
			return
		}
		count := result.Int()

		// 首次请求设置窗口过期时间
		if count == 1 {
			_, _ = g.Redis().Do(ctx, "EXPIRE", key, windowSeconds)
		}

		// 超阈值返回 429
		if count > maxRequests {
			r.Response.WriteStatus(429)
			r.Response.WriteJson(g.Map{
				"code":    429,
				"message": "请求过于频繁，请稍后重试",
			})
			return
		}

		r.Middleware.Next()
	}
}
