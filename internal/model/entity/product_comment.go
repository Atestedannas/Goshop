// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ProductComment is the golang structure for table product_comment.
type ProductComment struct {
	CommentId          uint64      `json:"commentId"          orm:"comment_id"           ` // 评价编号
	OrderId            string      `json:"orderId"            orm:"order_id"             ` // 订单编号
	ProductId          uint64      `json:"productId"          orm:"product_id"           ` // 产品编号
	ItemId             uint64      `json:"itemId"             orm:"item_id"              ` // 商品编号
	ItemName           string      `json:"itemName"           orm:"item_name"            ` // 商品规格
	StoreId            uint        `json:"storeId"            orm:"store_id"             ` // 店铺编号
	StoreName          string      `json:"storeName"          orm:"store_name"           ` // 店铺名称
	UserId             uint        `json:"userId"             orm:"user_id"              ` // 买家编号
	UserName           string      `json:"userName"           orm:"user_name"            ` // 买家姓名
	CommentPoints      float64     `json:"commentPoints"      orm:"comment_points"       ` // 获得积分
	CommentScores      uint        `json:"commentScores"      orm:"comment_scores"       ` // 评价星级:1-5积分
	CommentContent     string      `json:"commentContent"     orm:"comment_content"      ` // 评价内容
	CommentImage       string      `json:"commentImage"       orm:"comment_image"        ` // 评论上传的图片(DOT)
	CommentHelpful     uint        `json:"commentHelpful"     orm:"comment_helpful"      ` // 有帮助
	CommentNohelpful   uint        `json:"commentNohelpful"   orm:"comment_nohelpful"    ` // 无帮助
	CommentTime        *gtime.Time `json:"commentTime"        orm:"comment_time"         ` // 评价时间
	CommentIsAnonymous bool        `json:"commentIsAnonymous" orm:"comment_is_anonymous" ` // 匿名评价
	CommentEnable      bool        `json:"commentEnable"      orm:"comment_enable"       ` // 评价信息的状态(BOOL): 1-正常显示; 0-禁止显示
	ChainId            uint        `json:"chainId"            orm:"chain_id"             ` // 门店编号
	SubsiteId          uint        `json:"subsiteId"          orm:"subsite_id"           ` // 所属分站:0-总站
}
