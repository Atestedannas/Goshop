// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductIndex is the golang structure of table product_index for DAO operations like Where/Data.
type ProductIndex struct {
	g.Meta                   `orm:"table:product_index, do:true"`
	ProductId                any // 产品编号
	ProductNumber            any // SPU商家编码
	ProductName              any // 产品名称
	ProductNameIndex         any // 名称索引关键词
	StoreId                  any // 店铺编号
	StoreIsOpen              any // 店铺状态
	StoreType                any // 店铺类型
	StoreCategoryIds         any // 店铺分类
	CategoryId               any // 商品分类
	CourseCategoryId         any // 课程分类
	TypeId                   any // 类型编号
	ProductQuantity          any // 商品库存
	ProductWarnQuantity      any // 预警数量
	BrandId                  any // 品牌编号
	ProductServiceTypeIds    any // 售后服务
	ProductStateId           any // 商品状态
	ProductSaleDistrictIds   any // 销售区域
	ProductVerifyId          any // 商品审核
	ProductIsInvoices        any // 是否开票
	ProductIsReturn          any // 允许退换货
	ProductIsRecommend       any // 商品推荐
	ProductStockStatus       any // 缺货状态
	KindId                   any // 商品种类
	ActivityTypeIds          any // 参与活动
	ContractTypeIds          any // 消费者保障
	ProductAssistData        any // 辅助属性值列
	ProductUnitPriceMin      any // 最低单价
	ProductUnitPriceMax      any // 最高单价
	ProductUnitPointsMin     any // 商品积分
	ProductUnitPointsMax     any // 商品积分
	ProductSaleNum           any // 销售数量
	ProductFavoriteNum       any // 收藏数量
	ProductClick             any // 点击数量
	ProductEvaluationNum     any // 评价次数
	ProductRegionDistrictIds any // 所属区域
	ProductFreight           any // 运费
	ProductTags              any // 商品标签
	StoreIsSelfsupport       any // 是否自营
	ProductSpEnable          any // 允许分销
	ProductDistEnable        any // 三级分销
	ProductAddTime           any // 添加时间
	ProductSaleTime          any // 上架时间
	ProductOrder             any // 排序
	ProductSrcId             any // 产品来源编号
	MarketCategoryId         any // 所属商圈
	StoreLatitude            any // 纬度
	StoreLongitude           any // 经度
	ProductIsVideo           any // 是否视频
	ProductTransportId       any // 配送服务
	SubsiteId                any // 所属分站
	ProductIsLock            any // 是否锁定
	ProductInventoryLock     any // 库存锁定
	ProductFrom              any // 商品来源
	Version                  any // 乐观锁
}
