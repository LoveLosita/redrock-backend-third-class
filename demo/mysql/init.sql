-- ============================================================
-- MySQL 初始化脚本
-- ============================================================
-- 本文件会在 MySQL 容器首次启动时自动执行。
-- 原理：Docker 的 MySQL 官方镜像会在首次启动时自动执行
--       /docker-entrypoint-initdb.d/ 目录下的 .sql / .sh 文件。
--       在 docker-compose.yml 中，本文件被挂载到该目录。
--
-- 执行时机：仅在 MySQL 数据目录为空时（即首次启动）执行。
--           如果数据卷中已有数据（如之前已启动过），则不会重复执行。
-- ============================================================

-- 切换到目标数据库。
-- 这个数据库由 docker-compose.yml 中的 MYSQL_DATABASE 环境变量自动创建。
USE observability_demo;

-- ============================================================
-- 创建 users 表
-- ============================================================
-- 这是本 Demo 的核心业务表，存储用户信息。
-- 如果表已存在则不会重复创建（IF NOT EXISTS）。
CREATE TABLE IF NOT EXISTS users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,              -- 主键，自增 ID
    name VARCHAR(64) NOT NULL,                         -- 用户名，不允许为空
    email VARCHAR(128) NOT NULL UNIQUE,                -- 邮箱，不允许为空且唯一（用于业务校验）
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,          -- 创建时间，自动填充当前时间
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP  -- 更新时间，自动更新为当前时间
);

-- ============================================================
-- 插入示例数据
-- ============================================================
-- 插入一条初始用户记录，方便课堂上演示查询功能。
-- ON DUPLICATE KEY UPDATE：如果 email 已存在（UNIQUE 约束冲突），则更新而不是报错。
-- 这样即使反复重启容器（init.sql 只执行一次，但以防万一），也不会因为数据重复而失败。
INSERT INTO users (name, email)
VALUES ('Demo User', 'demo@example.com')
ON DUPLICATE KEY UPDATE
    name = VALUES(name),
    email = VALUES(email);
