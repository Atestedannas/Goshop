-- 用户发票表
CREATE TABLE `user_invoice` (
  `user_invoice_id`         INT          NOT NULL AUTO_INCREMENT COMMENT '发票编号',
  `user_id`                 INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属用户',
  `invoice_title`           VARCHAR(100) NOT NULL DEFAULT '' COMMENT '发票抬头',
  `invoice_company_code`    VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '纳税人识别号',
  `invoice_content`         VARCHAR(200) NOT NULL DEFAULT '' COMMENT '发票内容',
  `invoice_is_company`      TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '公司开票:0-个人;1-公司',
  `invoice_is_electronic`   TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '电子发票:0-纸质;1-电子',
  `invoice_type`            TINYINT      NOT NULL DEFAULT 1 COMMENT '发票类型:1-普通;2-增值税专用',
  `invoice_datetime`        DATETIME     NULL     DEFAULT NULL COMMENT '添加时间',
  `invoice_address`         VARCHAR(200) NOT NULL DEFAULT '' COMMENT '单位地址',
  `invoice_phone`           VARCHAR(20)  NOT NULL DEFAULT '' COMMENT '单位电话',
  `invoice_bankname`        VARCHAR(100) NOT NULL DEFAULT '' COMMENT '开户银行',
  `invoice_bankaccount`     VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '银行账号',
  `invoice_contact_mobile`  VARCHAR(20)  NOT NULL DEFAULT '' COMMENT '收票人手机',
  `invoice_contact_email`   VARCHAR(100) NOT NULL DEFAULT '' COMMENT '收票人邮箱',
  `invoice_is_default`      TINYINT      NOT NULL DEFAULT 0 COMMENT '是否默认',
  `invoice_contact_name`    VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '收票人',
  `invoice_contact_area`    VARCHAR(100) NOT NULL DEFAULT '' COMMENT '收票人地区',
  `invoice_contact_address` VARCHAR(200) NOT NULL DEFAULT '' COMMENT '收票详细地址',
  PRIMARY KEY (`user_invoice_id`),
  KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户发票';
