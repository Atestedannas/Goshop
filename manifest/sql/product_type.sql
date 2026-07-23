CREATE TABLE `product_type` (
  `type_id` int(10) unsigned NOT NULL AUTO_INCREMENT COMMENT '编号',
  `type_name` varchar(50) NOT NULL DEFAULT '' COMMENT '类型名称',
  `type_remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  `category_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '分类编号',
  `spec_ids` varchar(255) NOT NULL DEFAULT '' COMMENT '规格编号(DOT)',
  `brand_ids` varchar(255) NOT NULL DEFAULT '' COMMENT '品牌编号(DOT)',
  `assist_ids` varchar(255) NOT NULL DEFAULT '' COMMENT '辅助属性(DOT)',
  `type_is_draft` tinyint(1) unsigned NOT NULL DEFAULT '0' COMMENT '是否草稿',
  `type_buildin` tinyint(1) unsigned NOT NULL DEFAULT '0' COMMENT '系统内置',
  PRIMARY KEY (`type_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品类型表';
