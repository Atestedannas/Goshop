-- 用户登录历史表
CREATE TABLE `user_login_history` (
  `user_login_history_id` INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '日志编号',
  `user_id`               INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '用户编号',
  `user_account`          VARCHAR(100) NOT NULL DEFAULT '' COMMENT '用户账号',
  `user_login_ip`         VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '登录IP',
  `user_login_time`       BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '登录时间',
  `user_login_state`      TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '登录状态(BOOL):0-登录失败;1-登录成功',
  PRIMARY KEY (`user_login_history_id`),
  KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户登录历史';
