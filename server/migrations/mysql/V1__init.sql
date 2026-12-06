SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

DROP TABLE IF EXISTS `audit_log`;
DROP TABLE IF EXISTS `dict_items`;
DROP TABLE IF EXISTS `duty_adjustments`;
DROP TABLE IF EXISTS `handover_items`;
DROP TABLE IF EXISTS `handovers`;
DROP TABLE IF EXISTS `holidays`;
DROP TABLE IF EXISTS `improvement_logs`;
DROP TABLE IF EXISTS `improvements`;
DROP TABLE IF EXISTS `incident_timelines`;
DROP TABLE IF EXISTS `incidents`;
DROP TABLE IF EXISTS `inspection_templates`;
DROP TABLE IF EXISTS `job_lock`;
DROP TABLE IF EXISTS `job_run_attempts`;
DROP TABLE IF EXISTS `job_runs`;
DROP TABLE IF EXISTS `knowledge_articles`;
DROP TABLE IF EXISTS `knowledge_drafts`;
DROP TABLE IF EXISTS `knowledge_versions`;
DROP TABLE IF EXISTS `kp_iperiod_stats`;
DROP TABLE IF EXISTS `kpi_weights`;
DROP TABLE IF EXISTS `leave_backups`;
DROP TABLE IF EXISTS `leave_requests`;
DROP TABLE IF EXISTS `projects`;
DROP TABLE IF EXISTS `report_daily_stats`;
DROP TABLE IF EXISTS `schedule_entries`;
DROP TABLE IF EXISTS `schedule_histories`;
DROP TABLE IF EXISTS `schedule_plans`;
DROP TABLE IF EXISTS `seq_counters`;
DROP TABLE IF EXISTS `shifts`;
DROP TABLE IF EXISTS `sla_policies`;
DROP TABLE IF EXISTS `stat_dirty_ranges`;
DROP TABLE IF EXISTS `sys_user`;
DROP TABLE IF EXISTS `task_handovers`;
DROP TABLE IF EXISTS `task_items`;
DROP TABLE IF EXISTS `tasks`;
DROP TABLE IF EXISTS `teams`;
DROP TABLE IF EXISTS `template_items`;
DROP TABLE IF EXISTS `user_preferences`;
DROP TABLE IF EXISTS `webhook_logs`;
DROP TABLE IF EXISTS `webhook_tokens`;
DROP TABLE IF EXISTS `duty_checkins`;


