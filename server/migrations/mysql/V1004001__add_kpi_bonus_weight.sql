-- 版本 1.4.1：KPI 权重改为相对系数（合计可超 100），贡献加分增加独立权重系数列。
-- 历史版本号 1004000 已被已并入基线的 template_shift_owner_lists 脚本占用，使用 1004001 避免复用冲突。
SET @ddl := (
  SELECT IF(COUNT(*) = 0,
    'ALTER TABLE `kpi_weights` ADD COLUMN `bonus_weight` bigint NOT NULL DEFAULT 1 AFTER `attendance_rate`',
    'SELECT 1')
  FROM information_schema.columns
  WHERE table_schema = DATABASE() AND table_name = 'kpi_weights' AND column_name = 'bonus_weight'
);
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

UPDATE `kpi_weights` SET `bonus_weight` = 1 WHERE `bonus_weight` IS NULL;

INSERT IGNORE INTO `schema_migrations` (`version`, `name`, `applied_at`) VALUES (1004001, 'V1004001__add_kpi_bonus_weight.sql', NOW());
