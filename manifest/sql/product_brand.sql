CREATE TABLE `product_brand` (
  `brand_id` int(10) unsigned NOT NULL AUTO_INCREMENT COMMENT '品牌编号',
  `brand_name` varchar(50) NOT NULL DEFAULT '' COMMENT '品牌名称',
  `brand_code` varchar(50) NOT NULL DEFAULT '' COMMENT '品牌拼音',
  `brand_initial` varchar(10) NOT NULL DEFAULT '' COMMENT '首字母',
  `brand_desc` text COMMENT '品牌描述',
  `category_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '所属分类',
  `brand_show_type` tinyint(3) unsigned NOT NULL DEFAULT '1' COMMENT '展示方式:1-图片;2-文字',
  `brand_image` varchar(255) NOT NULL DEFAULT '' COMMENT '品牌LOGO',
  `brand_recommend` tinyint(1) unsigned NOT NULL DEFAULT '0' COMMENT '是否推荐',
  `brand_enable` tinyint(1) unsigned NOT NULL DEFAULT '1' COMMENT '是否启用',
  `store_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '店铺编号',
  `brand_apply` tinyint(3) unsigned NOT NULL DEFAULT '1' COMMENT '品牌申请',
  `brand_bg` varchar(255) NOT NULL DEFAULT '' COMMENT '背景图',
  `brand_sort` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '排序',
  PRIMARY KEY (`brand_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='品牌表';
