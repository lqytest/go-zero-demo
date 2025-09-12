CREATE TABLE `sy_supervise_check` (
                                   `id` bigint(20) NOT NULL AUTO_INCREMENT,
                                   `company_id` bigint(20) NOT NULL COMMENT '企业ID',
                                   `batch_id` bigint(20) NOT NULL COMMENT '批次ID',
                                   `check_type` tinyint(4) NOT NULL COMMENT '抽检类型:1-日常抽检,2-专项抽检,3-投诉抽检',
                                   `check_item` varchar(100) NOT NULL COMMENT '抽检项目',
                                   `check_standard` varchar(200) DEFAULT NULL COMMENT '检测标准',
                                   `check_result` tinyint(4) NOT NULL COMMENT '检测结果:1-合格,2-不合格',
                                   `checker` varchar(50) NOT NULL COMMENT '检测人员',
                                   `check_time` datetime NOT NULL COMMENT '检测时间',
                                   `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态:0-无效,1-有效',
                                   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                   `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                                   PRIMARY KEY (`id`),
                                   KEY `idx_company_id` (`company_id`),
                                   KEY `idx_batch_id` (`batch_id`),
                                   KEY `idx_check_time` (`check_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='抽检记录表';