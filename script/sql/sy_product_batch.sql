CREATE TABLE `sy_product_batch` (
                                 `id` bigint(20) NOT NULL AUTO_INCREMENT,
                                 `company_id` bigint(20) NOT NULL COMMENT '生产企业ID',
                                 `product_name` varchar(100) NOT NULL COMMENT '产品名称',
                                 `batch_no` varchar(50) NOT NULL COMMENT '批次号',
                                 `production_date` date NOT NULL COMMENT '生产日期',
                                 `expiration_date` date DEFAULT NULL COMMENT '过期日期',
                                 `ingredients` text COMMENT '原料信息',
                                 `production_process` text COMMENT '生产工艺',
                                 `quality_test` text COMMENT '质检信息',
                                 `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态:0-废弃,1-正常',
                                 `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                 `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                                 PRIMARY KEY (`id`),
                                 UNIQUE KEY `idx_batch_no` (`batch_no`),
                                 KEY `idx_company_id` (`company_id`),
                                 KEY `idx_production_date` (`production_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='产品批次表';