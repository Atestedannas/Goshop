-- 用户登录信息表
CREATE TABLE `user_login` (
  `user_id`             INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '用户编号',
  `user_active_time`    BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '激活时间',
  `user_reg_ip`         VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '注册IP',
  `user_reg_date`       DATETIME     NULL     DEFAULT NULL COMMENT '注册日期',
  `user_reg_time`       BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '注册时间',
  `user_count_login`    INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '登录次数',
  `user_lastlogin_ip`   VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '上次登录IP',
  `user_lastlogin_time` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '上次登录时间',
  `user_clientid`       VARCHAR(100) NOT NULL DEFAULT '' COMMENT 'APPCID(DOT)',
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户登录信息';
