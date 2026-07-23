-- 用户商品浏览记录表
CREATE TABLE `user_product_browse` (
  `product_browse_id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '浏览编号',
  `item_id`           BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '商品编号',
  `user_id`           INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '会员编号',
  `browse_date`       DATETIME        NULL     DEFAULT NULL COMMENT '浏览日期',
  `browse_time`       BIGINT          NOT NULL DEFAULT 0 COMMENT '浏览时间',
  `category_id`       INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '商品分类',
  PRIMARY KEY (`product_browse_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_item_id` (`item_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户商品浏览记录';
