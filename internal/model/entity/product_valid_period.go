// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductValidPeriod is the golang structure for table product_valid_period.
type ProductValidPeriod struct {
	PeriodId                    uint64 `json:"periodId"                   orm:"period_id"                    `   // 有效期编号
	ProductId                   uint64 `json:"productId"                  orm:"product_id"                   `   // 产品编号
	ProductValidPeriod          uint   `json:"productValidPeriod"         orm:"product_valid_period"         `   // 有效期:1001-长期有效;1002-自定义有效期;1003-购买起有效时长年单位
	ProductValidityStart        uint64 `json:"productValidityStart"       orm:"product_validity_start"       `   // 开始时间
	ProductValidityEnd          uint64 `json:"productValidityEnd"         orm:"product_validity_end"         `   // 失效时间
	ProductValidityDuration     uint   `json:"productValidityDuration"    orm:"product_validity_duration"    `   // 有效时长单位为天
	ProductValidType            uint   `json:"productValidType"           orm:"product_valid_type"           `   // 服务类型(ENUM):1001-到店服务;1002-上门服务
	ProductServiceDateFlag      bool   `json:"productServiceDateFlag"     orm:"product_service_date_flag"    `   // 填写预约日期(BOOL):0-否;1-是
	ProductServiceContactorFlag bool   `json:"productServiceContactorFlag" orm:"product_service_contactor_flag"` // 填写联系人(BOOL):0-否;1-是
	ProductValidRefundFlag      bool   `json:"productValidRefundFlag"     orm:"product_valid_refund_flag"    `   // 支持过期退款(BOOL):0-否;1-是
}
