-- 任务关联周期计划模板与关单人：用于详情页展示执行历史与启停操作
-- 逐项判断列/索引是否存在，兼容已执行过该结构变更的数据库。
SET @ddl := (
  SELECT IF(COUNT(*) = 0,
    'ALTER TABLE `tasks` ADD COLUMN `plan_template_id` bigint unsigned DEFAULT NULL AFTER `template_id`',
    'SELECT 1')
  FROM information_schema.columns
  WHERE table_schema = DATABASE() AND table_name = 'tasks' AND column_name = 'plan_template_id'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl := (
  SELECT IF(COUNT(*) = 0,
    'CREATE INDEX `idx_tasks_plan_template_id` ON `tasks` (`plan_template_id`)',
    'SELECT 1')
  FROM information_schema.statistics
  WHERE table_schema = DATABASE() AND table_name = 'tasks' AND index_name = 'idx_tasks_plan_template_id'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl := (
  SELECT IF(COUNT(*) = 0,
    'ALTER TABLE `tasks` ADD COLUMN `completed_by` bigint unsigned DEFAULT NULL AFTER `completed_at`',
    'SELECT 1')
  FROM information_schema.columns
  WHERE table_schema = DATABASE() AND table_name = 'tasks' AND column_name = 'completed_by'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl := (
  SELECT IF(COUNT(*) = 0,
    'ALTER TABLE `plan_task_templates` ADD COLUMN `skip_weekend` tinyint(1) NOT NULL DEFAULT ''0'', ADD COLUMN `skip_holiday` tinyint(1) NOT NULL DEFAULT ''0''',
    'SELECT 1')
  FROM information_schema.columns
  WHERE table_schema = DATABASE() AND table_name = 'plan_task_templates' AND column_name = 'skip_weekend'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

INSERT IGNORE INTO `schema_migrations` (`version`, `name`, `applied_at`) VALUES (1004004, 'V1004004__task_plan_template_id.sql', NOW());
