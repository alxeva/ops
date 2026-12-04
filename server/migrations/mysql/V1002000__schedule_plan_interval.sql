-- V1002000（应用 1.2.0）：排班计划支持「每 x 天 / 每 x 周」重复间隔，
-- 以生效开始日期为锚点：daily=每 repeat_interval 天，weekly=每 repeat_interval 周。
ALTER TABLE `schedule_plans` ADD COLUMN `repeat_interval` int NOT NULL DEFAULT 1 COMMENT '重复间隔：daily=每x天，weekly=每x周' AFTER `weekdays`;

INSERT IGNORE INTO `schema_migrations` (`version`, `name`, `applied_at`) VALUES (1002000, 'V1002000__schedule_plan_interval.sql', NOW());
