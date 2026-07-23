// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// UserCart is the golang structure for table user_cart.
type UserCart struct {
	CartId         uint64 `json:"cartId"         orm:"cart_id"          ` // 编号
	UserId         uint   `json:"userId"         orm:"user_id"          ` // 买家编号
	StoreId        uint   `json:"storeId"        orm:"store_id"         ` // 店铺编号
	ChainId        uint   `json:"chainId"        orm:"chain_id"         ` // 门店编号
	ProductId      uint64 `json:"productId"      orm:"product_id"       ` // 产品编号
	ItemId         uint64 `json:"itemId"         orm:"item_id"          ` // 商品编号
	CartQuantity   uint   `json:"cartQuantity"   orm:"cart_quantity"    ` // 购买商品数量
	CartType       uint   `json:"cartType"       orm:"cart_type"        ` // 购买类型(ENUM):1-购买;2-积分兑换;3-赠品;4-活动促销
	ActivityId     uint   `json:"activityId"     orm:"activity_id"      ` // 活动Id
	ActivityItemId uint64 `json:"activityItemId" orm:"activity_item_id" ` // 加入购物车所属活动Item编号
	CartSelect     int    `json:"cartSelect"     orm:"cart_select"      ` // 选中状态(BOOL):0-未选;1-已选
	CartTtl        uint64 `json:"cartTtl"        orm:"cart_ttl"         ` // 有效时间戳
	CartTime       uint64 `json:"cartTime"       orm:"cart_time"        ` // 添加时间戳
	CartFile       string `json:"cartFile"       orm:"cart_file"        ` // 文件
	Version        uint   `json:"version"        orm:"version"          ` // 版本
}
