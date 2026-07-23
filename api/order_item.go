package api

import "github.com/gogf/gf/v2/frame/g"

// OrderItem 订单商品
type OrderItem struct {
	ListReq   OrderItemListReq
	ListRes   OrderItemListRes
	AddReq    OrderItemAddReq
	AddRes    OrderItemAddRes
	EditReq   OrderItemEditReq
	EditRes   OrderItemEditRes
	RemoveReq OrderItemRemoveReq
	RemoveRes OrderItemRemoveRes
}

type OrderItemListReq struct {
	g.Meta  `path:"/api/order/item/list" method:"GET" tags:"订单商品"`
	OrderId string `json:"orderId"` // 订单编号
	Page    int    `json:"page" d:"1"`
	Size    int    `json:"size" d:"20"`
}

type OrderItemListRes struct {
	Items []OrderItemItem `json:"items"`
	Total int             `json:"total"`
	Page  int             `json:"page"`
	Size  int             `json:"size"`
}

type OrderItemItem struct {
	OrderItemId                  uint64  `json:"orderItemId"`                  // 编号
	OrderId                      string  `json:"orderId"`                      // 订单编号
	UserId                       uint    `json:"userId"`                       // 买家编号
	StoreId                      uint    `json:"storeId"`                      // 店铺编号
	ProductId                    uint64  `json:"productId"`                    // 产品编号
	ProductName                  string  `json:"productName"`                  // 商品名称
	ItemId                       uint64  `json:"itemId"`                       // 货品编号
	ItemName                     string  `json:"itemName"`                     // 商品名称
	CategoryId                   uint    `json:"categoryId"`                   // 分类编号
	ItemCostPrice                float64 `json:"itemCostPrice"`                // 成本价
	ItemUnitPrice                float64 `json:"itemUnitPrice"`                // 商品价格单价
	ItemUnitPoints               float64 `json:"itemUnitPoints"`               // 资源1单价
	ItemUnitSp                   float64 `json:"itemUnitSp"`                   // 资源2单价
	OrderItemSalePrice           float64 `json:"orderItemSalePrice"`           // 商品实际成交价单价
	OrderItemQuantity            uint    `json:"orderItemQuantity"`            // 商品数量
	OrderItemInventoryLock       uint    `json:"orderItemInventoryLock"`       // 库存锁定
	OrderItemImage               string  `json:"orderItemImage"`               // 商品图片
	OrderItemReturnNum           uint    `json:"orderItemReturnNum"`           // 退货数量
	OrderItemReturnSubtotal      float64 `json:"orderItemReturnSubtotal"`      // 退款总额
	OrderItemReturnAgreeAmount   float64 `json:"orderItemReturnAgreeAmount"`   // 退款金额
	OrderItemAmount              float64 `json:"orderItemAmount"`              // 商品实际总金额
	OrderItemDiscountAmount      float64 `json:"orderItemDiscountAmount"`      // 优惠金额
	OrderItemAdjustFee           float64 `json:"orderItemAdjustFee"`           // 手工调整金额
	OrderItemPointsFee           float64 `json:"orderItemPointsFee"`           // 积分费用
	OrderItemPointsAdd           float64 `json:"orderItemPointsAdd"`           // 赠送积分
	OrderItemPaymentAmount       float64 `json:"orderItemPaymentAmount"`       // 实付金额
	OrderItemEvaluationStatus    uint    `json:"orderItemEvaluationStatus"`    // 评价状态
	ActivityTypeId               uint    `json:"activityTypeId"`               // 活动类型
	ActivityId                   uint    `json:"activityId"`                   // 促销活动ID
	ActivityCode                 string  `json:"activityCode"`                 // 礼包兑换码
	OrderItemCommissionRate      float64 `json:"orderItemCommissionRate"`      // 分佣金比例
	OrderItemCommissionFee       float64 `json:"orderItemCommissionFee"`       // 佣金
	OrderItemCommissionFeeRefund float64 `json:"orderItemCommissionFeeRefund"` // 退款佣金
	PolicyDiscountrate           float64 `json:"policyDiscountrate"`           // 价格策略折扣率
	OrderItemVoucher             float64 `json:"orderItemVoucher"`             // 分配优惠券额度
	OrderItemReduce              float64 `json:"orderItemReduce"`              // 分配满减额度
	OrderItemNote                string  `json:"orderItemNote"`                // 备注
	OrderItemFile                string  `json:"orderItemFile"`                // 订单附件
	OrderItemConfirmFile         string  `json:"orderItemConfirmFile"`         // 商家附件
	OrderItemConfirmStatus       bool    `json:"orderItemConfirmStatus"`       // 买家确认状态
	OrderItemSalerId             uint    `json:"orderItemSalerId"`             // 单品分销者
	ItemSrcId                    int64   `json:"itemSrcId"`                    // 分销商品编号
	OrderItemSupplierSync        bool    `json:"orderItemSupplierSync"`        // 拆单同步状态
	SrcOrderId                   string  `json:"srcOrderId"`                   // 来源订单
	OrderItemReturnAgreeNum      uint    `json:"orderItemReturnAgreeNum"`      // 同意退货数量
	OrderGiveId                  uint    `json:"orderGiveId"`                  // 满返优惠券id
	Version                      uint    `json:"version"`                      // 版本
}

