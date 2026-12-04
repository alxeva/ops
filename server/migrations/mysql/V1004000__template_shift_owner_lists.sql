-- 巡检模板支持多班次与多责任人：shift_ids / owner_ids JSON 数组；空数组 = 全部班次 / 当班人共担
ALTER TABLE `inspection_templates` ADD COLUMN `shift_ids` json NULL AFTER `shift_id`;
UPDATE `inspection_templates` SET `shift_ids` = CASE WHEN `shift_id` IS NULL THEN JSON_ARRAY() ELSE JSON_ARRAY(`shift_id`) END WHERE `shift_ids` IS NULL;
ALTER TABLE `inspection_templates` MODIFY COLUMN `shift_ids` json NOT NULL;

ALTER TABLE `inspection_templates` ADD COLUMN `owner_ids` json NULL AFTER `owner_id`;
UPDATE `inspection_templates` SET `owner_ids` = CASE WHEN `owner_id` IS NULL THEN JSON_ARRAY() ELSE JSON_ARRAY(`owner_id`) END WHERE `owner_ids` IS NULL;
ALTER TABLE `inspection_templates` MODIFY COLUMN `owner_ids` json NOT NULL;

ALTER TABLE `inspection_templates` DROP COLUMN `shift_id`;
ALTER TABLE `inspection_templates` DROP COLUMN `owner_id`;

INSERT IGNORE INTO `schema_migrations` (`version`, `name`, `applied_at`) VALUES (1004000, 'V1004000__template_shift_owner_lists.sql', NOW());
