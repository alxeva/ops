-- 修复版本 1.3.1：使用新的迁移版本号，避免复用历史 V1003000 的执行记录。
ALTER TABLE public.tasks ADD COLUMN IF NOT EXISTS category character varying(16) NOT NULL DEFAULT 'inspection';
ALTER TABLE public.tasks ADD COLUMN IF NOT EXISTS operation_process text;

UPDATE public.tasks SET operation_process = '' WHERE operation_process IS NULL;

INSERT INTO schema_migrations (version, name, applied_at) VALUES (1003001, 'V1003001__add_task_category_and_operation_process.sql', NOW()) ON CONFLICT DO NOTHING;