type OrderItemAddReq struct {
	g.Meta                       `path:"/api/order/item/add" method:"POST" tags:"订单商品"`
	OrderId                      string  `json:"orderId" v:"required#订单编号不能为空"`
	UserId                       uint    `json:"userId"`
	StoreId                      uint    `json:"storeId"`
	ProductId                    uint64  `json:"productId"`
	ProductName                  string  `json:"productName"`
	ItemId                       uint64  `json:"itemId"`
	ItemName                     string  `json:"itemName"`
	CategoryId                   uint    `json:"categoryId"`
	ItemCostPrice                float64 `json:"itemCostPrice"`
	ItemUnitPrice                float64 `json:"itemUnitPrice"`
	ItemUnitPoints               float64 `json:"itemUnitPoints"`
	ItemUnitSp                   float64 `json:"itemUnitSp"`
	OrderItemSalePrice           float64 `json:"orderItemSalePrice"`
	OrderItemQuantity            uint    `json:"orderItemQuantity"`
	OrderItemInventoryLock       uint    `json:"orderItemInventoryLock"`
	OrderItemImage               string  `json:"orderItemImage"`
	OrderItemReturnNum           uint    `json:"orderItemReturnNum"`
	OrderItemReturnSubtotal      float64 `json:"orderItemReturnSubtotal"`
	OrderItemReturnAgreeAmount   float64 `json:"orderItemReturnAgreeAmount"`
	OrderItemAmount              float64 `json:"orderItemAmount"`
	OrderItemDiscountAmount      float64 `json:"orderItemDiscountAmount"`
	OrderItemAdjustFee           float64 `json:"orderItemAdjustFee"`
	OrderItemPointsFee           float64 `json:"orderItemPointsFee"`
	OrderItemPointsAdd           float64 `json:"orderItemPointsAdd"`
	OrderItemPaymentAmount       float64 `json:"orderItemPaymentAmount"`
	OrderItemEvaluationStatus    uint    `json:"orderItemEvaluationStatus"`
	ActivityTypeId               uint    `json:"activityTypeId"`
	ActivityId                   uint    `json:"activityId"`
	ActivityCode                 string  `json:"activityCode"`
	OrderItemCommissionRate      float64 `json:"orderItemCommissionRate"`
	OrderItemCommissionFee       float64 `json:"orderItemCommissionFee"`
	OrderItemCommissionFeeRefund float64 `json:"orderItemCommissionFeeRefund"`
	PolicyDiscountrate           float64 `json:"policyDiscountrate"`
	OrderItemVoucher             float64 `json:"orderItemVoucher"`
	OrderItemReduce              float64 `json:"orderItemReduce"`
	OrderItemNote                string  `json:"orderItemNote"`
	OrderItemFile                string  `json:"orderItemFile"`
	OrderItemConfirmFile         string  `json:"orderItemConfirmFile"`
	OrderItemConfirmStatus       bool    `json:"orderItemConfirmStatus"`
	OrderItemSalerId             uint    `json:"orderItemSalerId"`
	ItemSrcId                    int64   `json:"itemSrcId"`
	OrderItemSupplierSync        bool    `json:"orderItemSupplierSync"`
	SrcOrderId                   string  `json:"srcOrderId"`
	OrderItemReturnAgreeNum      uint    `json:"orderItemReturnAgreeNum"`
	OrderGiveId                  uint    `json:"orderGiveId"`
	Version                      uint    `json:"version"`
}

