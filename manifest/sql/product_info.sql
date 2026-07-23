CREATE TABLE `product_info` (
  `product_id` bigint(20) unsigned NOT NULL COMMENT '产品编号',
  `product_assist` text COMMENT '属性(JSON)',
  `product_spec` text COMMENT '规格(JSON)',
  `product_uniqid` text COMMENT '商品SKU(JSON)',
  `product_detail` longtext COMMENT '商品描述',
  `product_meta_title` varchar(255) NOT NULL DEFAULT '' COMMENT 'Meta标题',
  `product_meta_description` varchar(255) NOT NULL DEFAULT '' COMMENT 'Meta描述',
  `product_meta_keyword` varchar(255) NOT NULL DEFAULT '' COMMENT 'Meta关键字',
  `spec_ids` varchar(255) NOT NULL DEFAULT '' COMMENT '规格类别编号',
  PRIMARY KEY (`product_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品信息表';
