// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// UserCart is the golang structure of table user_cart for DAO operations like Where/Data.
type UserCart struct {
	g.Meta         `orm:"table:user_cart, do:true"`
	CartId         any // 编号
	UserId         any // 买家编号
	StoreId        any // 店铺编号
	ChainId        any // 门店编号
	ProductId      any // 产品编号
	ItemId         any // 商品编号
	CartQuantity   any // 购买商品数量
	CartType       any // 购买类型(ENUM):1-购买;2-积分兑换;3-赠品;4-活动促销
	ActivityId     any // 活动Id
	ActivityItemId any // 加入购物车所属活动Item编号
	CartSelect     any // 选中状态(BOOL):0-未选;1-已选
	CartTtl        any // 有效时间戳
	CartTime       any // 添加时间戳
	CartFile       any // 文件
	Version        any // 版本
}
