// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// OrderItem is the golang structure of table order_item for DAO operations like Where/Data.
type OrderItem struct {
	g.Meta                       `orm:"table:order_item, do:true"`
	OrderItemId                  any // 编号
	OrderId                      any // 订单编号
	UserId                       any // 买家编号
	StoreId                      any // 店铺编号
	ProductId                    any // 产品编号
	ProductName                  any // 商品名称
	ItemId                       any // 货品编号
	ItemName                     any // 商品名称
	CategoryId                   any // 分类编号
	ItemCostPrice                any // 成本价
	ItemUnitPrice                any // 商品价格单价
	ItemUnitPoints               any // 资源1单价
	ItemUnitSp                   any // 资源2单价
	OrderItemSalePrice           any // 商品实际成交价单价
	OrderItemQuantity            any // 商品数量
	OrderItemInventoryLock       any // 库存锁定(ENUM):1001-下单锁定;1002-支付锁定;
	OrderItemImage               any // 商品图片
	OrderItemReturnNum           any // 退货数量
	OrderItemReturnSubtotal      any // 退款总额
	OrderItemReturnAgreeAmount   any // 退款金额:同意额度
	OrderItemAmount              any // 商品实际总金额: order_item_sale_price * order_item_quantity
	OrderItemDiscountAmount      any // 优惠金额:只考虑单品的，订单及店铺总活动优惠不影响
	OrderItemAdjustFee           any // 手工调整金额
	OrderItemPointsFee           any // 积分费用
	OrderItemPointsAdd           any // 赠送积分
	OrderItemPaymentAmount       any // 实付金额: order_item_payment_amount =  order_item_amount - order_item_discount_amount - order_item_adjust_fee - order_item_point_fee
	OrderItemEvaluationStatus    any // 评价状态(ENUM): 0-未评价;1-已评价;2-失效评价
	ActivityTypeId               any // 活动类型(ENUM):0-默认;1101-加价购=搭配宝;1102-店铺满赠-小礼品;1103-限时折扣;1104-优惠套装;1105-店铺代金券coupon优惠券;1106-拼团;1107-满减送;1108-阶梯价;1109-积分换购
	ActivityId                   any // 促销活动ID:与activity_type_id搭配使用, 团购ID/限时折扣ID/优惠套装ID/积分兑换编号
	ActivityCode                 any // 礼包活动对应兑换码code
	OrderItemCommissionRate      any // 分佣金比例百分比
	OrderItemCommissionFee       any // 佣金
	OrderItemCommissionFeeRefund any // 退款佣金
	PolicyDiscountrate           any // 价格策略折扣率
	OrderItemVoucher             any // 分配优惠券额度
	OrderItemReduce              any // 分配满减额度
	OrderItemNote                any // 备注
	OrderItemFile                any // 订单附件
	OrderItemConfirmFile         any // 商家附件
	OrderItemConfirmStatus       any // 买家确认状态(BOOL):0-为确认;1-已确认
	OrderItemSalerId             any // 单品分销者编号
	ItemSrcId                    any // 分销商品编号
	OrderItemSupplierSync        any // 拆单同步状态(BOOL):0-未同步;1-已同步
	SrcOrderId                   any // 来源订单
	OrderItemReturnAgreeNum      any // 同意退货数量
	OrderGiveId                  any // 满返优惠券id
	Version                      any // 版本
}
