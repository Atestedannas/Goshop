// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// UserFavoritesItem is the golang structure for table user_favorites_item.
type UserFavoritesItem struct {
	FavoritesItemId   uint   `json:"favoritesItemId"   orm:"favorites_item_id"   ` // 收藏编号
	UserId            uint   `json:"userId"            orm:"user_id"             ` // 用户编号
	ItemId            uint64 `json:"itemId"            orm:"item_id"             ` // 商品编号
	FavoritesItemTime uint64 `json:"favoritesItemTime" orm:"favorites_item_time" ` // 收藏时间
}
