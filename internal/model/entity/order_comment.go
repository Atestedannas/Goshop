// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderComment is the golang structure for table order_comment.
type OrderComment struct {
	OrderId                    string      `json:"orderId"                    orm:"order_id"                     ` // 订单编号
	StoreId                    uint        `json:"storeId"                    orm:"store_id"                     ` // 店铺编号
	StoreName                  string      `json:"storeName"                  orm:"store_name"                   ` // 店铺名称
	UserId                     uint        `json:"userId"                     orm:"user_id"                      ` // 买家编号
	UserName                   string      `json:"userName"                   orm:"user_name"                    ` // 用户账号
	CommentPoints              float64     `json:"commentPoints"              orm:"comment_points"               ` // 评价积分
	CommentScores              uint        `json:"commentScores"              orm:"comment_scores"               ` // 评价评分
	CommentContent             string      `json:"commentContent"             orm:"comment_content"              ` // 评价内容
	CommentImage               string      `json:"commentImage"               orm:"comment_image"                ` // 评价图片
	CommentHelpful             uint        `json:"commentHelpful"             orm:"comment_helpful"              ` // 有帮助
	CommentNohelpful           uint        `json:"commentNohelpful"           orm:"comment_nohelpful"            ` // 无帮助
	CommentTime                *gtime.Time `json:"commentTime"                orm:"comment_time"                 ` // 评价时间
	CommentIsAnonymous         bool        `json:"commentIsAnonymous"         orm:"comment_is_anonymous"         ` // 匿名评价
	CommentEnable              bool        `json:"commentEnable"              orm:"comment_enable"               ` // 评价可见
	CommentStoreDescCredit     uint        `json:"commentStoreDescCredit"     orm:"comment_store_desc_credit"    ` // 描述相符评分
	CommentStoreServiceCredit  uint        `json:"commentStoreServiceCredit"  orm:"comment_store_service_credit" ` // 服务态度评分
	CommentStoreDeliveryCredit uint        `json:"commentStoreDeliveryCredit" orm:"comment_store_delivery_credit"` // 发货速度评分
	SubsiteId                  uint        `json:"subsiteId"                  orm:"subsite_id"                   ` // 站点编号
}
