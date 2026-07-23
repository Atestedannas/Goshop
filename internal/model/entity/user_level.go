// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// UserLevel is the golang structure for table user_level.
type UserLevel struct {
	UserLevelId        uint   `json:"userLevelId"        orm:"user_level_id"         ` // 等级编号
	UserLevelName      string `json:"userLevelName"      orm:"user_level_name"       ` // 等级名称
	UserLevelExp       uint   `json:"userLevelExp"       orm:"user_level_exp"        ` // 升级经验值
	UserLevelSpend     uint   `json:"userLevelSpend"     orm:"user_level_spend"      ` // 累计消费
	UserLevelLogo      string `json:"userLevelLogo"      orm:"user_level_logo"       ` // 等级图标
	UserLevelRate      uint   `json:"userLevelRate"      orm:"user_level_rate"       ` // 折扣率百分比
	UserLevelTime      uint64 `json:"userLevelTime"      orm:"user_level_time"       ` // 修改时间
	UserLevelIsBuildin uint   `json:"userLevelIsBuildin" orm:"user_level_is_buildin" ` // 系统内置: 0-否 1-是
}
