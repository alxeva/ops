-- 巡检模板支持多班次与多责任人：shift_ids / owner_ids JSON 数组文本；空数组 = 全部班次 / 当班人共担
ALTER TABLE inspection_templates ADD COLUMN shift_ids text NOT NULL DEFAULT '[]';
UPDATE inspection_templates SET shift_ids = jsonb_build_array(shift_id)::text WHERE shift_id IS NOT NULL;
ALTER TABLE inspection_templates ADD COLUMN owner_ids text NOT NULL DEFAULT '[]';
UPDATE inspection_templates SET owner_ids = jsonb_build_array(owner_id)::text WHERE owner_id IS NOT NULL;

ALTER TABLE inspection_templates DROP COLUMN shift_id;
ALTER TABLE inspection_templates DROP COLUMN owner_id;

INSERT INTO schema_migrations (version, name, applied_at) VALUES (1004000, 'V1004000__template_shift_owner_lists.sql', NOW()) ON CONFLICT (version) DO NOTHING;
