ALTER TABLE public.tasks
  ADD COLUMN category character varying(16) NOT NULL DEFAULT 'inspection',
  ADD COLUMN operation_process text;

UPDATE public.tasks SET operation_process = '' WHERE operation_process IS NULL;

INSERT INTO schema_migrations (version, name, applied_at) VALUES (1003000, 'V1003000__add_task_category_and_operation_process.sql', NOW()) ON CONFLICT DO NOTHING;
