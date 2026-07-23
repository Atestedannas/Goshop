// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductComment is the golang structure of table product_comment for DAO operations like Where/Data.
type ProductComment struct {
	g.Meta             `orm:"table:product_comment, do:true"`
	CommentId          any // 评价编号
	OrderId            any // 订单编号
	ProductId          any // 产品编号
	ItemId             any // 商品编号
	ItemName           any // 商品规格
	StoreId            any // 店铺编号
	StoreName          any // 店铺名称
	UserId             any // 买家编号
	UserName           any // 买家姓名
	CommentPoints      any // 获得积分
	CommentScores      any // 评价星级
	CommentContent     any // 评价内容
	CommentImage       any // 评论上传的图片
	CommentHelpful     any // 有帮助
	CommentNohelpful   any // 无帮助
	CommentTime        any // 评价时间
	CommentIsAnonymous any // 匿名评价
	CommentEnable      any // 评价信息的状态
	ChainId            any // 门店编号
	SubsiteId          any // 所属分站
}
