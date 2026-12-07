-- 璞安景旅行社数据库结构
CREATE DATABASE IF NOT EXISTS `puanjing_travel`
  DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE `puanjing_travel`;

SET NAMES utf8mb4;

CREATE TABLE IF NOT EXISTS `user` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `username`    VARCHAR(50)  NOT NULL,
  `password`    VARCHAR(100) NOT NULL COMMENT 'bcrypt 密文',
  `phone`       VARCHAR(20)  DEFAULT NULL,
  `nickname`    VARCHAR(50)  DEFAULT NULL,
  `role`        TINYINT      NOT NULL DEFAULT 0 COMMENT '0 用户 1 管理员',
  `status`      TINYINT      NOT NULL DEFAULT 1 COMMENT '1 正常 0 禁用',
  `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

CREATE TABLE IF NOT EXISTS `scenery` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name`        VARCHAR(100) NOT NULL,
  `location`    VARCHAR(100) DEFAULT NULL,
  `description` TEXT,
  `cover_url`   VARCHAR(255) DEFAULT NULL,
  `price`       DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '0 表示免费',
  `stock`       INT NOT NULL DEFAULT 0 COMMENT '门票库存',
  `status`      TINYINT NOT NULL DEFAULT 1 COMMENT '1 上架 0 下架',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='景点表';

CREATE TABLE IF NOT EXISTS `news` (
  `id`           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `title`        VARCHAR(100) NOT NULL,
  `summary`      VARCHAR(255) DEFAULT NULL,
  `content`      TEXT,
  `cover_url`    VARCHAR(255) DEFAULT NULL,
  `publish_time` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `status`       TINYINT NOT NULL DEFAULT 1 COMMENT '1 发布 0 草稿/下架',
  `create_time`  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time`  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_publish_time` (`publish_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='资讯表';

CREATE TABLE IF NOT EXISTS `flight` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `route`       VARCHAR(100) NOT NULL COMMENT '航线',
  `flight_no`   VARCHAR(20)  NOT NULL COMMENT '航班号',
  `airline`     VARCHAR(50)  DEFAULT NULL,
  `depart_time` DATETIME DEFAULT NULL,
  `arrive_time` DATETIME DEFAULT NULL,
  `price`       DECIMAL(10,2) NOT NULL DEFAULT 0.00,
  `tax`         DECIMAL(10,2) NOT NULL DEFAULT 0.00,
  `stock`       INT NOT NULL DEFAULT 0 COMMENT '余票',
  `status`      TINYINT NOT NULL DEFAULT 1 COMMENT '1 在售 0 停售',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_route` (`route`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='机票表';

CREATE TABLE IF NOT EXISTS `orders` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `order_no`      VARCHAR(32) NOT NULL,
  `user_id`       BIGINT UNSIGNED NOT NULL,
  `order_type`    TINYINT NOT NULL DEFAULT 1 COMMENT '1 机票 2 门票',
  `item_id`       BIGINT UNSIGNED DEFAULT NULL,
  `item_name`     VARCHAR(100) NOT NULL,
  `traveler_name` VARCHAR(50) NOT NULL,
  `id_card`       VARCHAR(18) DEFAULT NULL,
  `phone`         VARCHAR(20) NOT NULL,
  `travel_date`   DATE DEFAULT NULL,
  `amount`        DECIMAL(10,2) NOT NULL DEFAULT 0.00,
  `status`        TINYINT NOT NULL DEFAULT 1 COMMENT '1 已预订 2 已支付 3 已取消 4 已完成',
  `remark`        VARCHAR(255) DEFAULT NULL,
  `create_time`   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time`   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_order_no` (`order_no`),
  KEY `idx_user_time` (`user_id`, `create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='订单表';

CREATE TABLE IF NOT EXISTS `feedback` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id`     BIGINT UNSIGNED DEFAULT NULL,
  `nickname`    VARCHAR(50) NOT NULL,
  `content`     TEXT NOT NULL,
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_create_time` (`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='留言表';