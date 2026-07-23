-- 用户积分历史表
CREATE TABLE `user_points_history` (
  `points_log_id`     BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '记录编号',
  `points_kind_id`    INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '类型(ENUM):1-获取积分;2-消费积分',
  `points_type_id`    INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '积分类型(ENUM):1-会员注册;2-会员登录;3-商品评论;4-购买商品;5-管理员操作;7-积分换购商品;8-积分兑换代金券',
  `user_id`           INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '会员编号',
  `points_log_points` DECIMAL(10,2)   NOT NULL DEFAULT 0.00 COMMENT '可用积分',
  `user_points`       DECIMAL(10,2)   NOT NULL DEFAULT 0.00 COMMENT '当前积分',
  `points_log_time`   BIGINT          NOT NULL DEFAULT 0 COMMENT '创建时间',
  `points_log_desc`   VARCHAR(255)    NOT NULL DEFAULT '' COMMENT '描述',
  `store_id`          INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '所属店铺',
  `points_log_date`   DATETIME        NULL     DEFAULT NULL COMMENT '积分日期',
  `user_id_other`     INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '交互会员',
  `points_log_state`  TINYINT(1)      NOT NULL DEFAULT 0 COMMENT '领取状态(BOOL):0-未领取;1-已领取',
  `ext_id`            VARCHAR(100)    NOT NULL DEFAULT '' COMMENT '关联单号',
  PRIMARY KEY (`points_log_id`),
  KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户积分历史';
