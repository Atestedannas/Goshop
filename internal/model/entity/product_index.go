// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductIndex is the golang structure for table product_index.
type ProductIndex struct {
	ProductId                uint64  `json:"productId"                orm:"product_id"                  ` // 产品编号
	ProductNumber            string  `json:"productNumber"            orm:"product_number"              ` // SPU商家编码
	ProductName              string  `json:"productName"              orm:"product_name"                ` // 产品名称
	ProductNameIndex         string  `json:"productNameIndex"         orm:"product_name_index"          ` // 名称索引关键词(DOT)
	StoreId                  uint    `json:"storeId"                  orm:"store_id"                    ` // 店铺编号
	StoreIsOpen              bool    `json:"storeIsOpen"              orm:"store_is_open"               ` // 店铺状态(BOOL):0-关闭;1-运营中
	StoreType                uint    `json:"storeType"                orm:"store_type"                  ` // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreCategoryIds         string  `json:"storeCategoryIds"         orm:"store_category_ids"          ` // 店铺分类(DOT)
	CategoryId               uint    `json:"categoryId"               orm:"category_id"                 ` // 商品分类
	CourseCategoryId         uint    `json:"courseCategoryId"         orm:"course_category_id"          ` // 课程分类
	TypeId                   uint    `json:"typeId"                   orm:"type_id"                     ` // 类型编号
	ProductQuantity          uint    `json:"productQuantity"          orm:"product_quantity"            ` // 商品库存
	ProductWarnQuantity      uint    `json:"productWarnQuantity"      orm:"product_warn_quantity"       ` // 预警数量
	BrandId                  uint    `json:"brandId"                  orm:"brand_id"                    ` // 品牌编号
	ProductServiceTypeIds    string  `json:"productServiceTypeIds"    orm:"product_service_type_ids"    ` // 售后服务(DOT)
	ProductStateId           uint    `json:"productStateId"           orm:"product_state_id"            ` // 商品状态(ENUM):1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	ProductSaleDistrictIds   string  `json:"productSaleDistrictIds"   orm:"product_sale_district_ids"   ` // 销售区域(DOT)
	ProductVerifyId          uint    `json:"productVerifyId"          orm:"product_verify_id"           ` // 商品审核(ENUM):3001-审核通过;3002-审核中;3000-审核未通过
	ProductIsInvoices        bool    `json:"productIsInvoices"        orm:"product_is_invoices"         ` // 是否开票(BOOL): 1-是; 0-否
	ProductIsReturn          bool    `json:"productIsReturn"          orm:"product_is_return"           ` // 允许退换货(BOOL): 1-是; 0-否
	ProductIsRecommend       bool    `json:"productIsRecommend"       orm:"product_is_recommend"        ` // 商品推荐(BOOL):1-是; 0-否
	ProductStockStatus       uint    `json:"productStockStatus"       orm:"product_stock_status"        ` // 缺货状态(ENUM):1-有现货;2-预售商品;3-缺货;4-2至3天
	KindId                   uint    `json:"kindId"                   orm:"kind_id"                     ` // 商品种类:1201-实物;1202-虚拟
	ActivityTypeIds          string  `json:"activityTypeIds"          orm:"activity_type_ids"           ` // 参与活动(DOT)
	ContractTypeIds          string  `json:"contractTypeIds"          orm:"contract_type_ids"           ` // 消费者保障(DOT)
	ProductAssistData        string  `json:"productAssistData"        orm:"product_assist_data"         ` // 辅助属性值列(DOT)
	ProductUnitPriceMin      float64 `json:"productUnitPriceMin"      orm:"product_unit_price_min"      ` // 最低单价
	ProductUnitPriceMax      float64 `json:"productUnitPriceMax"      orm:"product_unit_price_max"      ` // 最高单价
	ProductUnitPointsMin     float64 `json:"productUnitPointsMin"     orm:"product_unit_points_min"     ` // 商品积分
	ProductUnitPointsMax     float64 `json:"productUnitPointsMax"     orm:"product_unit_points_max"     ` // 商品积分
	ProductSaleNum           uint    `json:"productSaleNum"           orm:"product_sale_num"            ` // 销售数量
	ProductFavoriteNum       uint    `json:"productFavoriteNum"       orm:"product_favorite_num"        ` // 收藏数量
	ProductClick             uint    `json:"productClick"             orm:"product_click"               ` // 点击数量
	ProductEvaluationNum     uint    `json:"productEvaluationNum"     orm:"product_evaluation_num"      ` // 评价次数
	ProductRegionDistrictIds string  `json:"productRegionDistrictIds" orm:"product_region_district_ids" ` // 所属区域(DOT)
	ProductFreight           float64 `json:"productFreight"           orm:"product_freight"             ` // 运费:包邮为0
	ProductTags              string  `json:"productTags"              orm:"product_tags"                ` // 商品标签(DOT)
	StoreIsSelfsupport       bool    `json:"storeIsSelfsupport"       orm:"store_is_selfsupport"        ` // 是否自营(BOOL):1-自营;0-非自营
	ProductSpEnable          bool    `json:"productSpEnable"          orm:"product_sp_enable"           ` // 允许分销(BOOL):1-启用分销;0-禁用分销
	ProductDistEnable        bool    `json:"productDistEnable"        orm:"product_dist_enable"         ` // 三级分销允许分销(BOOL):1-启用分销;0-禁用分销
	ProductAddTime           uint64  `json:"productAddTime"           orm:"product_add_time"            ` // 添加时间
	ProductSaleTime          uint64  `json:"productSaleTime"          orm:"product_sale_time"           ` // 上架时间
	ProductOrder             uint    `json:"productOrder"             orm:"product_order"               ` // 排序
	ProductSrcId             int64   `json:"productSrcId"             orm:"product_src_id"              ` // 产品来源编号
	MarketCategoryId         string  `json:"marketCategoryId"         orm:"market_category_id"          ` // 所属商圈(DOT)
	StoreLatitude            float64 `json:"storeLatitude"            orm:"store_latitude"              ` // 纬度
	StoreLongitude           float64 `json:"storeLongitude"           orm:"store_longitude"             ` // 经度
	ProductIsVideo           uint    `json:"productIsVideo"           orm:"product_is_video"            ` // 是否视频(BOOL):1-有视频;0-无视频
	ProductTransportId       string  `json:"productTransportId"       orm:"product_transport_id"        ` // 配送服务(ENUM):1001-快递发货;1002-到店自提;1003-上门服务
	SubsiteId                uint    `json:"subsiteId"                orm:"subsite_id"                  ` // 所属分站:0-总站
	ProductIsLock            bool    `json:"productIsLock"            orm:"product_is_lock"             ` // 是否锁定(BOOL):0-未锁定; 1-锁定
	ProductInventoryLock     uint    `json:"productInventoryLock"     orm:"product_inventory_lock"      ` // 库存锁定(ENUM):1001-下单锁定;1002-支付锁定
	ProductFrom              uint    `json:"productFrom"              orm:"product_from"                ` // 商品来源(ENUM):1000-发布;1001-天猫;1002-淘宝;1003-阿里巴巴;1004-京东
	Version                  uint    `json:"version"                  orm:"version"                     ` // 乐观锁
}