type OrderItemAddRes struct {
	OrderItemId uint64 `json:"orderItemId"`
}

type OrderItemEditReq struct {
	g.Meta                       `path:"/api/order/item/edit" method:"POST" tags:"订单商品"`
	OrderItemId                  uint64  `json:"orderItemId" v:"required#编号不能为空"`
	OrderId                      string  `json:"orderId"`
	UserId                       uint    `json:"userId"`
	StoreId                      uint    `json:"storeId"`
	ProductId                    uint64  `json:"productId"`
	ProductName                  string  `json:"productName"`
	ItemId                       uint64  `json:"itemId"`
	ItemName                     string  `json:"itemName"`
	CategoryId                   uint    `json:"categoryId"`
	ItemCostPrice                float64 `json:"itemCostPrice"`
	ItemUnitPrice                float64 `json:"itemUnitPrice"`
	ItemUnitPoints               float64 `json:"itemUnitPoints"`
	ItemUnitSp                   float64 `json:"itemUnitSp"`
	OrderItemSalePrice           float64 `json:"orderItemSalePrice"`
	OrderItemQuantity            uint    `json:"orderItemQuantity"`
	OrderItemInventoryLock       uint    `json:"orderItemInventoryLock"`
	OrderItemImage               string  `json:"orderItemImage"`
	OrderItemReturnNum           uint    `json:"orderItemReturnNum"`
	OrderItemReturnSubtotal      float64 `json:"orderItemReturnSubtotal"`
	OrderItemReturnAgreeAmount   float64 `json:"orderItemReturnAgreeAmount"`
	OrderItemAmount              float64 `json:"orderItemAmount"`
	OrderItemDiscountAmount      float64 `json:"orderItemDiscountAmount"`
	OrderItemAdjustFee           float64 `json:"orderItemAdjustFee"`
	OrderItemPointsFee           float64 `json:"orderItemPointsFee"`
	OrderItemPointsAdd           float64 `json:"orderItemPointsAdd"`
	OrderItemPaymentAmount       float64 `json:"orderItemPaymentAmount"`
	OrderItemEvaluationStatus    uint    `json:"orderItemEvaluationStatus"`
	ActivityTypeId               uint    `json:"activityTypeId"`
	ActivityId                   uint    `json:"activityId"`
	ActivityCode                 string  `json:"activityCode"`
	OrderItemCommissionRate      float64 `json:"orderItemCommissionRate"`
	OrderItemCommissionFee       float64 `json:"orderItemCommissionFee"`
	OrderItemCommissionFeeRefund float64 `json:"orderItemCommissionFeeRefund"`
	PolicyDiscountrate           float64 `json:"policyDiscountrate"`
	OrderItemVoucher             float64 `json:"orderItemVoucher"`
	OrderItemReduce              float64 `json:"orderItemReduce"`
	OrderItemNote                string  `json:"orderItemNote"`
	OrderItemFile                string  `json:"orderItemFile"`
	OrderItemConfirmFile         string  `json:"orderItemConfirmFile"`
	OrderItemConfirmStatus       bool    `json:"orderItemConfirmStatus"`
	OrderItemSalerId             uint    `json:"orderItemSalerId"`
	ItemSrcId                    int64   `json:"itemSrcId"`
	OrderItemSupplierSync        bool    `json:"orderItemSupplierSync"`
	SrcOrderId                   string  `json:"srcOrderId"`
	OrderItemReturnAgreeNum      uint    `json:"orderItemReturnAgreeNum"`
	OrderGiveId                  uint    `json:"orderGiveId"`
	Version                      uint    `json:"version"`
}

type OrderItemEditRes struct {
	OrderItemId uint64 `json:"orderItemId"`
}

type OrderItemRemoveReq struct {
	g.Meta      `path:"/api/order/item/remove" method:"POST" tags:"订单商品"`
	OrderItemId uint64 `json:"orderItemId" v:"required#编号不能为空"`
}

type OrderItemRemoveRes struct{}
