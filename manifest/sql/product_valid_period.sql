CREATE TABLE `product_valid_period` (
  `product_id` bigint(20) unsigned NOT NULL COMMENT '产品编号',
  `product_valid_period` int(10) unsigned NOT NULL DEFAULT '1001' COMMENT '有效期类型',
  `product_validity_start` bigint(20) unsigned NOT NULL DEFAULT '0' COMMENT '开始时间',
  `product_validity_end` bigint(20) unsigned NOT NULL DEFAULT '0' COMMENT '失效时间',
  `product_validity_duration` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '有效时长(天)',
  `product_valid_type` int(10) unsigned NOT NULL DEFAULT '1001' COMMENT '服务类型',
  `product_service_date_flag` tinyint(1) unsigned NOT NULL DEFAULT '0' COMMENT '填写预约日期',
  `product_service_contactor_flag` tinyint(1) unsigned NOT NULL DEFAULT '0' COMMENT '填写联系人',
  `product_valid_refund_flag` tinyint(1) unsigned NOT NULL DEFAULT '0' COMMENT '支持过期退款',
  PRIMARY KEY (`product_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品有效期表';
