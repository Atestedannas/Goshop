// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// OrderDeliveryAddress is the golang structure of table order_delivery_address for DAO operations like Where/Data.
type OrderDeliveryAddress struct {
	g.Meta       `orm:"table:order_delivery_address, do:true"`
	OrderId      any // 订单编号
	DaName       any // 收件人
	DaIntl       any // 国家代码
	DaMobile     any // 手机
	DaTelephone  any // 电话
	DaProvinceId any // 省编号
	DaProvince   any // 省
	DaCityId     any // 市编号
	DaCity       any // 市
	DaCountyId   any // 县编号
	DaCounty     any // 县
	DaAddress    any // 地址
	DaPostalcode any // 邮编
	DaTagName    any // 标签名
	DaTime       any // 时间
	DaLongitude  any // 经度
	DaLatitude   any // 纬度
}
