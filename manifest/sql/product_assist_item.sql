CREATE TABLE `product_assist_item` (
  `assist_item_id` int(10) unsigned NOT NULL AUTO_INCREMENT COMMENT '选项编号',
  `assist_item_name` varchar(50) NOT NULL DEFAULT '' COMMENT '选项名称',
  `assist_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '属性编号',
  `assist_item_sort` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '选项排序',
  PRIMARY KEY (`assist_item_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='辅助属性选项表';
