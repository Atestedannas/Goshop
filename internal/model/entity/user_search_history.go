// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserSearchHistory is the golang structure for table user_search_history.
type UserSearchHistory struct {
	SearchId        string      `json:"searchId"        orm:"search_id"         ` // 唯一标识:md5.userid.keyword
	SearchKeyword   string      `json:"searchKeyword"   orm:"search_keyword"    ` // 搜索关键词
	SearchCharIndex string      `json:"searchCharIndex" orm:"search_char_index" ` // 拼音索引
	SearchNums      uint        `json:"searchNums"      orm:"search_nums"       ` // 搜索次数
	UserId          uint        `json:"userId"          orm:"user_id"           ` // 搜索用户
	SearchTime      *gtime.Time `json:"searchTime"      orm:"search_time"       ` // 搜索时间
	Version         uint        `json:"version"         orm:"version"           ` // 乐观锁
}
