-- 用户搜索历史表
CREATE TABLE `user_search_history` (
  `search_id`         VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '唯一标识:md5.userid.keyword',
  `search_keyword`    VARCHAR(200) NOT NULL DEFAULT '' COMMENT '搜索关键词',
  `search_char_index` VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '拼音索引',
  `search_nums`       INT UNSIGNED NOT NULL DEFAULT 1 COMMENT '搜索次数',
  `user_id`           INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '搜索用户',
  `search_time`       DATETIME     NULL     DEFAULT NULL COMMENT '搜索时间',
  `version`           INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '乐观锁',
  PRIMARY KEY (`search_id`),
  KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户搜索历史';
