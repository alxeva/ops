SET @ddl := (
  SELECT IF(COUNT(*) = 0,
    'ALTER TABLE `tasks` ADD COLUMN `execution_result` text COLLATE utf8mb4_general_ci AFTER `operation_process`',
    'SELECT 1')
  FROM information_schema.columns
  WHERE table_schema = DATABASE() AND table_name = 'tasks' AND column_name = 'execution_result'
);
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 兼容旧版操作类任务：把已填写的逐项结果按原顺序合并为任务级结果。
SET SESSION group_concat_max_len = 1000000;
UPDATE `tasks` t
JOIN (
  SELECT task_id, GROUP_CONCAT(result ORDER BY sort_no SEPARATOR '\n') AS merged_result
  FROM `task_items`
  WHERE COALESCE(result, '') <> ''
  GROUP BY task_id
) i ON i.task_id = t.id
SET t.execution_result = i.merged_result
WHERE t.category = 'operation' AND COALESCE(t.execution_result, '') = '';

UPDATE `tasks` SET `execution_result` = '' WHERE `execution_result` IS NULL;

INSERT IGNORE INTO `schema_migrations` (`version`, `name`, `applied_at`) VALUES (1003002, 'V1003002__operation_task_result.sql', NOW());
