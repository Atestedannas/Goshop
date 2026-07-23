CREATE TABLE `product_tag` (
  `product_tag_id` int(10) unsigned NOT NULL AUTO_INCREMENT COMMENT '标签编号',
  `product_tag_name` varchar(50) NOT NULL DEFAULT '' COMMENT '标签名称',
  `store_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '店铺编号',
  `create_time` datetime DEFAULT NULL COMMENT '创建时间',
  `product_tag_sort` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '排序',
  PRIMARY KEY (`product_tag_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品标签表';
