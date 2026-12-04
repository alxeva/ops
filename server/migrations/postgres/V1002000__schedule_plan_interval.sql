-- V1002000（应用 1.2.0）：排班计划支持「每 x 天 / 每 x 周」重复间隔，
-- 以生效开始日期为锚点：daily=每 repeat_interval 天，weekly=每 repeat_interval 周。
ALTER TABLE public.schedule_plans ADD COLUMN IF NOT EXISTS repeat_interval integer NOT NULL DEFAULT 1;

INSERT INTO schema_migrations (version, name, applied_at) VALUES (1002000, 'V1002000__schedule_plan_interval.sql', NOW()) ON CONFLICT DO NOTHING;
