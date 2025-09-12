CREATE TABLE `sy_trace_code` (
                              `id` bigint(20) NOT NULL AUTO_INCREMENT,
                              `code` varchar(50) NOT NULL COMMENT '溯源码',
                              `batch_id` bigint(20) NOT NULL COMMENT '关联批次ID',
                              `status` tinyint(4) NOT NULL DEFAULT '0' COMMENT '码状态:0-未激活,1-绿码,2-黄码,3-红码',
                              `activate_time` datetime DEFAULT NULL COMMENT '激活时间',
                              `last_trace_time` datetime DEFAULT NULL COMMENT '最后追溯时间',
                              `trace_count` int(11) NOT NULL DEFAULT '0' COMMENT '追溯次数',
                              `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
                              `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                              PRIMARY KEY (`id`),
                              UNIQUE KEY `idx_code` (`code`),
                              KEY `idx_batch_id` (`batch_id`),
                              KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='溯源码表';