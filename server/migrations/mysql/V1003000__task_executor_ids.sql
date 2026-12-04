-- 任务执行对象（共担）：executor_ids 存 JSON 数组，主责任人仍是 assignee_id
ALTER TABLE `tasks` ADD COLUMN `executor_ids` json NULL AFTER `origin_assignee_id`;
UPDATE `tasks` SET `executor_ids` = JSON_ARRAY(`assignee_id`) WHERE `executor_ids` IS NULL OR JSON_LENGTH(`executor_ids`) = 0;
ALTER TABLE `tasks` MODIFY COLUMN `executor_ids` json NOT NULL;

INSERT IGNORE INTO `schema_migrations` (`version`, `name`, `applied_at`) VALUES (1003000, 'V1003000__task_executor_ids.sql', NOW());
