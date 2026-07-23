-- 用户认证基础表（密码/盐值独立存储）
CREATE TABLE `user_base` (
  `user_id`       INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '用户编号',
  `user_account`  VARCHAR(100) NOT NULL DEFAULT '' COMMENT '用户账号',
  `user_password` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '用户密码',
  `user_salt`     VARCHAR(32)  NOT NULL DEFAULT '' COMMENT 'salt值',
  PRIMARY KEY (`user_id`),
  UNIQUE KEY `uk_user_account` (`user_account`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户认证基础';
