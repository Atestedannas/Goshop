package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
	"goshop/internal/bootstrap"
	"goshop/internal/controller"
	"goshop/internal/logic/marketing"
	_ "goshop/internal/logic/metrics" // 注册指标收集器
	"goshop/internal/logic/orderclose"
	"goshop/internal/logic/outbox"
	"goshop/internal/logic/queue"
	"goshop/internal/logic/rbac"
	"goshop/internal/logic/recommend"
	"goshop/internal/middleware"
	"goshop/internal/service"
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
			// 内置角色 + DB 动态策略装载（非致命：DB 未就绪时仍可用 CSV 内置策略）
			if err = bootstrap.EnsureRoles(context.Background()); err != nil {
				g.Log().Error(context.Background(), "初始化内置角色失败:", err)
			}

			// 持久化消息队列消费者：通知/请求日志/告警/订单事件走 Redis Stream，重启不丢、失败可重试
			queue.StartConsumers(context.Background())

			// 本地消息表投递器：保证"业务成功 ⇒ 消息最终送达"（下单事件等）
			outbox.StartDispatcher(context.Background())

			// 超时未支付订单自动关单定时任务（非致命，可配 ORDER_CLOSE_ENABLED=false 关闭）
			orderclose.StartScheduler(context.Background())

			// 数仓刷新定时任务（商品热度 + 每日经营指标，支撑个性化推荐与经营大盘）
			recommend.StartWarehouseScheduler(context.Background())

			// 拼团超时自动失败任务
			marketing.StartGroupScheduler(context.Background())

			// ============================================================
			// WebSocket 客服端点：不挂 response.Middleware（需协议升级），自带 token 鉴权
			s.Group("/", func(ws *ghttp.RouterGroup) {
				ws.ALL("/api/im/ws", controller.NewIm(), "Ws")
			})

			// 健康检查：独立顶层组，不继承全局限流，探针永不被 429
			// ============================================================
			s.Group("/", func(h *ghttp.RouterGroup) {
				h.GET("/health", func(r *ghttp.Request) {
					r.Response.Write("ok")
				})
				// Prometheus 指标端点：独立顶层组，不挂业务中间件与限流。
				h.GET("/metrics", func(r *ghttp.Request) {
					r.Response.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
					r.Response.Write(service.Metrics().Handler(r.Context()))
				})
			})

			// 所有分组统一空前缀（"/"）：路径完全由 g.Meta 的 path 决定。
			// GoFrame 会把非空前缀拼到 g.Meta path 前，破坏现有 RBAC 路径。
			s.Group("/", func(group *ghttp.RouterGroup) {

				// ========================================================
				// 三端识别：web / miniapp / admin（X-Client-Type）
				// 必须挂最外层，后续 Auth/RBAC/限流都依赖它
				// ========================================================
				group.Middleware(middleware.ClientType)

				// 链路追踪：入口生成/透传 X-Trace-Id，贯穿全链路并回写响应头。
				// 挂最外层，保证后续所有日志都能按 traceId 串联。
				group.Middleware(middleware.Trace)

				// Web 游客令牌：下发 X-Guest-Token（7 天），购物车以它归属。
				group.Middleware(middleware.GuestToken)

				// ========================================================
				// 第 1 层 · 可观测性：请求日志 + 异常/慢请求告警
				// 必须挂根组最外层：限流、鉴权、加解密拦截的请求也要留痕。
				// 日志与告警都走有界异步队列，不阻塞业务响应。
				// ========================================================
				group.Middleware(middleware.RequestLog)

				// ========================================================
				// 第 1 层 · 接入层：全局总量闸门
				// 挂根组最外层，所有业务请求先进这道闸；全局令牌桶 2000/s。
				// ========================================================
				group.Middleware(middleware.LimiterGateway)

				// --------------------------------------------------------
				// 组 1a · 公开浏览（商品分类/列表/详情/搜索）
				// web 匿名可看；miniapp 必须登录（OptionalAuth 拦截）
				// 中间件：可选登录 → 宽松令牌桶 200/s → 响应包装
				// --------------------------------------------------------
				group.Group("/", func(pub *ghttp.RouterGroup) {
					pub.Middleware(middleware.OptionalAuth)
					pub.Middleware(middleware.LimiterBrowse)
					pub.Middleware(response.Middleware)
					pub.Bind(
						controller.NewProductCategory(), // /api/category/*
						controller.NewProduct(),         // /api/product/list, detail
					)
					// 新增 C 端 RESTful 接口（只绑定公开方法，避免暴露 B 端方法）
					pubC := controller.NewStorefront()
					pub.ALL("/", pubC, "HomeBanners")
					pub.ALL("/", pubC, "HomeRecommend")
					pub.ALL("/", pubC, "HomeActivities")
					pub.ALL("/", pubC, "CategoriesTree")
					pub.ALL("/", pubC, "Products")
					pub.ALL("/", pubC, "ProductDetailV2")
					pub.ALL("/", pubC, "ProductSkus")
					pub.ALL("/", pubC, "SearchHotKeywords")
					pub.ALL("/", pubC, "SearchSuggest")
					pub.ALL("/", pubC, "ProductReviews")
					pub.ALL("/", pubC, "ProductReviewSummary")
					// 秒杀剩余库存（公开，便于活动页展示）
					pub.ALL("/", controller.NewPromo(), "SeckillRemaining")
					// 增强搜索（倒排索引/分词/同义词/纠错/聚合筛选）
					pub.ALL("/", controller.NewSearch(), "Search")
					// 营销公开查询（拼团进度/预售详情/满减试算）
					marketingPub := controller.NewMarketing()
					pub.ALL("/", marketingPub, "GroupDetail")
					pub.ALL("/", marketingPub, "PresaleDetail")
					pub.ALL("/", marketingPub, "FullReduceCalc")
				})

				// --------------------------------------------------------
				// 组 1a-2 · Web 游客购物车
				// 游客可查看/加购/改删自己的购物车（按 guest_token_id 归属），
				// 结算/下单仍需登录；合并接口在私有组，强制登录。
				// --------------------------------------------------------
				group.Group("/", func(cart *ghttp.RouterGroup) {
					cart.Middleware(middleware.OptionalAuth)
					cart.Middleware(middleware.LimiterBrowse)
					cart.Middleware(response.Middleware)
					cartController := controller.NewUserCart()
					cart.ALL("/", cartController, "List")
					cart.ALL("/", cartController, "Add")
					cart.ALL("/", cartController, "Edit")
					cart.ALL("/", cartController, "Remove")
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
				// 组 1b-2 · 小程序登录（code 换 openid，后端签发 Token）
				// 不挂 Auth/OptionalAuth，小程序先登录才能获得 Token。
				// --------------------------------------------------------
				group.Group("/", func(mp *ghttp.RouterGroup) {
					mp.Middleware(middleware.LimiterLogin)
					mp.Middleware(response.Middleware)
					mp.ALL("/", controller.NewMiniapp(), "Login")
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
					priv.Middleware(middleware.Risk) // 风控：领券/秒杀场景拦截
					priv.Bind(
						controller.NewUserBase(),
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
					// 注意：controller.NewPayment() 已通过 priv.Bind 全量绑定，
					// 其 RefundApply/RefundQuery 的 g.Meta 路由会自动注册，不要重复 ALL。
					priv.ALL("/", controller.NewUserCart(), "Merge")                 // 登录后合并游客购物车
					priv.ALL("/", controller.NewStorefront(), "ProductReviewCreate") // 提交商品评价（需登录）
					// P3 营销与售后
					promoC := controller.NewPromo()
					priv.ALL("/", promoC, "Seckill")        // 参与秒杀
					priv.ALL("/", promoC, "CouponReceive")  // 领取优惠券
					priv.ALL("/", promoC, "AftersaleApply") // 提交售后申请
					priv.ALL("/", promoC, "LogisticsTrace") // 物流轨迹查询
					// P4-3 营销扩展（拼团/预售/会员），需登录
					marketingC := controller.NewMarketing()
					for _, m := range []string{"GroupCreate", "GroupJoin", "PresaleDeposit", "PresaleBalance", "MemberInfo"} {
						priv.ALL("/", marketingC, m)
					}
					// P4-4 商户（用户侧）
					merchantC := controller.NewMerchant()
					for _, m := range []string{"Apply", "Store", "Settlements"} {
						priv.ALL("/", merchantC, m)
					}
					// P4-5 客服 IM（用户侧）
					imC := controller.NewIm()
					for _, m := range []string{"Create", "Conversations", "History"} {
						priv.ALL("/", imC, m)
					}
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
					order.Middleware(middleware.Risk) // 风控：下单刷单拦截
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
					admin.Middleware(middleware.RequireClient(middleware.ClientAdmin)) // 仅 admin 端
					admin.Middleware(middleware.LimiterAdmin)                          // Auth 后，userId 可用
					admin.Middleware(middleware.RBAC)
					admin.Bind(
						controller.NewRole(),
						controller.NewSysMenu(), // /api/admin/menu/*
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
					// 新增 B 端 RESTful 管理接口（只绑定管理方法）
					adminC := controller.NewStorefront()
					// 搜索索引重建（运维）
					admin.ALL("/", controller.NewSearch(), "Rebuild")
					// P4-4 商户管理（审核/分账/结算）
					merchantAdmin := controller.NewMerchant()
					for _, m := range []string{"Review", "Split", "CreateSettlement"} {
						admin.ALL("/", merchantAdmin, m)
					}
					// P4-5 客服管理（会话列表/接单/关闭）
					imAdmin := controller.NewIm()
					for _, m := range []string{"AgentConversations", "Assign", "Close"} {
						admin.ALL("/", imAdmin, m)
					}
					// P4-6 经营大盘
					admin.Bind(controller.NewDashboard())
					// P4-7 风控管理（黑名单/事件）
					admin.Bind(controller.NewRisk())
					for _, m := range []string{
						"AdminBannerList", "AdminBannerCreate", "AdminBannerUpdate", "AdminBannerDelete",
						"AdminRecommendList", "AdminRecommendCreate", "AdminRecommendUpdate", "AdminRecommendDelete",
						"AdminActivityList", "AdminActivityCreate", "AdminActivityUpdate", "AdminActivityDelete",
						"AdminCategoryList", "AdminCategoryCreate", "AdminCategoryUpdate", "AdminCategoryDelete",
						"AdminProductList", "AdminProductCreate", "AdminProductUpdate", "AdminProductDelete",
						"AdminSkuCreate", "AdminSkuUpdate", "AdminSkuDelete",
						"AdminGuaranteeList", "AdminGuaranteeCreate", "AdminGuaranteeUpdate", "AdminGuaranteeDelete",
						"AdminReviewList", "AdminReviewUpdate", "AdminReviewDelete",
					} {
						admin.ALL("/", adminC, m)
					}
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
					notify.ALL("/api/pay/refund/notify/wechat", payController.RefundNotifyWechat)
					notify.ALL("/api/pay/refund/notify/alipay", payController.RefundNotifyAlipay)
				})

				// --------------------------------------------------------
				// 组 5 · 文件上传（multipart）
				// 上传接口用原生 request 自行写统一响应，故不挂 response.Middleware，
				// 但仍挂 Auth/RBAC 校验管理员权限；限流按 userId 走后台阈值。
				// --------------------------------------------------------
				group.Group("/", func(fileGroup *ghttp.RouterGroup) {
					fileGroup.Middleware(middleware.Auth)
					fileGroup.Middleware(middleware.RequireClient(middleware.ClientAdmin))
					fileGroup.Middleware(middleware.LimiterAdmin)
					fileGroup.Middleware(middleware.RBAC)
					fileController := controller.NewFile()
					fileGroup.POST("/api/admin/file/upload", fileController.Upload)
					fileGroup.POST("/api/admin/file/delete", fileController.Delete)
				})
			})
			s.Run()
			return nil
		},
	}
)
