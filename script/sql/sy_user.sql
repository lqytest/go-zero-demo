CREATE TABLE `sy_user` (
                        `id` bigint(20) NOT NULL AUTO_INCREMENT,
                        `username` varchar(50) NOT NULL default '' COMMENT '用户名',
                        `password` varchar(100) NOT NULL default '' COMMENT '密码',
                        `mobile` varchar(20) DEFAULT '' COMMENT '手机号',
                        `email` varchar(50) DEFAULT '' COMMENT '邮箱',
                        `type` tinyint(4) NOT NULL default '0' COMMENT '用户类型:0-缺省,1-消费者,2-企业,3-学校,4-养老机构,5-监管部门,6-主管部门',
                        `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态:0-禁用,1-启用',
                        `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
                        `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                        PRIMARY KEY (`id`),
                        UNIQUE KEY `idx_username` (`username`),
                        UNIQUE KEY `idx_mobile` (`mobile`),
                        UNIQUE KEY `idx_email` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';