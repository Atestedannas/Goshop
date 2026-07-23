// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// UserLoginHistory is the golang structure for table user_login_history.
type UserLoginHistory struct {
	UserLoginHistoryId uint   `json:"userLoginHistoryId" orm:"user_login_history_id" ` // 日志编号
	UserId             uint   `json:"userId"             orm:"user_id"               ` // 用户编号
	UserAccount        string `json:"userAccount"        orm:"user_account"          ` // 用户账号
	UserLoginIp        string `json:"userLoginIp"        orm:"user_login_ip"         ` // 登录IP
	UserLoginTime      uint64 `json:"userLoginTime"      orm:"user_login_time"       ` // 登录时间
	UserLoginState     int    `json:"userLoginState"     orm:"user_login_state"      ` // 登录状态(BOOL):0-登录失败;1-登录成功
}
