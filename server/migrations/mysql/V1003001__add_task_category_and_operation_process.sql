-- 修复版本 1.3.1：使用新的迁移版本号，避免复用历史 V1003000 的执行记录。
-- 逐项判断列是否存在，兼容曾手动执行过该结构变更的数据库。
SET @ddl := (
  SELECT IF(COUNT(*) = 0,
    'ALTER TABLE `tasks` ADD COLUMN `category` varchar(16) COLLATE utf8mb4_general_ci NOT NULL DEFAULT ''inspection'' AFTER `kind`',
    'SELECT 1')
  FROM information_schema.columns
  WHERE table_schema = DATABASE() AND table_name = 'tasks' AND column_name = 'category'
);
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @ddl := (
  SELECT IF(COUNT(*) = 0,
    'ALTER TABLE `tasks` ADD COLUMN `operation_process` text COLLATE utf8mb4_general_ci AFTER `description`',
    'SELECT 1')
  FROM information_schema.columns
  WHERE table_schema = DATABASE() AND table_name = 'tasks' AND column_name = 'operation_process'
);
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

UPDATE `tasks` SET `operation_process` = '' WHERE `operation_process` IS NULL;

INSERT IGNORE INTO `schema_migrations` (`version`, `name`, `applied_at`) VALUES (1003001, 'V1003001__add_task_category_and_operation_process.sql', NOW());
