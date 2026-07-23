-- 用户管理员表
CREATE TABLE `user_admin` (
  `user_id`            INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '用户编号',
  `user_role_id`       INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '权限角色',
  `user_admin_ctime`   DATETIME     NULL     DEFAULT NULL COMMENT '创建时间',
  `user_admin_utime`   DATETIME     NULL     DEFAULT NULL COMMENT '更新时间',
  `user_is_superadmin` TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否超管',
  `role_id`            INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '角色编号(ENUM):0-用户;2-商家;3-门店;9-平台',
  `chain_id`           INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属门店',
  `store_id`           INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '店铺编号',
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户管理员';
