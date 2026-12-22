-- 周期性计划任务模板：按 天/周/月 规则由每日定时任务自动生成任务实例
CREATE TABLE IF NOT EXISTS public.plan_task_templates (
    id bigint NOT NULL,
    title character varying(128) NOT NULL,
    category character varying(16) NOT NULL DEFAULT 'operation',
    description character varying(512),
    operation_process text,
    freq character varying(16) NOT NULL DEFAULT 'day',
    interval_val integer NOT NULL DEFAULT 1,
    weekdays text NOT NULL DEFAULT '[]',
    month_days text NOT NULL DEFAULT '[]',
    task_time character varying(8) DEFAULT '09:00',
    owner_mode character varying(16) NOT NULL DEFAULT 'onduty',
    owner_ids text NOT NULL DEFAULT '[]',
    start_date character varying(10),
    end_date character varying(10),
    items text NOT NULL DEFAULT '[]',
    project_id bigint,
    env_code character varying(32),
    active boolean DEFAULT true,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    created_by bigint,
    updated_by bigint,
    version bigint,
    deleted_at timestamp with time zone
);


ALTER TABLE public.plan_task_templates OWNER TO CURRENT_USER;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_sequences WHERE schemaname = 'public' AND sequencename = 'plan_task_templates_id_seq') THEN
    CREATE SEQUENCE public.plan_task_templates_id_seq
      AS bigint
      START WITH 1
      INCREMENT BY 1
      NO MINVALUE
      NO MAXVALUE
      CACHE 1;
  END IF;
END $$;

ALTER SEQUENCE public.plan_task_templates_id_seq OWNER TO CURRENT_USER;

ALTER SEQUENCE public.plan_task_templates_id_seq OWNED BY public.plan_task_templates.id;

ALTER TABLE public.plan_task_templates ALTER COLUMN id SET DEFAULT nextval('public.plan_task_templates_id_seq'::regclass);

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'plan_task_templates_pkey' AND conrelid = 'public.plan_task_templates'::regclass) THEN
    ALTER TABLE public.plan_task_templates ADD CONSTRAINT plan_task_templates_pkey PRIMARY KEY (id);
  END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_plan_task_templates_project_id ON public.plan_task_templates USING btree (project_id);
CREATE INDEX IF NOT EXISTS idx_plan_task_templates_deleted_at ON public.plan_task_templates USING btree (deleted_at);

INSERT INTO schema_migrations (version, name, applied_at) VALUES (1004003, 'V1004003__plan_task_templates.sql', NOW()) ON CONFLICT DO NOTHING;
