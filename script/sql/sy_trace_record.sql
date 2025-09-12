CREATE TABLE `sy_trace_record` (
                                `id` bigint(20) NOT NULL AUTO_INCREMENT,
                                `trace_code_id` bigint(20) NOT NULL COMMENT '溯源码ID',
                                `user_id` bigint(20) DEFAULT NULL COMMENT '用户ID',
                                `user_type` tinyint(4) DEFAULT NULL COMMENT '用户类型',
                                `ip` varchar(50) DEFAULT NULL COMMENT '访问IP',
                                `location` varchar(100) DEFAULT NULL COMMENT '地理位置',
                                `device` varchar(200) DEFAULT NULL COMMENT '设备信息',
                                `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                PRIMARY KEY (`id`),
                                KEY `idx_trace_code_id` (`trace_code_id`),
                                KEY `idx_create_time` (`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='追溯记录表';