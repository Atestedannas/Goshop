CREATE TABLE `product_item_seq` (
  `product_item_seq_id` varchar(50) NOT NULL COMMENT '编号:md5(product_item_seq_val)',
  `product_item_seq_val` varchar(50) NOT NULL DEFAULT '' COMMENT '编号值',
  `item_id` bigint(20) unsigned NOT NULL DEFAULT '0' COMMENT 'SKU编号',
  `product_id` bigint(20) unsigned NOT NULL DEFAULT '0' COMMENT '产品编号',
  PRIMARY KEY (`product_item_seq_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品SKU序列号表';