CREATE TABLE `audit_log` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `trace_id` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `operator_id` bigint unsigned DEFAULT NULL,
  `operator_name` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `action` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `object_type` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `object_id` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `detail` text COLLATE utf8mb4_general_ci,
  `ip` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `user_agent` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_audit_log_trace_id` (`trace_id`),
  KEY `idx_audit_log_operator_id` (`operator_id`),
  KEY `idx_audit_log_action` (`action`),
  KEY `idx_audit_log_object_type` (`object_type`),
  KEY `idx_audit_log_created_at` (`created_at`),
  KEY `idx_audit_log_object_created` (`object_type`,`created_at`),
  KEY `idx_audit_log_action_created` (`action`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `dict_items` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `dict_type` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `code` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `name` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `remark` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `extra` text COLLATE utf8mb4_general_ci,
  `sort_no` bigint DEFAULT NULL,
  `enabled` tinyint(1) DEFAULT '1',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_dict_item` (`dict_type`,`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `duty_adjustments` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `adjust_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `action` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `shift_id` bigint unsigned DEFAULT NULL,
  `plan_id` bigint unsigned DEFAULT NULL,
  `from_user_id` bigint unsigned DEFAULT NULL,
  `to_user_id` bigint unsigned DEFAULT NULL,
  `reason` varchar(500) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `before_snapshot` text COLLATE utf8mb4_general_ci,
  `after_snapshot` text COLLATE utf8mb4_general_ci,
  `operator_id` bigint unsigned DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_duty_adjustments_adjust_date` (`adjust_date`),
  KEY `idx_duty_adjustments_operator_id` (`operator_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `handover_items` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `handover_id` bigint unsigned DEFAULT NULL,
  `object_type` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `object_id` bigint unsigned DEFAULT NULL,
  `from_user_id` bigint unsigned DEFAULT NULL,
  `to_user_id` bigint unsigned DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `handovers` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `handover_no` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `from_user_id` bigint unsigned DEFAULT NULL,
  `to_user_id` bigint unsigned DEFAULT NULL,
  `handover_type` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `effective_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `scopes` text COLLATE utf8mb4_general_ci,
  `stat_json` text COLLATE utf8mb4_general_ci,
  `description` varchar(1000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `disabled_from` tinyint(1) DEFAULT NULL,
  `operated_by` bigint unsigned DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_handover_no` (`handover_no`),
  KEY `idx_handovers_from_user_id` (`from_user_id`),
  KEY `idx_handovers_to_user_id` (`to_user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `holidays` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `start_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `end_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `created_by` bigint unsigned DEFAULT NULL,
  `updated_by` bigint unsigned DEFAULT NULL,
  `version` bigint DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_holidays_start_date` (`start_date`),
  KEY `idx_holidays_end_date` (`end_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `improvement_logs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `improvement_id` bigint unsigned DEFAULT NULL,
  `log_type` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `content` varchar(2000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `from_status` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `to_status` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `actor_id` bigint unsigned DEFAULT NULL,
  `actor_name` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_improvement_logs_improvement_id` (`improvement_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `improvements` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `improvement_no` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `title` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `description` varchar(2000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `root_cause` varchar(2000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `measure` varchar(2000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `project_id` bigint unsigned DEFAULT NULL,
  `priority` varchar(8) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `due_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `status` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `submitted_by` bigint unsigned DEFAULT NULL,
  `submitted_at` datetime(3) DEFAULT NULL,
  `owner_id` bigint unsigned DEFAULT NULL,
  `reviewed_by` bigint unsigned DEFAULT NULL,
  `reviewed_at` datetime(3) DEFAULT NULL,
  `review_note` varchar(1000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `verify_conclusion` varchar(2000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `verified_at` datetime(3) DEFAULT NULL,
  `finished_at` datetime(3) DEFAULT NULL,
  `closed_at` datetime(3) DEFAULT NULL,
  `source_incident_id` bigint unsigned DEFAULT NULL,
  `source_task_id` bigint unsigned DEFAULT NULL,
  `source_item_id` bigint unsigned DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `version` bigint DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_improvement_no` (`improvement_no`),
  KEY `idx_improvements_owner_id` (`owner_id`),
  KEY `idx_improvements_source_incident_id` (`source_incident_id`),
  KEY `idx_improvements_submitted_at` (`submitted_at`),
  KEY `idx_improvements_project_submitted` (`project_id`,`submitted_at`),
  KEY `idx_improvements_submitter_submitted` (`submitted_by`,`submitted_at`),
  KEY `idx_improvements_status_deleted` (`status`,`deleted_at`),
  KEY `idx_improvements_source_task_id` (`source_task_id`),
  KEY `idx_improvements_status_id` (`status`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `incident_timelines` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `incident_id` bigint unsigned DEFAULT NULL,
  `event_type` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `content` varchar(2000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `from_status` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `to_status` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `actor_id` bigint unsigned DEFAULT NULL,
  `actor_name` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `from_name` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `to_name` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `reason` varchar(500) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_incident_timelines_incident_id` (`incident_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `incidents` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `incident_no` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `title` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `level` varchar(8) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `category` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `scope` varchar(500) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `tags` text COLLATE utf8mb4_general_ci,
  `description` varchar(2000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `project_id` bigint unsigned DEFAULT NULL,
  `env_code` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `status` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `reporter_id` bigint unsigned NOT NULL DEFAULT '0',
  `owner_id` bigint unsigned NOT NULL DEFAULT '0',
  `owner_ids` json NOT NULL,
  `owner_manual` tinyint(1) NOT NULL DEFAULT '0',
  `source` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `source_task_id` bigint unsigned DEFAULT NULL,
  `source_item_id` bigint unsigned DEFAULT NULL,
  `resolution_reason` varchar(2000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `resolution_actions` varchar(2000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `resolution_root_cause` varchar(2000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `attribution` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `closed_at` datetime(3) DEFAULT NULL,
  `first_response_at` datetime(3) DEFAULT NULL,
  `response_minutes` bigint DEFAULT NULL,
  `close_minutes` bigint DEFAULT NULL,
  `sla_response_minutes` bigint DEFAULT NULL,
  `response_ok` tinyint(1) DEFAULT NULL,
  `reopen_count` bigint NOT NULL DEFAULT '0',
  `dedupe_key` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `alert_name` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `alert_instance` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `alert_severity` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `alert_starts_at` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `created_by` bigint unsigned NOT NULL DEFAULT '0',
  `updated_by` bigint unsigned NOT NULL DEFAULT '0',
  `version` bigint NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_incident_no` (`incident_no`),
  UNIQUE KEY `uk_incident_dedupe` (`dedupe_key`),
  KEY `idx_incidents_project_created` (`project_id`,`created_at`),
  KEY `idx_incidents_owner_created` (`owner_id`,`created_at`),
  KEY `idx_incidents_created_attribution` (`created_at`,`attribution`),
  KEY `idx_incidents_status_created` (`status`,`created_at`),
  KEY `idx_incidents_project_status_created` (`project_id`,`status`,`created_at`),
  KEY `idx_incidents_category_created` (`category`,`created_at`),
  KEY `idx_incidents_reporter_id` (`reporter_id`),
  KEY `idx_incidents_status_id` (`status`,`id`),
  KEY `idx_incidents_owner_ids_mv` ((cast(json_extract(`owner_ids`,_utf8mb4'$') as char(32) array)))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `inspection_templates` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(128) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `freq` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `shift_ids` json NOT NULL,
  `owner_ids` json NOT NULL,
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
  KEY `idx_inspection_templates_project_id` (`project_id`),
  KEY `idx_inspection_templates_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `job_lock` (
  `lock_name` varchar(64) COLLATE utf8mb4_general_ci NOT NULL,
  `owner` varchar(96) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `expires_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`lock_name`),
  KEY `idx_job_lock_expires_at` (`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `job_run_attempts` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `run_id` bigint unsigned DEFAULT NULL,
  `job_type` varchar(32) COLLATE utf8mb4_general_ci NOT NULL,
  `biz_date` varchar(10) COLLATE utf8mb4_general_ci NOT NULL,
  `attempt` bigint NOT NULL,
  `status` varchar(16) COLLATE utf8mb4_general_ci NOT NULL,
  `affected_rows` bigint NOT NULL DEFAULT '0',
  `started_at` datetime(3) DEFAULT NULL,
  `finished_at` datetime(3) DEFAULT NULL,
  `error_msg` varchar(1000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `error_stack` varchar(8000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_job_attempt` (`job_type`,`biz_date`,`attempt`),
  KEY `idx_job_attempt_run` (`run_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `job_runs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `job_type` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `biz_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `status` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `attempt` bigint DEFAULT NULL,
  `affected_rows` bigint DEFAULT NULL,
  `started_at` datetime(3) DEFAULT NULL,
  `finished_at` datetime(3) DEFAULT NULL,
  `error_msg` varchar(1000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `error_stack` varchar(8000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `trace_id` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_job_run_type_date` (`job_type`,`biz_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `knowledge_articles` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `article_type` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `title` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `content` mediumtext COLLATE utf8mb4_general_ci,
  `tags` text COLLATE utf8mb4_general_ci,
  `project_id` bigint unsigned DEFAULT NULL,
  `category` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `template_item_id` bigint unsigned DEFAULT NULL,
  `status` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `author_id` bigint unsigned DEFAULT NULL,
  `published_at` datetime(3) DEFAULT NULL,
  `current_version` bigint DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `version` bigint DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_knowledge_articles_article_type` (`article_type`),
  KEY `idx_knowledge_articles_project_id` (`project_id`),
  KEY `idx_knowledge_articles_category` (`category`),
  KEY `idx_knowledge_articles_template_item_id` (`template_item_id`),
  KEY `idx_knowledge_articles_status` (`status`),
  KEY `idx_knowledge_articles_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `knowledge_drafts` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `article_id` bigint unsigned DEFAULT NULL,
  `author_id` bigint unsigned DEFAULT NULL,
  `title` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `article_type` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `tags` text COLLATE utf8mb4_general_ci,
  `content` mediumtext COLLATE utf8mb4_general_ci,
  `category` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `template_item_id` bigint unsigned DEFAULT NULL,
  `version` bigint DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_knowledge_draft` (`article_id`,`author_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `knowledge_versions` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `article_id` bigint unsigned DEFAULT NULL,
  `version_no` bigint DEFAULT NULL,
  `title` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `article_type` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `tags` text COLLATE utf8mb4_general_ci,
  `content` mediumtext COLLATE utf8mb4_general_ci,
  `summary` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `actor_id` bigint unsigned DEFAULT NULL,
  `actor_name` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_knowledge_version` (`article_id`,`version_no`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `kp_iperiod_stats` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `period_type` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `period` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `project_id` bigint unsigned DEFAULT NULL,
  `user_id` bigint unsigned DEFAULT NULL,
  `raw_json` text COLLATE utf8mb4_general_ci,
  `score_json` text COLLATE utf8mb4_general_ci,
  `weight_json` text COLLATE utf8mb4_general_ci,
  `total_score` double DEFAULT NULL,
  `bonus` double DEFAULT NULL,
  `fingerprint` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `caliber_version` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `recalc_count` bigint DEFAULT NULL,
  `computed_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_kpi_period` (`period_type`,`period`,`project_id`,`user_id`),
  KEY `idx_kp_iperiod_stats_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `kpi_weights` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `task_rate` bigint DEFAULT NULL,
  `miss_rate` bigint DEFAULT NULL,
  `response_rate` bigint DEFAULT NULL,
  `improvement_rate` bigint DEFAULT NULL,
  `attendance_rate` bigint DEFAULT NULL,
  `updated_by` bigint unsigned DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `leave_backups` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `leave_id` bigint unsigned DEFAULT NULL,
  `leave_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `shift_id` bigint unsigned DEFAULT NULL,
  `backup_user_id` bigint unsigned DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_leave_backup` (`leave_id`,`leave_date`,`shift_id`),
  KEY `idx_leave_backups_leave_date` (`leave_date`),
  KEY `idx_leave_backups_backup_user_id` (`backup_user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `leave_requests` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned DEFAULT NULL,
  `start_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `end_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `shift_id` bigint unsigned DEFAULT NULL,
  `mode` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `start_time` varchar(8) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `end_time` varchar(8) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `reason` varchar(500) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `status` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `approver_id` bigint unsigned DEFAULT NULL,
  `decided_at` varchar(30) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `comment` varchar(500) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `revoked_at` varchar(30) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `version` bigint DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_leave_requests_user_id` (`user_id`),
  KEY `idx_leave_requests_start_date` (`start_date`),
  KEY `idx_leave_requests_end_date` (`end_date`),
  KEY `idx_leave_requests_status_range` (`status`,`start_date`,`end_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `projects` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `code` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `name` varchar(128) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `status` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `owner_id` bigint unsigned DEFAULT NULL,
  `start_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `end_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `description` varchar(1000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `created_by` bigint unsigned DEFAULT NULL,
  `updated_by` bigint unsigned DEFAULT NULL,
  `version` bigint DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `env_codes` text COLLATE utf8mb4_general_ci NOT NULL,
  `member_ids` text COLLATE utf8mb4_general_ci NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_project_code` (`code`),
  KEY `idx_projects_status` (`status`),
  KEY `idx_projects_owner_id` (`owner_id`),
  KEY `idx_projects_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `report_daily_stats` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `stat_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `dim_type` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `dim_id` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `metrics` text COLLATE utf8mb4_general_ci,
  `task_rate` double DEFAULT NULL,
  `duty_rate` double DEFAULT NULL,
  `resp_rate` double DEFAULT NULL,
  `imp_rate` double DEFAULT NULL,
  `inc_total` bigint DEFAULT NULL,
  `missed` bigint DEFAULT NULL,
  `on_duty` bigint DEFAULT NULL,
  `fingerprint` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `caliber_version` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `recalc_count` bigint DEFAULT NULL,
  `computed_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_report_daily` (`stat_date`,`dim_type`,`dim_id`),
  KEY `idx_report_daily_dim_date` (`dim_type`,`dim_id`,`stat_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `schedule_entries` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `entry_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `user_id` bigint unsigned DEFAULT NULL,
  `planned_user_id` bigint unsigned DEFAULT NULL,
  `shift_id` bigint unsigned DEFAULT NULL,
  `plan_id` bigint unsigned DEFAULT NULL,
  `source` varchar(16) COLLATE utf8mb4_general_ci DEFAULT 'plan',
  `status` varchar(16) COLLATE utf8mb4_general_ci DEFAULT 'normal',
  `leave_id` bigint unsigned DEFAULT NULL,
  `adjust_id` bigint unsigned DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_schedule_entry` (`entry_date`,`planned_user_id`,`shift_id`),
  KEY `idx_schedule_entries_status` (`status`),
  KEY `idx_schedule_entries_user_date` (`user_id`,`entry_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `schedule_histories` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `biz_type` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `action` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `biz_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `target_id` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `target_label` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `before_snapshot` text COLLATE utf8mb4_general_ci,
  `after_snapshot` text COLLATE utf8mb4_general_ci,
  `note` varchar(500) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `operator_id` bigint unsigned DEFAULT NULL,
  `operator_name` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_schedule_histories_biz_type` (`biz_type`),
  KEY `idx_schedule_histories_target_id` (`target_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `schedule_plans` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(128) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `user_ids` text COLLATE utf8mb4_general_ci NOT NULL,
  `shift_id` bigint unsigned DEFAULT NULL,
  `freq` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `weekdays` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `repeat_interval` int NOT NULL DEFAULT 1 COMMENT '重复间隔：daily=每x天，weekly=每x周',
  `start_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `end_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `skip_holiday` tinyint(1) DEFAULT NULL,
  `skip_weekend` tinyint(1) NOT NULL DEFAULT '0',
  `enabled` tinyint(1) DEFAULT '1',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `created_by` bigint unsigned DEFAULT NULL,
  `updated_by` bigint unsigned DEFAULT NULL,
  `version` bigint DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_schedule_plans_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `seq_counters` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `biz_type` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `period` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `current_no` bigint unsigned DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_seq` (`biz_type`,`period`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `shifts` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `start_time` varchar(8) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `end_time` varchar(8) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `color` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_shift_name` (`name`),
  KEY `idx_shifts_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `sla_policies` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `level` varchar(8) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `response_minutes` bigint DEFAULT NULL,
  `resolve_minutes` bigint DEFAULT NULL,
  `enabled` tinyint(1) DEFAULT '1',
  `updated_by` bigint unsigned DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_sla_level` (`level`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `stat_dirty_ranges` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `start_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `end_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `reason` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `source_type` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `source_id` bigint unsigned DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `processed_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_stat_dirty_ranges_start_date` (`start_date`),
  KEY `idx_stat_dirty_ranges_processed_at` (`processed_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `sys_user` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `emp_no` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `name` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `email` varchar(128) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `phone` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `role` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `team_id` bigint unsigned DEFAULT NULL,
  `password_hash` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `status` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `login_fail_cnt` bigint DEFAULT NULL,
  `locked_until` datetime(3) DEFAULT NULL,
  `last_login_at` datetime(3) DEFAULT NULL,
  `version` bigint DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_emp_no` (`emp_no`),
  UNIQUE KEY `uk_user_email` (`email`),
  KEY `idx_sys_user_team_id` (`team_id`),
  KEY `idx_sys_user_status` (`status`),
  KEY `idx_sys_user_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `task_handovers` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `task_id` bigint unsigned DEFAULT NULL,
  `from_user_id` bigint unsigned DEFAULT NULL,
  `to_user_id` bigint unsigned DEFAULT NULL,
  `reason` varchar(500) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `operated_by` bigint unsigned DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_task_handovers_task_id` (`task_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `task_items` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `task_id` bigint unsigned DEFAULT NULL,
  `source_item_id` bigint unsigned DEFAULT NULL,
  `sort_no` bigint DEFAULT NULL,
  `title` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `required` tinyint(1) DEFAULT '1',
  `done` tinyint(1) DEFAULT NULL,
  `abnormal` tinyint(1) DEFAULT NULL,
  `result` varchar(1000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `incident_id` bigint unsigned DEFAULT NULL,
  `done_at` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `version` bigint DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_task_item_sort` (`task_id`,`sort_no`),
  KEY `idx_task_items_task_id` (`task_id`),
  KEY `idx_task_items_incident_id` (`incident_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `tasks` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `task_no` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `kind` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `title` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `template_id` bigint unsigned DEFAULT NULL,
  `project_id` bigint unsigned DEFAULT NULL,
  `env_code` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `shift_id` bigint unsigned DEFAULT NULL,
  `task_date` varchar(10) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `task_time` varchar(8) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `assignee_id` bigint unsigned DEFAULT NULL,
  `origin_assignee_id` bigint unsigned DEFAULT NULL,
  `executor_ids` json NOT NULL,
  `status` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `description` varchar(1000) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `note` varchar(500) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `completed_at` datetime(3) DEFAULT NULL,
  `cancelled_at` datetime(3) DEFAULT NULL,
  `cancelled_by` bigint unsigned DEFAULT NULL,
  `cancel_reason` varchar(500) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `reassigned_from` bigint unsigned DEFAULT NULL,
  `item_total` bigint DEFAULT NULL,
  `item_done` bigint DEFAULT NULL,
  `required_total` bigint DEFAULT NULL,
  `required_done` bigint DEFAULT NULL,
  `abnormal_total` bigint DEFAULT NULL,
  `dedupe_key` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `created_by` bigint unsigned DEFAULT NULL,
  `updated_by` bigint unsigned DEFAULT NULL,
  `version` bigint DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_task_no` (`task_no`),
  UNIQUE KEY `uk_task_dedupe` (`dedupe_key`),
  KEY `idx_tasks_template_id` (`template_id`),
  KEY `idx_tasks_origin_assignee_date` (`origin_assignee_id`,`task_date`),
  KEY `idx_tasks_date_time` (`task_date`,`task_time`),
  KEY `idx_tasks_status_date_time` (`status`,`task_date`,`task_time`),
  KEY `idx_tasks_project_date_time` (`project_id`,`task_date`,`task_time`),
  KEY `idx_tasks_assignee_date_time` (`assignee_id`,`task_date`,`task_time`),
  KEY `idx_tasks_assignee_status` (`assignee_id`,`status`),
  KEY `idx_tasks_project_status` (`project_id`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `teams` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `description` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_team_name` (`name`),
  KEY `idx_teams_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `template_items` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `template_id` bigint unsigned DEFAULT NULL,
  `sort_no` bigint DEFAULT NULL,
  `title` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `required` tinyint(1) DEFAULT '1',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tpl_item_sort` (`template_id`,`sort_no`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `user_preferences` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned DEFAULT NULL,
  `page_key` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `value_json` text COLLATE utf8mb4_general_ci,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_pref` (`user_id`,`page_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `webhook_logs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `project_id` bigint unsigned DEFAULT NULL,
  `env_code` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `alert_name` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `instance` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `severity` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `starts_at` varchar(40) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `result` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `incident_id` bigint unsigned DEFAULT NULL,
  `payload` text COLLATE utf8mb4_general_ci,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_webhook_logs_result` (`result`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `webhook_tokens` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `project_id` bigint unsigned DEFAULT NULL,
  `env_code` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `token_prefix` varchar(16) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `token_tail` varchar(8) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `token_hash` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL,
  `enabled` tinyint(1) DEFAULT '1',
  `created_by` bigint unsigned DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `revoked_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_webhook_project_env` (`project_id`,`env_code`),
  KEY `idx_webhook_tokens_token_hash` (`token_hash`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `duty_checkins` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `checkin_date` varchar(10) COLLATE utf8mb4_general_ci NOT NULL,
  `user_id` bigint unsigned NOT NULL,
  `shift_id` bigint unsigned NOT NULL,
  `source` varchar(16) COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'auto',
  `checked_at` datetime(3) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_checkin` (`checkin_date`,`user_id`,`shift_id`),
  KEY `idx_checkin_user_date` (`user_id`,`checkin_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- ===== 基础数据（原程序启动 Seed 迁移至此） =====
-- 管理员初始账号 admin / admin123（bcrypt），首次登录后请立即修改
INSERT INTO `teams` (`id`, `name`, `description`, `created_at`, `updated_at`) VALUES
  (1, '平台组', '数据平台与中间件', '2026-01-01 00:00:00', '2026-01-01 00:00:00');

INSERT INTO `shifts` (`id`, `name`, `start_time`, `end_time`, `color`, `created_at`, `updated_at`) VALUES
  (1, '白班', '08:00', '16:00', '#2f6fed', '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  (2, '中班', '16:00', '00:00', '#e08a1e', '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  (3, '夜班', '00:00', '08:00', '#6b4fd8', '2026-01-01 00:00:00', '2026-01-01 00:00:00');

INSERT INTO `sys_user` (`id`, `emp_no`, `name`, `email`, `phone`, `role`, `team_id`, `password_hash`, `status`, `created_at`, `updated_at`, `login_fail_cnt`, `version`) VALUES
  (1, 'admin', '管理员', 'admin@ops.local', '00000000000', 'admin', 1, '$2a$10$ch1aa7Ht.NTXRB4RvPl0zO8uiVbzbEBVeGUnVRugtrcBVNA6TTGli', 'active', '2026-01-01 00:00:00', '2026-01-01 00:00:00', 0, 0);

INSERT INTO `dict_items` (`dict_type`, `code`, `name`, `extra`, `sort_no`, `enabled`, `created_at`, `updated_at`) VALUES
  ('incident_category', 'cache', '缓存', '', 1, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('incident_category', 'database', '数据库', '', 2, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('incident_category', 'network', '网络', '', 3, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('incident_category', 'host', '主机', '', 4, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('incident_category', 'idc', '机房', '', 5, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('incident_category', 'capacity', '容量', '', 6, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('incident_category', 'security', '安全', '', 7, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('incident_category', 'app', '应用', '', 8, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('incident_category', 'other', '其他', '', 9, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('attribution', 'ops_config', '运维配置问题', '{"ops_responsible":true}', 1, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('attribution', 'ops_change', '运维变更问题', '{"ops_responsible":true}', 2, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('attribution', 'ops_monitor', '监控告警缺失', '{"ops_responsible":true}', 3, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('attribution', 'dev_bug', '研发缺陷', '{"ops_responsible":false}', 4, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('attribution', 'vendor', '第三方厂商', '{"ops_responsible":false}', 5, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('attribution', 'force_majeure', '不可抗力', '{"ops_responsible":false}', 6, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('environment', 'prod', '生产', '', 1, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('environment', 'staging', '预发', '', 2, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('environment', 'test', '测试', '', 3, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('environment', 'dr', '灾备', '', 4, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('level', 'P1', 'P1 紧急', '', 1, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('level', 'P2', 'P2 严重', '', 2, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('level', 'P3', 'P3 一般', '', 3, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('level', 'P4', 'P4 轻微', '', 4, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00');

INSERT INTO `sla_policies` (`level`, `response_minutes`, `resolve_minutes`, `enabled`, `created_at`, `updated_at`) VALUES
  ('P1', 15, 120, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('P2', 30, 240, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('P3', 60, 480, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00'),
  ('P4', 120, 1440, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00');

INSERT INTO `kpi_weights` (`id`, `task_rate`, `miss_rate`, `response_rate`, `improvement_rate`, `attendance_rate`, `created_at`, `updated_at`) VALUES
  (1, 30, 20, 20, 15, 15, '2026-01-01 00:00:00', '2026-01-01 00:00:00');

-- 记录迁移版本（执行器检测到本行后不再重复写入）
INSERT IGNORE INTO `schema_migrations` (`version`, `name`, `applied_at`) VALUES (1, 'V1__init.sql', NOW());

SET FOREIGN_KEY_CHECKS = 1;

