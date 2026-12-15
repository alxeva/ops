ALTER TABLE `tasks`
  ADD COLUMN `category` varchar(16) COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'inspection' AFTER `kind`,
  ADD COLUMN `operation_process` text COLLATE utf8mb4_general_ci AFTER `description`;

UPDATE `tasks` SET `operation_process` = '' WHERE `operation_process` IS NULL;

INSERT IGNORE INTO `schema_migrations` (`version`, `name`, `applied_at`) VALUES (1003000, 'V1003000__add_task_category_and_operation_process.sql', NOW());
