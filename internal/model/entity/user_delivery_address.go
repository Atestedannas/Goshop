// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserDeliveryAddress is the golang structure for table user_delivery_address.
type UserDeliveryAddress struct {
	UdId         uint        `json:"udId"         orm:"ud_id"          ` // 地址编号
	UserId       uint        `json:"userId"       orm:"user_id"        ` // 用户编号
	UdName       string      `json:"udName"       orm:"ud_name"        ` // 联系人
	UdIntl       string      `json:"udIntl"       orm:"ud_intl"        ` // 国家编码
	UdMobile     string      `json:"udMobile"     orm:"ud_mobile"      ` // 手机号码
	UdTelephone  string      `json:"udTelephone"  orm:"ud_telephone"   ` // 联系电话
	UdProvinceId uint        `json:"udProvinceId" orm:"ud_province_id" ` // 省编号
	UdProvince   string      `json:"udProvince"   orm:"ud_province"    ` // 省份
	UdCityId     uint        `json:"udCityId"     orm:"ud_city_id"     ` // 市编号
	UdCity       string      `json:"udCity"       orm:"ud_city"        ` // 市
	UdCountyId   uint        `json:"udCountyId"   orm:"ud_county_id"   ` // 县
	UdCounty     string      `json:"udCounty"     orm:"ud_county"      ` // 县区
	UdAddress    string      `json:"udAddress"    orm:"ud_address"     ` // 详细地址
	UdPostalcode string      `json:"udPostalcode" orm:"ud_postalcode"  ` // 邮政编码
	UdTagName    string      `json:"udTagName"    orm:"ud_tag_name"    ` // 地址标签:1001-家里;1002-公司
	UdLongitude  float64     `json:"udLongitude"  orm:"ud_longitude"   ` // 经度
	UdLatitude   float64     `json:"udLatitude"   orm:"ud_latitude"    ` // 纬度
	UdTime       *gtime.Time `json:"udTime"       orm:"ud_time"        ` // 添加时间
	UdIsDefault  int         `json:"udIsDefault"  orm:"ud_is_default"  ` // 是否默认:0-否;1-是
}
