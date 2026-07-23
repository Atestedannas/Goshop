-- 用户优惠券表
CREATE TABLE `user_voucher` (
  `user_voucher_id`         INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '代金券编号',
  `activity_id`             INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '代金券模版编号',
  `activity_name`           VARCHAR(100) NOT NULL DEFAULT '' COMMENT '代金券名称',
  `voucher_state_id`        INT UNSIGNED NOT NULL DEFAULT 1501 COMMENT '状态:1501-未用;1502-已用;1503-过期;1504-收回',
  `user_voucher_time`       DATETIME     NULL     DEFAULT NULL COMMENT '发放日期',
  `user_id`                 INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属用户',
  `order_id`                VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '订单编号',
  `user_voucher_activetime` DATETIME     NULL     DEFAULT NULL COMMENT '使用时间',
  `voucher_price`           DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '可抵扣价格',
  `voucher_subtotal`        DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '使用订单金额',
  `voucher_start_date`      BIGINT       NOT NULL DEFAULT 0 COMMENT '生效时间',
  `voucher_end_date`        BIGINT       NOT NULL DEFAULT 0 COMMENT '失效时间',
  `store_id`                INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属店铺编号',
  `item_id`                 VARCHAR(500) NOT NULL DEFAULT '' COMMENT '单品优惠商品编号(DOT)',
  `voucher_type`            TINYINT      NOT NULL DEFAULT 0 COMMENT '类型:0-普通;1-免拼',
  `writeoff_code`           VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '线下提货码',
  `activity_rule`           TEXT         NULL     DEFAULT NULL COMMENT '活动规则(JSON)',
  PRIMARY KEY (`user_voucher_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_activity_id` (`activity_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户优惠券';
