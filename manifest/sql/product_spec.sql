CREATE TABLE `product_spec` (
  `spec_id` int(10) unsigned NOT NULL AUTO_INCREMENT COMMENT '规格编号',
  `spec_name` varchar(50) NOT NULL DEFAULT '' COMMENT '规格名称',
  `spec_remark` varchar(255) NOT NULL DEFAULT '' COMMENT '规格注释',
  `spec_format` varchar(20) NOT NULL DEFAULT 'text' COMMENT '显示类型:text-文字;image-图片',
  `spec_sort` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '排序',
  `category_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '分类编号',
  `spec_buildin` tinyint(1) unsigned NOT NULL DEFAULT '0' COMMENT '系统内置',
  PRIMARY KEY (`spec_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品规格表';
