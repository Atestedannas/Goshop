-- 用户收货地址表
CREATE TABLE `user_delivery_address` (
  `ud_id`           INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '地址编号',
  `user_id`         INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '用户编号',
  `ud_name`         VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '联系人',
  `ud_intl`         VARCHAR(10)  NOT NULL DEFAULT '' COMMENT '国家编码',
  `ud_mobile`       VARCHAR(20)  NOT NULL DEFAULT '' COMMENT '手机号码',
  `ud_telephone`    VARCHAR(20)  NOT NULL DEFAULT '' COMMENT '联系电话',
  `ud_province_id`  INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '省编号',
  `ud_province`     VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '省份',
  `ud_city_id`      INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '市编号',
  `ud_city`         VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '市',
  `ud_county_id`    INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '县',
  `ud_county`       VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '县区',
  `ud_address`      VARCHAR(200) NOT NULL DEFAULT '' COMMENT '详细地址',
  `ud_postalcode`   VARCHAR(20)  NOT NULL DEFAULT '' COMMENT '邮政编码',
  `ud_tag_name`     VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '地址标签:1001-家里;1002-公司',
  `ud_longitude`    DOUBLE       NOT NULL DEFAULT 0 COMMENT '经度',
  `ud_latitude`     DOUBLE       NOT NULL DEFAULT 0 COMMENT '纬度',
  `ud_time`         DATETIME     NULL     DEFAULT NULL COMMENT '添加时间',
  `ud_is_default`   TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否默认:0-否;1-是',
  PRIMARY KEY (`ud_id`),
  KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户收货地址';
