-- V1001000（应用 1.1.0）：知识正文列扩容为 MEDIUMTEXT（64KB → 16MB），
-- 支持 markdown 中内嵌 base64 图片的大文档；Postgres 的 text 无长度限制，无需处理
ALTER TABLE `knowledge_articles` MODIFY COLUMN `content` mediumtext COLLATE utf8mb4_general_ci;
ALTER TABLE `knowledge_drafts` MODIFY COLUMN `content` mediumtext COLLATE utf8mb4_general_ci;
ALTER TABLE `knowledge_versions` MODIFY COLUMN `content` mediumtext COLLATE utf8mb4_general_ci;

INSERT IGNORE INTO `schema_migrations` (`version`, `name`, `applied_at`) VALUES (1001000, 'V1001000__knowledge_content_mediumtext.sql', NOW());
