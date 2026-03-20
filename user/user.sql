CREATE TABLE user_test
(
    id        BIGINT AUTO_INCREMENT,
    name      VARCHAR(255) NULL COMMENT 'the usename',
    password  VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'the user password',
    phone     VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'the mobile phone number',
    gender    CHAR(10)     NOT NULL DEFAULT 'male' COMMENT 'gender,male|female|unknown',
    nikename  VARCHAR(255) NULL DEFAULT '',
    type      TINYINT(1) NULL DEFAULT 0 COMMENT 'the user type, 0: normal, 1:vip, for test golang keyword',
    create_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    update_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE phone_index (phone),
    UNIQUE name_index (name),
    PRIMARY KEY (id)
) ENGINE = InnoDB COLLATE utf8mb4_general_ci COMMENT '测试表';