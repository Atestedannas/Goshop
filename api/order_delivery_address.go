package api

import "github.com/gogf/gf/v2/frame/g"

// OrderDeliveryAddress 订单配送地址
type OrderDeliveryAddress struct {
	ListReq   OrderDeliveryAddressListReq
	ListRes   OrderDeliveryAddressListRes
	AddReq    OrderDeliveryAddressAddReq
	AddRes    OrderDeliveryAddressAddRes
	EditReq   OrderDeliveryAddressEditReq
	EditRes   OrderDeliveryAddressEditRes
	RemoveReq OrderDeliveryAddressRemoveReq
	RemoveRes OrderDeliveryAddressRemoveRes
}

type OrderDeliveryAddressListReq struct {
	g.Meta  `path:"/api/order/delivery/address/list" method:"GET" tags:"订单配送地址"`
	OrderId string `json:"orderId"` // 订单编号
	Page    int    `json:"page" d:"1"`
	Size    int    `json:"size" d:"20"`
}

type OrderDeliveryAddressListRes struct {
	Items []OrderDeliveryAddressItem `json:"items"`
	Total int                        `json:"total"`
	Page  int                        `json:"page"`
	Size  int                        `json:"size"`
}

type OrderDeliveryAddressItem struct {
	OrderId      string  `json:"orderId"`
	DaName       string  `json:"daName"`
	DaIntl       string  `json:"daIntl"`
	DaMobile     string  `json:"daMobile"`
	DaTelephone  string  `json:"daTelephone"`
	DaProvinceId uint    `json:"daProvinceId"`
	DaProvince   string  `json:"daProvince"`
	DaCityId     uint    `json:"daCityId"`
	DaCity       string  `json:"daCity"`
	DaCountyId   uint    `json:"daCountyId"`
	DaCounty     string  `json:"daCounty"`
	DaAddress    string  `json:"daAddress"`
	DaPostalcode string  `json:"daPostalcode"`
	DaTagName    string  `json:"daTagName"`
	DaTime       string  `json:"daTime"`
	DaLongitude  float64 `json:"daLongitude"`
	DaLatitude   float64 `json:"daLatitude"`
}

type OrderDeliveryAddressAddReq struct {
	g.Meta       `path:"/api/order/delivery/address/add" method:"POST" tags:"订单配送地址"`
	OrderId      string  `json:"orderId" v:"required#订单编号不能为空"`
	DaName       string  `json:"daName"`
	DaIntl       string  `json:"daIntl"`
	DaMobile     string  `json:"daMobile"`
	DaTelephone  string  `json:"daTelephone"`
	DaProvinceId uint    `json:"daProvinceId"`
	DaProvince   string  `json:"daProvince"`
	DaCityId     uint    `json:"daCityId"`
	DaCity       string  `json:"daCity"`
	DaCountyId   uint    `json:"daCountyId"`
	DaCounty     string  `json:"daCounty"`
	DaAddress    string  `json:"daAddress"`
	DaPostalcode string  `json:"daPostalcode"`
	DaTagName    string  `json:"daTagName"`
	DaLongitude  float64 `json:"daLongitude"`
	DaLatitude   float64 `json:"daLatitude"`
}

type OrderDeliveryAddressAddRes struct {
	OrderId string `json:"orderId"`
}

type OrderDeliveryAddressEditReq struct {
	g.Meta       `path:"/api/order/delivery/address/edit" method:"POST" tags:"订单配送地址"`
	OrderId      string  `json:"orderId" v:"required#订单编号不能为空"`
	DaName       string  `json:"daName"`
	DaIntl       string  `json:"daIntl"`
	DaMobile     string  `json:"daMobile"`
	DaTelephone  string  `json:"daTelephone"`
	DaProvinceId uint    `json:"daProvinceId"`
	DaProvince   string  `json:"daProvince"`
	DaCityId     uint    `json:"daCityId"`
	DaCity       string  `json:"daCity"`
	DaCountyId   uint    `json:"daCountyId"`
	DaCounty     string  `json:"daCounty"`
	DaAddress    string  `json:"daAddress"`
	DaPostalcode string  `json:"daPostalcode"`
	DaTagName    string  `json:"daTagName"`
	DaLongitude  float64 `json:"daLongitude"`
	DaLatitude   float64 `json:"daLatitude"`
}

type OrderDeliveryAddressEditRes struct {
	OrderId string `json:"orderId"`
}

type OrderDeliveryAddressRemoveReq struct {
	g.Meta  `path:"/api/order/delivery/address/remove" method:"POST" tags:"订单配送地址"`
	OrderId string `json:"orderId" v:"required#订单编号不能为空"`
}

type OrderDeliveryAddressRemoveRes struct{}
