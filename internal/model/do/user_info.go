// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserInfo is the golang structure of table user_info for DAO operations like Where/Data.
type UserInfo struct {
	g.Meta               `orm:"table:user_info, do:true"`
	UserId               any         // 用户编号
	UserAccount          any         // 用户账号
	UserNickname         any         // 用户昵称
	UserAvatar           any         // 用户头像
	UserState            any         // 状态: 0-锁定 1-已激活 2-未激活
	UserMobile           any         // 手机号码
	UserIntl             any         // 国际区号
	UserGender           any         // 性别: 0-保密 1-男 2-女
	UserBirthday         *gtime.Time // 生日
	UserEmail            any         // 邮箱
	UserLevelId          any         // 等级编号
	UserRealname         any         // 真实姓名
	UserIdcard           any         // 身份证
	UserIdcardImages     any         // 身份证图片
	UserIsAuthentication any         // 认证状态: 0-未认证 1-待审核 2-认证通过 3-认证失败
	TagIds               any         // 用户标签
	UserFrom             any         // 来源: 2310-其他 2311-PC 2312-H5 2313-APP 2314-小程序 2315-公众号
	UserNew              any         // 新人标识: 0-不是 1-是
}
