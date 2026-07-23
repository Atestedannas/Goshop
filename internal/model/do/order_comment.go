// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// OrderComment is the golang structure of table order_comment for DAO operations like Where/Data.
type OrderComment struct {
	g.Meta                     `orm:"table:order_comment, do:true"`
	OrderId                    any // 订单编号
	StoreId                    any // 店铺编号
	StoreName                  any // 店铺名称
	UserId                     any // 买家编号
	UserName                   any // 用户账号
	CommentPoints              any // 评价积分
	CommentScores              any // 评价评分
	CommentContent             any // 评价内容
	CommentImage               any // 评价图片
	CommentHelpful             any // 有帮助
	CommentNohelpful           any // 无帮助
	CommentTime                any // 评价时间
	CommentIsAnonymous         any // 匿名评价
	CommentEnable              any // 评价可见
	CommentStoreDescCredit     any // 描述相符评分
	CommentStoreServiceCredit  any // 服务态度评分
	CommentStoreDeliveryCredit any // 发货速度评分
	SubsiteId                  any // 站点编号
}
