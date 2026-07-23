-- 用户角色表
CREATE TABLE `user_role` (
  `user_role_id`      INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '角色编号',
  `user_role_name`    VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '角色名称',
  `user_role_code`    VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '角色标识',
  `menu_ids`          TEXT         NULL     COMMENT '请求列表(DOT)',
  `user_role_ctime`   DATETIME     NULL     DEFAULT NULL COMMENT '创建时间',
  `user_role_utime`   DATETIME     NULL     DEFAULT NULL COMMENT '更新时间',
  `user_role_buildin` TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '系统内置(BOOL):1-是;0-否',
  PRIMARY KEY (`user_role_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户角色';
