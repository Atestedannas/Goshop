// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductIndexDao is the data access object for the table product_index.
type ProductIndexDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  ProductIndexColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// ProductIndexColumns defines and stores column names for the table product_index.
type ProductIndexColumns struct {
	ProductId                string // 产品编号
	ProductNumber            string // SPU商家编码
	ProductName              string // 产品名称
	ProductNameIndex         string // 名称索引关键词
	StoreId                  string // 店铺编号
	StoreIsOpen              string // 店铺状态
	StoreType                string // 店铺类型
	StoreCategoryIds         string // 店铺分类
	CategoryId               string // 商品分类
	CourseCategoryId         string // 课程分类
	TypeId                   string // 类型编号
	ProductQuantity          string // 商品库存
	ProductWarnQuantity      string // 预警数量
	BrandId                  string // 品牌编号
	ProductServiceTypeIds    string // 售后服务
	ProductStateId           string // 商品状态
	ProductSaleDistrictIds   string // 销售区域
	ProductVerifyId          string // 商品审核
	ProductIsInvoices        string // 是否开票
	ProductIsReturn          string // 允许退换货
	ProductIsRecommend       string // 商品推荐
	ProductStockStatus       string // 缺货状态
	KindId                   string // 商品种类
	ActivityTypeIds          string // 参与活动
	ContractTypeIds          string // 消费者保障
	ProductAssistData        string // 辅助属性值列
	ProductUnitPriceMin      string // 最低单价
	ProductUnitPriceMax      string // 最高单价
	ProductUnitPointsMin     string // 商品积分
	ProductUnitPointsMax     string // 商品积分
	ProductSaleNum           string // 销售数量
	ProductFavoriteNum       string // 收藏数量
	ProductClick             string // 点击数量
	ProductEvaluationNum     string // 评价次数
	ProductRegionDistrictIds string // 所属区域
	ProductFreight           string // 运费
	ProductTags              string // 商品标签
	StoreIsSelfsupport       string // 是否自营
	ProductSpEnable          string // 允许分销
	ProductDistEnable        string // 三级分销
	ProductAddTime           string // 添加时间
	ProductSaleTime          string // 上架时间
	ProductOrder             string // 排序
	ProductSrcId             string // 产品来源编号
	MarketCategoryId         string // 所属商圈
	StoreLatitude            string // 纬度
	StoreLongitude           string // 经度
	ProductIsVideo           string // 是否视频
	ProductTransportId       string // 配送服务
	SubsiteId                string // 所属分站
	ProductIsLock            string // 是否锁定
	ProductInventoryLock     string // 库存锁定
	ProductFrom              string // 商品来源
	Version                  string // 乐观锁
}

// productIndexColumns holds the columns for the table product_index.
var productIndexColumns = ProductIndexColumns{
	ProductId:                "product_id",
	ProductNumber:            "product_number",
	ProductName:              "product_name",
	ProductNameIndex:         "product_name_index",
	StoreId:                  "store_id",
	StoreIsOpen:              "store_is_open",
	StoreType:                "store_type",
	StoreCategoryIds:         "store_category_ids",
	CategoryId:               "category_id",
	CourseCategoryId:         "course_category_id",
	TypeId:                   "type_id",
	ProductQuantity:          "product_quantity",
	ProductWarnQuantity:      "product_warn_quantity",
	BrandId:                  "brand_id",
	ProductServiceTypeIds:    "product_service_type_ids",
	ProductStateId:           "product_state_id",
	ProductSaleDistrictIds:   "product_sale_district_ids",
	ProductVerifyId:          "product_verify_id",
	ProductIsInvoices:        "product_is_invoices",
	ProductIsReturn:          "product_is_return",
	ProductIsRecommend:       "product_is_recommend",
	ProductStockStatus:       "product_stock_status",
	KindId:                   "kind_id",
	ActivityTypeIds:          "activity_type_ids",
	ContractTypeIds:          "contract_type_ids",
	ProductAssistData:        "product_assist_data",
	ProductUnitPriceMin:      "product_unit_price_min",
	ProductUnitPriceMax:      "product_unit_price_max",
	ProductUnitPointsMin:     "product_unit_points_min",
	ProductUnitPointsMax:     "product_unit_points_max",
	ProductSaleNum:           "product_sale_num",
	ProductFavoriteNum:       "product_favorite_num",
	ProductClick:             "product_click",
	ProductEvaluationNum:     "product_evaluation_num",
	ProductRegionDistrictIds: "product_region_district_ids",
	ProductFreight:           "product_freight",
	ProductTags:              "product_tags",
	StoreIsSelfsupport:       "store_is_selfsupport",
	ProductSpEnable:          "product_sp_enable",
	ProductDistEnable:        "product_dist_enable",
	ProductAddTime:           "product_add_time",
	ProductSaleTime:          "product_sale_time",
	ProductOrder:             "product_order",
	ProductSrcId:             "product_src_id",
	MarketCategoryId:         "market_category_id",
	StoreLatitude:            "store_latitude",
	StoreLongitude:           "store_longitude",
	ProductIsVideo:           "product_is_video",
	ProductTransportId:       "product_transport_id",
	SubsiteId:                "subsite_id",
	ProductIsLock:            "product_is_lock",
	ProductInventoryLock:     "product_inventory_lock",
	ProductFrom:              "product_from",
	Version:                  "version",
}

// NewProductIndexDao creates and returns a new DAO object for table data access.
func NewProductIndexDao(handlers ...gdb.ModelHandler) *ProductIndexDao {
	return &ProductIndexDao{
		group:    "default",
		table:    "product_index",
		columns:  productIndexColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductIndexDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductIndexDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductIndexDao) Columns() ProductIndexColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductIndexDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ProductIndexDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *ProductIndexDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
