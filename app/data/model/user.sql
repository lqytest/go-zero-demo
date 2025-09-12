CREATE TABLE `test_user` (
                             `id` int(11) NOT NULL AUTO_INCREMENT COMMENT '自增主键',
                             `username` varchar(50) NOT NULL COMMENT '用户名',
                             `email` varchar(100) NOT NULL COMMENT '邮箱',
                             `create_time` datetime NOT NULL COMMENT '创建时间',
                             `age` tinyint(3) unsigned DEFAULT NULL COMMENT '年龄（18-67岁随机）',
                             PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=10001 DEFAULT CHARSET=utf8mb4 COMMENT='测试用户表';