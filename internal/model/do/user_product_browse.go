// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserProductBrowse is the golang structure of table user_product_browse for DAO operations like Where/Data.
type UserProductBrowse struct {
	g.Meta          `orm:"table:user_product_browse, do:true"`
	ProductBrowseId any         // 浏览编号
	ItemId          any         // 商品编号
	UserId          any         // 会员编号
	BrowseDate      *gtime.Time // 浏览日期
	BrowseTime      any         // 浏览时间
	CategoryId      any         // 商品分类
}
