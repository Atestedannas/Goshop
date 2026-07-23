CREATE TABLE `product_log` (
  `product_id` bigint(20) unsigned NOT NULL COMMENT '产品编号',
  `product_state_id` int(10) unsigned NOT NULL DEFAULT '1001' COMMENT '商品状态',
  `product_state_pre_id` int(10) unsigned NOT NULL DEFAULT '1001' COMMENT '商品前状态',
  `product_remark` varchar(255) NOT NULL DEFAULT '' COMMENT '操作备注',
  `operate_user_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '操作人',
  `create_time` datetime DEFAULT NULL COMMENT '编辑时间',
  PRIMARY KEY (`product_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品操作日志表';
