CREATE TABLE `base_code` (
                             `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
                             `code_type` tinyint NOT NULL COMMENT '码类型：1-品类码，2-土地码，3-批次码，4-单据码，5-箱码',
                             `code` varchar(100) NOT NULL COMMENT '码值（唯一）',
                             `name` varchar(100) DEFAULT NULL COMMENT '名称（如品类名称/土地名称）',
                             `rule` varchar(500) DEFAULT NULL COMMENT '生成规则',
                             `enterprise_id` bigint UNSIGNED DEFAULT NULL COMMENT '关联企业ID（土地码无企业）',
                             `ext_info` json DEFAULT NULL COMMENT '扩展信息（如土地经纬度：{"lat":"23.12","lng":"113.23"}）',
                             `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
                             `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                             PRIMARY KEY (`id`),
                             UNIQUE KEY `uk_code_type_code` (`code_type`,`code`),
                             KEY `idx_enterprise_id` (`enterprise_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='基础码表（品类/土地/批次等）';