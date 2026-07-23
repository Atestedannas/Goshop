CREATE TABLE `product_image` (
  `product_image_id` bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '图片编号',
  `product_id` bigint(20) unsigned NOT NULL DEFAULT '0' COMMENT '产品编号',
  `store_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '店铺编号',
  `color_id` bigint(20) NOT NULL DEFAULT '0' COMMENT '颜色规格Id',
  `color_name` varchar(100) NOT NULL DEFAULT '' COMMENT '规格值',
  `item_image_default` varchar(255) NOT NULL DEFAULT '' COMMENT '主图',
  `item_image_other` text COMMENT '副图(DOT)',
  `item_video` varchar(255) NOT NULL DEFAULT '' COMMENT '视频地址',
  PRIMARY KEY (`product_image_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品图片表';
