// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// OrderReturnItem is the golang structure for table order_return_item.
type OrderReturnItem struct {
	OrderReturnItemId      uint    `json:"orderReturnItemId"      orm:"order_return_item_id"      ` // 编号
	OrderId                string  `json:"orderId"                orm:"order_id"                  ` // 订单编号
	ReturnId               string  `json:"returnId"               orm:"return_id"                 ` // 退单号
	OrderItemId            uint64  `json:"orderItemId"            orm:"order_item_id"             ` // 订单项目编号
	ReturnItemNum          uint    `json:"returnItemNum"          orm:"return_item_num"           ` // 退货商品数量
	ReturnItemStoreRemark  string  `json:"returnItemStoreRemark"  orm:"return_item_store_remark"  ` // 商家备注
	ReturnReasonId         uint    `json:"returnReasonId"         orm:"return_reason_id"          ` // 退款理由
	ReturnItemNote         string  `json:"returnItemNote"         orm:"return_item_note"          ` // 退货申请原因
	ReturnItemSubtotal     float64 `json:"returnItemSubtotal"     orm:"return_item_subtotal"      ` // 退款总额
	ReturnItemCommisionFee float64 `json:"returnItemCommisionFee" orm:"return_item_commision_fee" ` // 退款佣金总额
	ReturnItemImage        string  `json:"returnItemImage"        orm:"return_item_image"         ` // 退款凭据(DOT)
	ReturnStateId          uint    `json:"returnStateId"          orm:"return_state_id"           ` // 卖家处理状态(ENUM): 3100-【客户】提交退单;3105-退单审核;3110-收货确认;3115-退款确认;3120-客户】收款确认;3125-完成
}
