package api

import "github.com/gogf/gf/v2/frame/g"

// OrderLogistics 订单物流
type OrderLogistics struct {
	ListReq   OrderLogisticsListReq
	ListRes   OrderLogisticsListRes
	AddReq    OrderLogisticsAddReq
	AddRes    OrderLogisticsAddRes
	EditReq   OrderLogisticsEditReq
	EditRes   OrderLogisticsEditRes
	RemoveReq OrderLogisticsRemoveReq
	RemoveRes OrderLogisticsRemoveRes
}

type OrderLogisticsListReq struct {
	g.Meta  `path:"/api/order/logistics/list" method:"GET" tags:"订单物流"`
	OrderId string `json:"orderId"` // 订单编号
	Page    int    `json:"page" d:"1"`
	Size    int    `json:"size" d:"20"`
}

type OrderLogisticsListRes struct {
	Items []OrderLogisticsItem `json:"items"`
	Total int                  `json:"total"`
	Page  int                  `json:"page"`
	Size  int                  `json:"size"`
}

type OrderLogisticsItem struct {
	OrderLogisticsId    uint64 `json:"orderLogisticsId"`    // 订单物流编号
	OrderId             string `json:"orderId"`             // 订单编号
	StockBillId         string `json:"stockBillId"`         // 出入库单据id
	OrderTrackingNumber string `json:"orderTrackingNumber"` // 订单物流单号
	LogisticsExplain    string `json:"logisticsExplain"`    // 卖家备注发货备忘
	LogisticsTime       uint64 `json:"logisticsTime"`       // 发货时间
	LogisticsId         uint   `json:"logisticsId"`         // 对应快递公司
	ExpressName         string `json:"expressName"`         // 快递名称
	ExpressId           int    `json:"expressId"`           // 快递编号
	SsId                uint   `json:"ssId"`                // 送货编号
	LogisticsPhone      string `json:"logisticsPhone"`      // 送货联系电话
	LogisticsMobile     string `json:"logisticsMobile"`     // 送货联系手机
	LogisticsContacter  string `json:"logisticsContacter"`  // 送货联系人
	LogisticsAddress    string `json:"logisticsAddress"`    // 送货联系地址
	LogisticsPostcode   string `json:"logisticsPostcode"`   // 邮政编码
	LogisticsEnable     bool   `json:"logisticsEnable"`     // 是否有效
}

type OrderLogisticsAddReq struct {
	g.Meta              `path:"/api/order/logistics/add" method:"POST" tags:"订单物流"`
	OrderId             string `json:"orderId" v:"required#订单编号不能为空"`
	StockBillId         string `json:"stockBillId"`
	OrderTrackingNumber string `json:"orderTrackingNumber"`
	LogisticsExplain    string `json:"logisticsExplain"`
	LogisticsTime       uint64 `json:"logisticsTime"`
	LogisticsId         uint   `json:"logisticsId"`
	ExpressName         string `json:"expressName"`
	ExpressId           int    `json:"expressId"`
	SsId                uint   `json:"ssId"`
	LogisticsPhone      string `json:"logisticsPhone"`
	LogisticsMobile     string `json:"logisticsMobile"`
	LogisticsContacter  string `json:"logisticsContacter"`
	LogisticsAddress    string `json:"logisticsAddress"`
	LogisticsPostcode   string `json:"logisticsPostcode"`
	LogisticsEnable     bool   `json:"logisticsEnable"`
}

type OrderLogisticsAddRes struct {
	OrderLogisticsId uint64 `json:"orderLogisticsId"`
}

type OrderLogisticsEditReq struct {
	g.Meta              `path:"/api/order/logistics/edit" method:"POST" tags:"订单物流"`
	OrderLogisticsId    uint64 `json:"orderLogisticsId" v:"required#编号不能为空"`
	OrderId             string `json:"orderId"`
	StockBillId         string `json:"stockBillId"`
	OrderTrackingNumber string `json:"orderTrackingNumber"`
	LogisticsExplain    string `json:"logisticsExplain"`
	LogisticsTime       uint64 `json:"logisticsTime"`
	LogisticsId         uint   `json:"logisticsId"`
	ExpressName         string `json:"expressName"`
	ExpressId           int    `json:"expressId"`
	SsId                uint   `json:"ssId"`
	LogisticsPhone      string `json:"logisticsPhone"`
	LogisticsMobile     string `json:"logisticsMobile"`
	LogisticsContacter  string `json:"logisticsContacter"`
	LogisticsAddress    string `json:"logisticsAddress"`
	LogisticsPostcode   string `json:"logisticsPostcode"`
	LogisticsEnable     bool   `json:"logisticsEnable"`
}

type OrderLogisticsEditRes struct {
	OrderLogisticsId uint64 `json:"orderLogisticsId"`
}

type OrderLogisticsRemoveReq struct {
	g.Meta           `path:"/api/order/logistics/remove" method:"POST" tags:"订单物流"`
	OrderLogisticsId uint64 `json:"orderLogisticsId" v:"required#编号不能为空"`
}

type OrderLogisticsRemoveRes struct{}
