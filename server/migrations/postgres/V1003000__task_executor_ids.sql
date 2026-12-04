-- 任务执行对象（共担）：executor_ids 存 JSON 数组文本，主责任人仍是 assignee_id
ALTER TABLE tasks ADD COLUMN executor_ids text NOT NULL DEFAULT '[]';
UPDATE tasks SET executor_ids = jsonb_build_array(assignee_id)::text WHERE executor_ids = '[]';

INSERT INTO schema_migrations (version, name, applied_at) VALUES (1003000, 'V1003000__task_executor_ids.sql', NOW()) ON CONFLICT (version) DO NOTHING;
