// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserProductBrowse is the golang structure for table user_product_browse.
type UserProductBrowse struct {
	ProductBrowseId uint64      `json:"productBrowseId" orm:"product_browse_id" ` // 浏览编号
	ItemId          uint64      `json:"itemId"          orm:"item_id"           ` // 商品编号
	UserId          uint        `json:"userId"          orm:"user_id"           ` // 会员编号
	BrowseDate      *gtime.Time `json:"browseDate"      orm:"browse_date"       ` // 浏览日期
	BrowseTime      int64       `json:"browseTime"      orm:"browse_time"       ` // 浏览时间
	CategoryId      uint        `json:"categoryId"      orm:"category_id"       ` // 商品分类
}
