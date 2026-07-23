// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// UserFavoritesItem is the golang structure of table user_favorites_item for DAO operations like Where/Data.
type UserFavoritesItem struct {
	g.Meta            `orm:"table:user_favorites_item, do:true"`
	FavoritesItemId   any // 收藏编号
	UserId            any // 用户编号
	ItemId            any // 商品编号
	FavoritesItemTime any // 收藏时间
}
