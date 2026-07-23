// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserSearchHistory is the golang structure of table user_search_history for DAO operations like Where/Data.
type UserSearchHistory struct {
	g.Meta          `orm:"table:user_search_history, do:true"`
	SearchId        any         // 唯一标识:md5.userid.keyword
	SearchKeyword   any         // 搜索关键词
	SearchCharIndex any         // 拼音索引
	SearchNums      any         // 搜索次数
	UserId          any         // 搜索用户
	SearchTime      *gtime.Time // 搜索时间
	Version         any         // 乐观锁
}
