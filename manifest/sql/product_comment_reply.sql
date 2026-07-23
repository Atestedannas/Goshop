CREATE TABLE `product_comment_reply` (
  `comment_reply_id` bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '回复编号',
  `comment_id` bigint(20) unsigned NOT NULL DEFAULT '0' COMMENT '评论编号',
  `user_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '评论者编号',
  `user_name` varchar(50) NOT NULL DEFAULT '' COMMENT '评论者姓名',
  `user_id_to` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '回复用户',
  `user_name_to` varchar(50) NOT NULL DEFAULT '' COMMENT '回复用户名称',
  `comment_reply_content` text COMMENT '回复内容',
  `comment_reply_time` datetime DEFAULT NULL COMMENT '回复时间',
  `comment_reply_enable` tinyint(3) unsigned NOT NULL DEFAULT '1' COMMENT '允许显示',
  `comment_reply_isadmin` tinyint(3) unsigned NOT NULL DEFAULT '0' COMMENT '管理员评价',
  PRIMARY KEY (`comment_reply_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品评论回复表';
