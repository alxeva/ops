-- 版本 1.4.2：贡献加分权重从倍数（默认 1）改为百分比系数（默认 100 = 1.00 倍）。
-- 先按旧默认值判断是否需要换算，换算后再更新列默认值，脚本重复执行不会重复放大。
DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = 'public' AND table_name = 'kpi_weights'
      AND column_name = 'bonus_weight' AND column_default = '1'
  ) THEN
    UPDATE public.kpi_weights SET bonus_weight = bonus_weight * 100;
  END IF;
END $$;

ALTER TABLE public.kpi_weights ALTER COLUMN bonus_weight SET DEFAULT 100;

INSERT INTO schema_migrations (version, name, applied_at) VALUES (1004002, 'V1004002__kpi_bonus_weight_percent.sql', NOW()) ON CONFLICT DO NOTHING;
