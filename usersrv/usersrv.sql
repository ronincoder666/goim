CREATE TABLE `user`
(
    `id`              bigint NOT NULL AUTO_INCREMENT,
    `name`            varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci  DEFAULT NULL COMMENT '用户昵称',
    `pwd`             varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci  DEFAULT NULL COMMENT '用户密码',
    `avatar`          varchar(524) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '用户头像',
    `sex`             tinyint(1) DEFAULT '1' COMMENT '0 女，1 男',
    `points`          int                                                           DEFAULT '0' COMMENT '用户积分',
    `now_money`       decimal(16, 2)                                                DEFAULT NULL COMMENT '用户余额',
    `phone`           varchar(11) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci  DEFAULT '' COMMENT '用户手机号',
    `mail`            varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci  DEFAULT NULL COMMENT '用户邮箱',
    `vip`             tinyint(1) DEFAULT '0' COMMENT '是否是 vip 0 普通，1 会员',
    `secret`          varchar(12) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci  DEFAULT NULL COMMENT '用来个人敏感信息处理',
    `last_login_time` datetime                                                      DEFAULT CURRENT_TIMESTAMP COMMENT '最后登录时间',
    `create_time`     datetime                                                      DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`     datetime                                                      DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE KEY `phone_idx` (`phone`) USING BTREE,
    KEY               `idx_sex` (`sex`) USING BTREE,
    KEY               `idx_create_time` (`create_time`) USING BTREE,
    KEY               `idx_name` (`name`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=1 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci ROW_FORMAT=DYNAMIC COMMENT='用户表';