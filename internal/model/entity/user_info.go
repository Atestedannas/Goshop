// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserInfo is the golang structure for table user_info.
type UserInfo struct {
	UserId               uint        `json:"userId"               orm:"user_id"                ` // 用户编号
	UserAccount          string      `json:"userAccount"          orm:"user_account"           ` // 用户账号
	UserNickname         string      `json:"userNickname"         orm:"user_nickname"          ` // 用户昵称
	UserAvatar           string      `json:"userAvatar"           orm:"user_avatar"            ` // 用户头像
	UserState            uint        `json:"userState"            orm:"user_state"             ` // 状态: 0-锁定 1-已激活 2-未激活
	UserMobile           string      `json:"userMobile"           orm:"user_mobile"            ` // 手机号码
	UserIntl             string      `json:"userIntl"             orm:"user_intl"              ` // 国际区号
	UserGender           uint        `json:"userGender"           orm:"user_gender"            ` // 性别: 0-保密 1-男 2-女
	UserBirthday         *gtime.Time `json:"userBirthday"         orm:"user_birthday"          ` // 生日
	UserEmail            string      `json:"userEmail"            orm:"user_email"             ` // 邮箱
	UserLevelId          uint        `json:"userLevelId"          orm:"user_level_id"          ` // 等级编号
	UserRealname         string      `json:"userRealname"         orm:"user_realname"          ` // 真实姓名
	UserIdcard           string      `json:"userIdcard"           orm:"user_idcard"            ` // 身份证
	UserIdcardImages     string      `json:"userIdcardImages"     orm:"user_idcard_images"     ` // 身份证图片
	UserIsAuthentication uint        `json:"userIsAuthentication" orm:"user_is_authentication" ` // 认证状态: 0-未认证 1-待审核 2-认证通过 3-认证失败
	TagIds               string      `json:"tagIds"               orm:"tag_ids"                ` // 用户标签
	UserFrom             uint        `json:"userFrom"             orm:"user_from"              ` // 来源: 2310-其他 2311-PC 2312-H5 2313-APP 2314-小程序 2315-公众号
	UserNew              uint        `json:"userNew"              orm:"user_new"               ` // 新人标识: 0-不是 1-是
}
