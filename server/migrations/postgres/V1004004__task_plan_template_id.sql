-- 任务关联周期计划模板与关单人：用于详情页展示执行历史与启停操作
ALTER TABLE public.tasks ADD COLUMN IF NOT EXISTS plan_template_id bigint;

CREATE INDEX IF NOT EXISTS idx_tasks_plan_template_id ON public.tasks USING btree (plan_template_id);

ALTER TABLE public.tasks ADD COLUMN IF NOT EXISTS completed_by bigint;

ALTER TABLE public.plan_task_templates ADD COLUMN IF NOT EXISTS skip_weekend boolean NOT NULL DEFAULT false;
ALTER TABLE public.plan_task_templates ADD COLUMN IF NOT EXISTS skip_holiday boolean NOT NULL DEFAULT false;

INSERT INTO schema_migrations (version, name, applied_at) VALUES (1004004, 'V1004004__task_plan_template_id.sql', NOW()) ON CONFLICT DO NOTHING;
