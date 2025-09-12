CREATE TABLE `enterprise_node` (
                                   `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
                                   `enterprise_name` varchar(200) NOT NULL COMMENT '企业名称',
                                   `unified_code` varchar(50) NOT NULL COMMENT '统一社会信用代码',
                                   `ma_org_id` bigint UNSIGNED NOT NULL COMMENT '关联MA注册服务机构ID',
                                   `ma_prefix` varchar(100) NOT NULL COMMENT '企业MA前缀（如MA.156.1000.1111）',
                                   `contact_person` varchar(50) DEFAULT NULL COMMENT '联系人',
                                   `contact_phone` varchar(20) DEFAULT NULL COMMENT '联系电话',
                                   `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态：0-待审核，1-正常，2-禁用',
                                   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                   `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                                   PRIMARY KEY (`id`),
                                   UNIQUE KEY `uk_unified_code` (`unified_code`),
                                   UNIQUE KEY `uk_ma_prefix` (`ma_prefix`),
                                   KEY `idx_ma_org_id` (`ma_org_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='企业节点表';