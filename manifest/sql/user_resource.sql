-- 用户资源表（资金/积分/信用/保证金等）
CREATE TABLE `user_resource` (
  `user_id`                   INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '用户编号',
  `currency_id`               INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '货币编号',
  `currency_symbol_left`      VARCHAR(10)     NOT NULL DEFAULT '' COMMENT '左符号',
  `user_money`                DECIMAL(12,2)   NOT NULL DEFAULT 0.00 COMMENT '用户资金',
  `user_money_frozen`         DECIMAL(12,2)   NOT NULL DEFAULT 0.00 COMMENT '冻结资金:待结算余额',
  `user_recharge_card`        DECIMAL(12,2)   NOT NULL DEFAULT 0.00 COMMENT '充值卡余额',
  `user_recharge_card_frozen` DECIMAL(12,2)   NOT NULL DEFAULT 0.00 COMMENT '冻结充值卡:待结算',
  `user_points`               DECIMAL(12,2)   NOT NULL DEFAULT 0.00 COMMENT '积分',
  `user_points_frozen`        DECIMAL(12,2)   NOT NULL DEFAULT 0.00 COMMENT '冻结积分',
  `user_exp`                  BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '平台总经验',
  `user_credit`               DECIMAL(12,2)   NOT NULL DEFAULT 0.00 COMMENT '可用信用',
  `user_credit_frozen`        DECIMAL(12,2)   NOT NULL DEFAULT 0.00 COMMENT '冻结额度',
  `user_credit_used`          DECIMAL(12,2)   NOT NULL DEFAULT 0.00 COMMENT '使用信用',
  `user_credit_total`         DECIMAL(12,2)   NOT NULL DEFAULT 0.00 COMMENT '信用额度',
  `user_margin`               DECIMAL(12,2)   NOT NULL DEFAULT 0.00 COMMENT '保证金',
  `user_redpack`              DECIMAL(12,2)   NOT NULL DEFAULT 0.00 COMMENT '红包额度',
  `user_redpack_frozen`       DECIMAL(12,2)   NOT NULL DEFAULT 0.00 COMMENT '红包冻结额度',
  `user_sp`                   DECIMAL(12,2)   NOT NULL DEFAULT 0.00 COMMENT '积分2',
  `user_sp_frozen`            DECIMAL(12,2)   NOT NULL DEFAULT 0.00 COMMENT '冻结积分2',
  `version`                   INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '乐观锁',
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户资源';
