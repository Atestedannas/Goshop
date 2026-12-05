package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
	"goshop/internal/bootstrap"
	"goshop/internal/controller"
	"goshop/internal/logic/rbac"
	"goshop/internal/middleware"
	"goshop/utility/configx"
	"goshop/utility/response"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "goshop 商城服务",
		Func: func(_ context.Context, _ *gcmd.Parser) (err error) {
			// 配置装载必须最早执行：加载 .env + 环境变量覆盖敏感配置。
			// 必须早于任何 g.DB()/g.Redis() 调用，否则那些组件会读到旧配置。
			if err = configx.Bootstrap(); err != nil {
				return err
			}

			// 初始管理员账号：依据 .env 的 ADMIN_* 幂等创建/校正。
			// 非致命：数据库暂不可用时仅告警，不阻断服务启动。
			if err = bootstrap.EnsureAdmin(context.Background()); err != nil {
				g.Log().Error(context.Background(), "初始化管理员失败:", err)
			}

			s := g.Server()

			// Casbin 初始化（非致命：失败不影响服务启动）
			_ = rbac.InitEnforcer()

			// ============================================================
			// 健康检查：独立顶层组，不继承全局限流，探针永不被 429
			// ============================================================
			s.Group("/", func(h *ghttp.RouterGroup) {
				h.GET("/health", func(r *ghttp.Request) {
					r.Response.Write("ok")
				})
			})

			// 所有分组统一空前缀（"/"）：路径完全由 g.Meta 的 path 决定。
			// GoFrame 会把非空前缀拼到 g.Meta path 前，破坏现有 RBAC 路径。
			s.Group("/", func(group *ghttp.RouterGroup) {

				// ========================================================
				// 第 1 层 · 接入层：全局总量闸门
				// 挂根组最外层，所有业务请求先进这道闸；全局令牌桶 2000/s。
				// ========================================================
				group.Middleware(middleware.LimiterGateway)

				// --------------------------------------------------------
				// 组 1a · 公开浏览（商品分类/列表/详情）
				// 中间件：宽松令牌桶 200/s + 响应包装
				// --------------------------------------------------------
				group.Group("/", func(pub *ghttp.RouterGroup) {
					pub.Middleware(middleware.LimiterBrowse)
					pub.Middleware(response.Middleware)
					pub.Bind(
						controller.NewProductCategory(), // /api/category/*
						controller.NewProduct(),         // /api/product/list, detail
					)
				})

				// --------------------------------------------------------
				// 组 1b · 登录（防爆破）
				// 从公开组拆出独立阈值：按 IP 固定窗口 5 次/分钟。
				// user 控制器是混合的，用方法级绑定只取 Login。
				// --------------------------------------------------------
				group.Group("/", func(login *ghttp.RouterGroup) {
					login.Middleware(middleware.LimiterLogin)
					login.Middleware(response.Middleware)
					login.ALL("/", controller.NewUser(), "Login")
				})

				// --------------------------------------------------------
				// 组 1c · 注册（防批量注册）
				// 独立阈值：按 IP 滑动窗口 3 次/分钟。
				// --------------------------------------------------------
				group.Group("/", func(register *ghttp.RouterGroup) {
					register.Middleware(middleware.LimiterRegister)
					register.Middleware(response.Middleware)
					register.ALL("/", controller.NewUser(), "Register")
				})

				// --------------------------------------------------------
				// 组 2 · 私有接口（需登录 + 鉴权）
				// 中间件：加密 → 包装 → Auth → userId 限流 → RBAC
				// 注意：LimiterPrivate 是 DimUser，必须挂在 Auth 之后
				// --------------------------------------------------------
				group.Group("/", func(priv *ghttp.RouterGroup) {
					priv.Middleware(middleware.Crypto)
					priv.Middleware(response.Middleware)
					priv.Middleware(middleware.Auth)
					priv.Middleware(middleware.LimiterPrivate) // Auth 后，userId 可用
					priv.Middleware(middleware.RBAC)
					priv.Bind(
						controller.NewUserBase(),
						controller.NewUserCart(),
						controller.NewUserDeliveryAddress(),
						controller.NewUserFavoritesItem(),
						controller.NewUserProductBrowse(),
						controller.NewUserSearchHistory(),
						controller.NewUserInvoice(),
						controller.NewUserMessage(),
						controller.NewUserPay(),
						controller.NewUserBindConnect(),
						controller.NewUserVoucher(),
						controller.NewUserVoucherNum(),
						controller.NewUserExpHistory(),
						controller.NewUserPointsHistory(),
						controller.NewUserLogin(),
						controller.NewUserLoginHistory(),
						controller.NewAccount(),
						controller.NewOrderUser(), // /api/front/order/list|detail|cancel|receive
						controller.NewPayment(),   // /api/front/pay/create
					)
					priv.ALL("/", controller.NewUser(), "Info")
				})

				// --------------------------------------------------------
				// 组 2b · 下单（独立关键阈值）
				// 从私有组拆出，Auth 之后挂 userId 滑动窗口 10 次/10 秒。
				// 与组 2 的通用 userId 限流叠加，构成分层漏斗。
				// --------------------------------------------------------
				group.Group("/", func(order *ghttp.RouterGroup) {
					order.Middleware(middleware.Crypto)
					order.Middleware(response.Middleware)
					order.Middleware(middleware.Auth)
					order.Middleware(middleware.LimiterOrderSubmit) // userId 滑动窗口
					order.Middleware(middleware.RBAC)
					order.Bind(
						controller.NewOrderSubmit(), // /api/front/order/submit
					)
				})

				// --------------------------------------------------------
				// 组 3 · 后台管理接口（管理员）
				// 中间件：加密 → 包装 → Auth → userId 令牌桶 → RBAC
				// --------------------------------------------------------
				group.Group("/", func(admin *ghttp.RouterGroup) {
					admin.Middleware(middleware.Crypto)
					admin.Middleware(response.Middleware)
					admin.Middleware(middleware.Auth)
					admin.Middleware(middleware.LimiterAdmin) // Auth 后，userId 可用
					admin.Middleware(middleware.RBAC)
					admin.Bind(
						controller.NewRole(),
						controller.NewUserAdmin(),
						controller.NewUserLevel(),
						controller.NewUserResource(),
						controller.NewUserRole(),
						controller.NewUserTagBase(),
						controller.NewUserTagGroup(),
						controller.NewProductType(),
						controller.NewProductBrand(),
						controller.NewProductSpec(),
						controller.NewProductSpecItem(),
						controller.NewProductTag(),
						controller.NewProductAssist(),
						controller.NewProductAssistIndex(),
						controller.NewProductAssistItem(),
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
						controller.NewOrderInfo(),
						controller.NewOrderItem(),
						controller.NewOrderData(),
						controller.NewOrderDeliveryAddress(),
						controller.NewOrderInvoice(),
						controller.NewOrderLogistics(),
						controller.NewOrderReturn(),
						controller.NewOrderReturnItem(),
						controller.NewOrderReturnReason(),
						controller.NewOrderComment(),
						controller.NewOrderStateLog(),
					)
				})

				// --------------------------------------------------------
				// 组 4 · 第三方回调（支付通知）
				// 宽松令牌桶 1000/s，不挂 Auth/RBAC/Crypto，绝不误杀回调。
				// --------------------------------------------------------
				group.Group("/", func(notify *ghttp.RouterGroup) {
					notify.Middleware(middleware.LimiterPayNotify)
					notify.Middleware(response.Middleware)
					notify.Bind(
						controller.NewPayNotify(), // /api/pay/notify
					)
				})

				// --------------------------------------------------------
				// 组 4b · 真实渠道回调（带验签）
				// 独立组、不挂 response.Middleware：微信要求特定 JSON、支付宝要求纯文本 success。
				// 只挂宽松限流防洪水；验签在 controller 内完成。
				// --------------------------------------------------------
				group.Group("/", func(notify *ghttp.RouterGroup) {
					notify.Middleware(middleware.LimiterPayNotify)
					payController := controller.NewPayment()
					notify.ALL("/api/pay/notify/wechat", payController.NotifyWechat)
					notify.ALL("/api/pay/notify/alipay", payController.NotifyAlipay)
				})
			})
			s.Run()
			return nil
		},
	}
)
