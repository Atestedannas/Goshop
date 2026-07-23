-- 用户支付密码表
CREATE TABLE `user_pay` (
  `user_id`         INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '用户编号',
  `user_pay_passwd` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '支付确认密码',
  `user_pay_salt`   VARCHAR(32)  NOT NULL DEFAULT '' COMMENT 'salt',
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户支付密码';
