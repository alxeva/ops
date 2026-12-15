ALTER TABLE public.tasks ADD COLUMN IF NOT EXISTS execution_result text;

-- 兼容旧版操作类任务：把已填写的逐项结果按原顺序合并为任务级结果。
UPDATE public.tasks t
SET execution_result = COALESCE((
  SELECT string_agg(i.result, E'\n' ORDER BY i.sort_no)
  FROM task_items i
  WHERE i.task_id = t.id AND COALESCE(i.result, '') <> ''
), '')
WHERE t.category = 'operation' AND COALESCE(t.execution_result, '') = '';

UPDATE public.tasks SET execution_result = '' WHERE execution_result IS NULL;

INSERT INTO schema_migrations (version, name, applied_at) VALUES (1003002, 'V1003002__operation_task_result.sql', NOW()) ON CONFLICT DO NOTHING;
