CREATE TABLE `ma_organization` (
                                   `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
                                   `org_type` tinyint NOT NULL COMMENT '机构类型：1-根节点运行机构，2-注册管理机构，3-注册服务机构，4-企业节点，5-递归解析机构',
                                   `node_type` varchar(50) NOT NULL COMMENT '节点类型：MA根节点/一级节点/二级节点/三级节点/递归节点',
                                   `org_name` varchar(200) NOT NULL COMMENT '机构名称',
                                   `legal_person` varchar(50) DEFAULT NULL COMMENT '法定代表人',
                                   `contact_phone` varchar(20) DEFAULT NULL COMMENT '联系电话',
                                   `address` varchar(500) DEFAULT NULL COMMENT '地址',
                                   `business_license` varchar(255) DEFAULT NULL COMMENT '营业执照路径',
                                   `ma_prefix` varchar(100) DEFAULT NULL COMMENT 'MA标识前缀（如MA.156.1000）',
                                   `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态：0-待审核，1-正常，2-禁用',
                                   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                   `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                                   PRIMARY KEY (`id`),
                                   UNIQUE KEY `uk_ma_prefix` (`ma_prefix`),
                                   KEY `idx_org_type` (`org_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='MA标识服务机构表';