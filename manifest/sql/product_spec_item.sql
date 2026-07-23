CREATE TABLE `product_spec_item` (
  `spec_item_id` int(10) unsigned NOT NULL AUTO_INCREMENT COMMENT '规格值编号',
  `store_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '店铺编号',
  `category_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '分类编号',
  `spec_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '规格编号',
  `spec_item_name` varchar(50) NOT NULL DEFAULT '' COMMENT '规格值名称',
  `spec_item_sort` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '排序',
  `spec_item_enable` tinyint(1) unsigned NOT NULL DEFAULT '1' COMMENT '是否启用',
  PRIMARY KEY (`spec_item_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品规格值表';
