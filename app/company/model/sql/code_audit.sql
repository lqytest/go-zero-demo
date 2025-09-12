CREATE TABLE `code_audit` (
                              `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
                              `trace_code_id` bigint UNSIGNED NOT NULL COMMENT '关联溯源码ID',
                              `audit_user_id` bigint UNSIGNED NOT NULL COMMENT '审核人员ID',
                              `audit_opinion` varchar(500) DEFAULT NULL COMMENT '审核意见',
                              `audit_status` tinyint NOT NULL COMMENT '审核状态：0-待审核，1-通过，2-驳回',
                              `audit_time` datetime DEFAULT NULL COMMENT '审核时间',
                              `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
                              `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                              PRIMARY KEY (`id`),
                              KEY `idx_trace_code_id` (`trace_code_id`),
                              KEY `idx_audit_status` (`audit_status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='生码审核表';