-- 周期性计划任务模板：按 天/周/月 规则由每日定时任务自动生成任务实例
CREATE TABLE IF NOT EXISTS `plan_task_templates` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `title` varchar(128) COLLATE utf8mb4_general_ci NOT NULL,
  `category` varchar(16) COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'operation',
  `description` varchar(512) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `operation_process` text COLLATE utf8mb4_general_ci,
  `freq` varchar(16) COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'day',
  `interval_val` int NOT NULL DEFAULT '1',
  `weekdays` json NOT NULL,
  `month_days` json NOT NULL,
  `task_time` varchar(8) COLLATE utf8mb4_general_ci DEFAULT '09:00',
  `owner_mode` varchar(16) COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'onduty',
  `owner_ids` json NOT NULL,
  `start_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `end_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `items` json NOT NULL,
  `project_id` bigint unsigned DEFAULT NULL,
  `env_code` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `active` tinyint(1) DEFAULT '1',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `created_by` bigint unsigned DEFAULT NULL,
  `updated_by` bigint unsigned DEFAULT NULL,
  `version` bigint DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_plan_task_templates_project_id` (`project_id`),
  KEY `idx_plan_task_templates_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

INSERT IGNORE INTO `schema_migrations` (`version`, `name`, `applied_at`) VALUES (1004003, 'V1004003__plan_task_templates.sql', NOW());
