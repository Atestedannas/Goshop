CREATE TABLE `product_meta` (
  `meta_id` varchar(50) NOT NULL COMMENT 'Meta id:data_id-meta_key',
  `data_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT 'product_id',
  `meta_key` varchar(50) NOT NULL DEFAULT '' COMMENT '键',
  `meta_value` text COMMENT '值',
  `meta_datatype` varchar(20) NOT NULL DEFAULT '' COMMENT '数据类型',
  PRIMARY KEY (`meta_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品元数据表';
