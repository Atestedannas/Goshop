package api

import "github.com/gogf/gf/v2/frame/g"

// UserDeliveryAddress 用户收货地址 API
type UserDeliveryAddress struct {
	List      UserDeliveryAddressListReq
	ListRes   UserDeliveryAddressListRes
	Add       UserDeliveryAddressAddReq
	AddRes    UserDeliveryAddressAddRes
	Edit      UserDeliveryAddressEditReq
	EditRes   UserDeliveryAddressEditRes
	Remove    UserDeliveryAddressRemoveReq
	RemoveRes UserDeliveryAddressRemoveRes
}

// --- 列表 ---
type UserDeliveryAddressListReq struct {
	g.Meta `path:"/api/user/address/list" method:"GET" tags:"用户收货地址"`
}

type UserDeliveryAddressListRes struct {
	Items []UserDeliveryAddressItem `json:"items"`
}

type UserDeliveryAddressItem struct {
	UdId         uint    `json:"udId"`
	UserId       uint    `json:"userId"`
	UdName       string  `json:"udName"`
	UdIntl       string  `json:"udIntl"`
	UdMobile     string  `json:"udMobile"`
	UdTelephone  string  `json:"udTelephone"`
	UdProvinceId uint    `json:"udProvinceId"`
	UdProvince   string  `json:"udProvince"`
	UdCityId     uint    `json:"udCityId"`
	UdCity       string  `json:"udCity"`
	UdCountyId   uint    `json:"udCountyId"`
	UdCounty     string  `json:"udCounty"`
	UdAddress    string  `json:"udAddress"`
	UdPostalcode string  `json:"udPostalcode"`
	UdTagName    string  `json:"udTagName"`
	UdLongitude  float64 `json:"udLongitude"`
	UdLatitude   float64 `json:"udLatitude"`
	UdIsDefault  int     `json:"udIsDefault"`
}

// --- 新增 ---
type UserDeliveryAddressAddReq struct {
	g.Meta       `path:"/api/user/address/add" method:"POST" tags:"用户收货地址"`
	UdName       string  `json:"udName" v:"required#联系人不能为空"`
	UdIntl       string  `json:"udIntl"`
	UdMobile     string  `json:"udMobile" v:"required#手机号码不能为空"`
	UdTelephone  string  `json:"udTelephone"`
	UdProvinceId uint    `json:"udProvinceId"`
	UdProvince   string  `json:"udProvince"`
	UdCityId     uint    `json:"udCityId"`
	UdCity       string  `json:"udCity"`
	UdCountyId   uint    `json:"udCountyId"`
	UdCounty     string  `json:"udCounty"`
	UdAddress    string  `json:"udAddress"`
	UdPostalcode string  `json:"udPostalcode"`
	UdTagName    string  `json:"udTagName"`
	UdLongitude  float64 `json:"udLongitude"`
	UdLatitude   float64 `json:"udLatitude"`
	UdIsDefault  int     `json:"udIsDefault"`
}

type UserDeliveryAddressAddRes struct {
	UdId uint `json:"udId"`
}

// --- 编辑 ---
type UserDeliveryAddressEditReq struct {
	g.Meta       `path:"/api/user/address/edit" method:"POST" tags:"用户收货地址"`
	UdId         uint    `json:"udId" v:"required#地址ID不能为空"`
	UserId       uint    `json:"userId"`
	UdName       string  `json:"udName"`
	UdIntl       string  `json:"udIntl"`
	UdMobile     string  `json:"udMobile"`
	UdTelephone  string  `json:"udTelephone"`
	UdProvinceId uint    `json:"udProvinceId"`
	UdProvince   string  `json:"udProvince"`
	UdCityId     uint    `json:"udCityId"`
	UdCity       string  `json:"udCity"`
	UdCountyId   uint    `json:"udCountyId"`
	UdCounty     string  `json:"udCounty"`
	UdAddress    string  `json:"udAddress"`
	UdPostalcode string  `json:"udPostalcode"`
	UdTagName    string  `json:"udTagName"`
	UdLongitude  float64 `json:"udLongitude"`
	UdLatitude   float64 `json:"udLatitude"`
	UdIsDefault  int     `json:"udIsDefault"`
}

type UserDeliveryAddressEditRes struct {
	UdId uint `json:"udId"`
}

// --- 删除 ---
type UserDeliveryAddressRemoveReq struct {
	g.Meta `path:"/api/user/address/remove" method:"POST" tags:"用户收货地址"`
	UdId   uint `json:"udId" v:"required#地址ID不能为空"`
}

type UserDeliveryAddressRemoveRes struct{}
