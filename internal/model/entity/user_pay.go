// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// UserPay is the golang structure for table user_pay.
type UserPay struct {
	UserId        uint   `json:"userId"        orm:"user_id"         ` // 用户编号
	UserPayPasswd string `json:"userPayPasswd" orm:"user_pay_passwd" ` // 支付确认密码
	UserPaySalt   string `json:"userPaySalt"   orm:"user_pay_salt"   ` // salt
}
