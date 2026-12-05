-- 用户认证基础表
-- 注意：列名必须与 internal/model/entity/user_base.go 的 orm 标签一致。
-- 登录用 password 列存 bcrypt 哈希；原 user_password/user_salt 已废弃。
CREATE TABLE `user_base` (
  `user_id`      INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '用户编号',
  `user_account` VARCHAR(100) NOT NULL DEFAULT '' COMMENT '用户账号',
  `password`     VARCHAR(255) NOT NULL DEFAULT '' COMMENT '密码（bcrypt 哈希）',
  `nickname`     VARCHAR(100) NOT NULL DEFAULT '' COMMENT '昵称',
  `avatar`       VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像',
  `gender`       TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '性别',
  `user_status`  TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态(1:正常)',
  `created_time` DATETIME NULL DEFAULT NULL COMMENT '注册时间',
  `updated_time` DATETIME NULL DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`user_id`),
  UNIQUE KEY `uk_user_account` (`user_account`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户认证基础';
