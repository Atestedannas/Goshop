// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderDeliveryAddress is the golang structure for table order_delivery_address.
type OrderDeliveryAddress struct {
	OrderId      string      `json:"orderId"      orm:"order_id"      ` // 订单编号
	DaName       string      `json:"daName"       orm:"da_name"       ` // 收件人
	DaIntl       string      `json:"daIntl"       orm:"da_intl"       ` // 国家代码
	DaMobile     string      `json:"daMobile"     orm:"da_mobile"     ` // 手机
	DaTelephone  string      `json:"daTelephone"  orm:"da_telephone"  ` // 电话
	DaProvinceId uint        `json:"daProvinceId" orm:"da_province_id"` // 省编号
	DaProvince   string      `json:"daProvince"   orm:"da_province"   ` // 省
	DaCityId     uint        `json:"daCityId"     orm:"da_city_id"    ` // 市编号
	DaCity       string      `json:"daCity"       orm:"da_city"       ` // 市
	DaCountyId   uint        `json:"daCountyId"   orm:"da_county_id"  ` // 县编号
	DaCounty     string      `json:"daCounty"     orm:"da_county"     ` // 县
	DaAddress    string      `json:"daAddress"    orm:"da_address"    ` // 地址
	DaPostalcode string      `json:"daPostalcode" orm:"da_postalcode" ` // 邮编
	DaTagName    string      `json:"daTagName"    orm:"da_tag_name"   ` // 标签名
	DaTime       *gtime.Time `json:"daTime"       orm:"da_time"       ` // 时间
	DaLongitude  float64     `json:"daLongitude"  orm:"da_longitude"  ` // 经度
	DaLatitude   float64     `json:"daLatitude"   orm:"da_latitude"   ` // 纬度
}
