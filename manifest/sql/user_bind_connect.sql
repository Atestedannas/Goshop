-- 用户绑定连接表
CREATE TABLE `user_bind_connect` (
  `bind_id`       VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '绑定标记',
  `bind_type`     INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '绑定类型(ENUM):1-mobile;2-email;13-weixin公众号',
  `user_id`       INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '用户编号',
  `bind_time`     DATETIME     NULL     DEFAULT NULL COMMENT '绑定时间',
  `bind_nickname` VARCHAR(100) NOT NULL DEFAULT '' COMMENT '用户名称',
  `bind_icon`     VARCHAR(255) NOT NULL DEFAULT '' COMMENT '用户图标',
  `bind_openid`   VARCHAR(100) NOT NULL DEFAULT '' COMMENT '访问编号',
  `bind_unionid`  VARCHAR(100) NOT NULL DEFAULT '' COMMENT 'unionid',
  `bind_active`   TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否激活(BOOL)',
  PRIMARY KEY (`bind_id`),
  KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户绑定连接';
