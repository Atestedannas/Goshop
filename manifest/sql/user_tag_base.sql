-- 用户标签基础表
CREATE TABLE `user_tag_base` (
  `tag_id`       INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '标签编码',
  `tag_title`    VARCHAR(100) NOT NULL DEFAULT '' COMMENT '标签标题',
  `tag_group_id` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属分类',
  `tag_sort`     INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '配置排序:从小到大',
  `tag_enable`   TINYINT(1)   NOT NULL DEFAULT 1 COMMENT '是否启用(BOOL):0-禁用;1-启用',
  `tag_buildin`  TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '系统内置(BOOL):1-是;0-否',
  PRIMARY KEY (`tag_id`),
  KEY `idx_tag_group_id` (`tag_group_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户标签基础';
