CREATE TABLE `product_assist` (
  `assist_id` int(10) unsigned NOT NULL AUTO_INCREMENT COMMENT '辅助属性编号',
  `assist_name` varchar(50) NOT NULL DEFAULT '' COMMENT '辅助属性名称',
  `type_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '所属类型编号',
  `category_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '分类编号',
  `assist_item` varchar(255) NOT NULL DEFAULT '' COMMENT '辅助属性选项(DOT)',
  `assist_format` varchar(20) NOT NULL DEFAULT 'text' COMMENT '显示类型:select/checkbox/radio/text',
  `assist_is_search` tinyint(1) unsigned NOT NULL DEFAULT '0' COMMENT '是否被搜索',
  `assist_sort` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '排序',
  PRIMARY KEY (`assist_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品辅助属性表';
