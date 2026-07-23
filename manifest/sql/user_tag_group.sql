-- 用户标签分组表
CREATE TABLE `user_tag_group` (
  `tag_group_id`      INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '分组编号',
  `tag_group_name`    VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '分组名称',
  `tag_group_sort`    INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '分组排序:从小到大',
  `tag_group_enable`  TINYINT(1)   NOT NULL DEFAULT 1 COMMENT '是否有效(BOOL):0-禁用;1-启用',
  `tag_group_buildin` TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '系统内置(BOOL):1-是;0-否',
  `update_time`       DATETIME     NULL     DEFAULT NULL COMMENT '更新时间',
  `create_time`       DATETIME     NULL     DEFAULT NULL COMMENT '添加时间',
  PRIMARY KEY (`tag_group_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户标签分组';
