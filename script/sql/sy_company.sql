CREATE TABLE `sy_company` (
                           `id` bigint(20) NOT NULL AUTO_INCREMENT,
                           `user_id` bigint(20) NOT NULL COMMENT '关联用户ID',
                           `name` varchar(100) NOT NULL COMMENT '企业名称',
                           `type` tinyint(4) NOT NULL COMMENT '类型:1-生产经营企业,2-学校,3-养老机构',
                           `license_no` varchar(50) DEFAULT '' COMMENT '许可证编号',
                           `address` varchar(200) DEFAULT '' COMMENT '地址',
                           `contact_person` varchar(50) DEFAULT '' COMMENT '联系人',
                           `contact_phone` varchar(20) DEFAULT '' COMMENT '联系电话',
                           `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态:0-停用,1-启用',
                           `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
                           `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                           PRIMARY KEY (`id`),
                           KEY `idx_user_id` (`user_id`),
                           KEY `idx_type` (`type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='企业信息表';