-- 用户优惠券领取数量表
CREATE TABLE `user_voucher_num` (
  `uvn_id`      INT           NOT NULL AUTO_INCREMENT COMMENT '领取编号',
  `activity_id` INT UNSIGNED  NOT NULL DEFAULT 0 COMMENT '活动编号',
  `user_id`     INT UNSIGNED  NOT NULL DEFAULT 0 COMMENT '所属用户',
  `uvn_num`     INT UNSIGNED  NOT NULL DEFAULT 0 COMMENT '领取数量',
  `version`     INT UNSIGNED  NOT NULL DEFAULT 0 COMMENT '乐观锁',
  PRIMARY KEY (`uvn_id`),
  KEY `idx_user_activity` (`user_id`, `activity_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户优惠券领取数量';
