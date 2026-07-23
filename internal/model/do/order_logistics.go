// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// OrderLogistics is the golang structure of table order_logistics for DAO operations like Where/Data.
type OrderLogistics struct {
	g.Meta              `orm:"table:order_logistics, do:true"`
	OrderLogisticsId    any // 订单物流编号
	OrderId             any // 订单编号
	StockBillId         any // 出入库单据id=stock_bill_id
	OrderTrackingNumber any // 订单物流单号AIRWAY BILL number
	LogisticsExplain    any // 卖家备注发货备忘
	LogisticsTime       any // 发货时间配送时间
	LogisticsId         any // 对应快递公司
	ExpressName         any // 快递名称
	ExpressId           any // 快递编号
	SsId                any // 送货编号
	LogisticsPhone      any // 送货联系电话
	LogisticsMobile     any // 送货联系手机
	LogisticsContacter  any // 送货联系人
	LogisticsAddress    any // 送货联系地址
	LogisticsPostcode   any // 邮政编码
	LogisticsEnable     any // 是否有效(BOOL):1-有效; 0-无效
}
