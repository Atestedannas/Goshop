-- 用户购物车表
CREATE TABLE `user_cart` (
  `cart_id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '编号',
  `user_id`          INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '买家编号（登录后）',
  `guest_token_id`   VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '游客令牌ID（未登录时购物车归属）',
  `store_id`         INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '店铺编号',
  `chain_id`         INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '门店编号',
  `product_id`       BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '产品编号',
  `item_id`          BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '商品编号',
  `cart_quantity`    INT UNSIGNED    NOT NULL DEFAULT 1 COMMENT '购买商品数量',
  `cart_type`        INT UNSIGNED    NOT NULL DEFAULT 1 COMMENT '购买类型(ENUM):1-购买;2-积分兑换;3-赠品;4-活动促销',
  `activity_id`      INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '活动Id',
  `activity_item_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '加入购物车所属活动Item编号',
  `cart_select`      TINYINT(1)      NOT NULL DEFAULT 1 COMMENT '选中状态(BOOL):0-未选;1-已选',
  `cart_ttl`         BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '有效时间戳',
  `cart_time`        BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '添加时间戳',
  `cart_file`        VARCHAR(255)    NOT NULL DEFAULT '' COMMENT '文件',
  `version`          INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '版本',
  PRIMARY KEY (`cart_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_guest_token_id` (`guest_token_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户购物车';
