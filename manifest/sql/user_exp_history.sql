-- 用户经验历史表
CREATE TABLE `user_exp_history` (
  `exp_log_id`    INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '日志编号',
  `exp_kind_id`   INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '类型(ENUM):1-获取;2-消耗',
  `exp_type_id`   INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '积分类型(ENUM):1-会员注册;2-会员登录;3-商品评论;4-购买商品;5-管理员操作;7-积分换购商品;8-积分兑换代金券',
  `user_id`       INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '会员编号',
  `exp_log_value` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '可用经验',
  `user_exp`      INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '当前经验',
  `exp_log_time`  DATETIME     NULL     DEFAULT NULL COMMENT '创建时间',
  `exp_log_desc`  VARCHAR(255) NOT NULL DEFAULT '' COMMENT '描述',
  `store_id`      INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属店铺',
  `exp_log_date`  DATETIME     NULL     DEFAULT NULL COMMENT '获得经验的日期',
  PRIMARY KEY (`exp_log_id`),
  KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户经验历史';
