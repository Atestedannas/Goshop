package cmd

import (
	"context"
	"github.com/gogf/gf/v2/net/ghttp"
	"goshop/internal/controller"
	"goshop/internal/logic/rbac"
	"goshop/internal/middleware"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "goshop 商城服务",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server()

			// Casbin 初始化（非致命：失败不影响服务启动）
			_ = rbac.InitEnforcer()

			// 注意：路由 group 前缀是空，让每个接口的 g.Meta 路径完全生效
			s.Group("/", func(group *ghttp.RouterGroup) {
				// Crypto：全报文 AES 加解密（最外层，先解密请求体，最后加密响应体）
				group.Middleware(middleware.Crypto)

				// MiddlewareHandlerResponse：自动包裹 {code, message, data}
				group.Middleware(ghttp.MiddlewareHandlerResponse)

				// Casbin RBAC 中间件（需登录后启用）
				// group.Middleware(middleware.RBAC)

				// Auth：Token 认证，解析 userId 注入 Context
				group.Middleware(middleware.Auth)

				// 全局限流：每 IP 每秒最多 100 次请求
				group.Middleware(middleware.RateLimit(100, 1))

				group.Bind(
					controller.NewProductCategory(),
					controller.NewProduct(),
					controller.NewRole(),
					controller.NewUser(),
					controller.NewAccount(),
					controller.NewUserLevel(),
					controller.NewUserDeliveryAddress(),
					controller.NewUserInvoice(),
					controller.NewUserMessage(),
					controller.NewUserVoucher(),
					controller.NewUserFavoritesItem(),
					controller.NewUserProductBrowse(),
					controller.NewUserSearchHistory(),
					controller.NewUserAdmin(),
					controller.NewUserBindConnect(),
					controller.NewUserBase(),
					controller.NewUserCart(),
					controller.NewUserLogin(),
					controller.NewUserLoginHistory(),
					controller.NewUserPay(),
					controller.NewUserExpHistory(),
					controller.NewUserPointsHistory(),
					controller.NewUserResource(),
					controller.NewUserRole(),
					controller.NewUserTagBase(),
					controller.NewUserTagGroup(),
					controller.NewUserVoucherNum(),
					controller.NewProductBrand(),
					controller.NewProductTag(),
					controller.NewProductType(),
					controller.NewProductSpec(),
					controller.NewProductSpecItem(),
					controller.NewProductAssist(),
					controller.NewProductAssistItem(),
					controller.NewProductAssistIndex(),
					controller.NewProductItem(),
					controller.NewProductItemSeq(),
					controller.NewProductImage(),
					controller.NewProductInfo(),
					controller.NewProductIndex(),
					controller.NewProductComment(),
					controller.NewProductCommentReply(),
					controller.NewProductLog(),
					controller.NewProductMeta(),
					controller.NewProductValidPeriod(),
					controller.NewOrderBase(),
					controller.NewOrderComment(),
					controller.NewOrderData(),
					controller.NewOrderDeliveryAddress(),
					controller.NewOrderInfo(),
					controller.NewOrderInvoice(),
					controller.NewOrderItem(),
					controller.NewOrderLogistics(),
					controller.NewOrderReturn(),
					controller.NewOrderReturnItem(),
					controller.NewOrderReturnReason(),
					controller.NewOrderStateLog(),
					controller.NewPayNotify(),
				)
			})
			s.Run()
			return nil
		},
	}
)
