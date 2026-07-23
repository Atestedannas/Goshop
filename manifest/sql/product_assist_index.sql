CREATE TABLE `product_assist_index` (
  `product_assist_index_id` varchar(50) NOT NULL COMMENT 'product_id-assist_id',
  `product_id` bigint(20) unsigned NOT NULL DEFAULT '0' COMMENT '商品编号',
  `assist_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '属性编号',
  `assist_item_id` varchar(50) NOT NULL DEFAULT '' COMMENT '属性值(DOT)',
  PRIMARY KEY (`product_assist_index_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品辅助属性索引表';
