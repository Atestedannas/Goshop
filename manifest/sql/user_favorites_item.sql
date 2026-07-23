-- 用户收藏商品表
CREATE TABLE `user_favorites_item` (
  `favorites_item_id`   INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '收藏编号',
  `user_id`             INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '用户编号',
  `item_id`             BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '商品编号',
  `favorites_item_time` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '收藏时间',
  PRIMARY KEY (`favorites_item_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_item_id` (`item_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户收藏商品';
