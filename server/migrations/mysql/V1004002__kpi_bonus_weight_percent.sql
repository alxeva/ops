-- 版本 1.4.2：贡献加分权重从倍数（默认 1）改为百分比系数（默认 100 = 1.00 倍）。
-- 先按旧默认值判断是否需要换算，换算后再更新列默认值，脚本重复执行不会重复放大。
SET @old_scale := (
  SELECT IF(COLUMN_DEFAULT = '1', 1, 0)
  FROM information_schema.columns
  WHERE table_schema = DATABASE() AND table_name = 'kpi_weights' AND column_name = 'bonus_weight'
);
UPDATE `kpi_weights` SET `bonus_weight` = `bonus_weight` * 100 WHERE COALESCE(@old_scale, 0) = 1;

ALTER TABLE `kpi_weights` MODIFY COLUMN `bonus_weight` bigint NOT NULL DEFAULT 100;

INSERT IGNORE INTO `schema_migrations` (`version`, `name`, `applied_at`) VALUES (1004002, 'V1004002__kpi_bonus_weight_percent.sql', NOW());
