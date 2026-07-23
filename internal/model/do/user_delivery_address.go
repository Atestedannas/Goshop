// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserDeliveryAddress is the golang structure of table user_delivery_address for DAO operations like Where/Data.
type UserDeliveryAddress struct {
	g.Meta       `orm:"table:user_delivery_address, do:true"`
	UdId         any         // 地址编号
	UserId       any         // 用户编号
	UdName       any         // 联系人
	UdIntl       any         // 国家编码
	UdMobile     any         // 手机号码
	UdTelephone  any         // 联系电话
	UdProvinceId any         // 省编号
	UdProvince   any         // 省份
	UdCityId     any         // 市编号
	UdCity       any         // 市
	UdCountyId   any         // 县
	UdCounty     any         // 县区
	UdAddress    any         // 详细地址
	UdPostalcode any         // 邮政编码
	UdTagName    any         // 地址标签:1001-家里;1002-公司
	UdLongitude  any         // 经度
	UdLatitude   any         // 纬度
	UdTime       *gtime.Time // 添加时间
	UdIsDefault  any         // 是否默认:0-否;1-是
}
