-- OPS PostgreSQL 初始化脚本（由 V1-V8 与增量内容合并生成）
-- 全量建表脚本：新建库直接执行；重复执行前请先删除全部表（脚本自带 DROP）。
-- 表结构变更时新增迁移脚本并同步提升代码中的 SchemaVersion

DROP TABLE IF EXISTS public.audit_log CASCADE;
DROP TABLE IF EXISTS public.dict_items CASCADE;
DROP TABLE IF EXISTS public.duty_adjustments CASCADE;
DROP TABLE IF EXISTS public.handover_items CASCADE;
DROP TABLE IF EXISTS public.handovers CASCADE;
DROP TABLE IF EXISTS public.holidays CASCADE;
DROP TABLE IF EXISTS public.improvement_logs CASCADE;
DROP TABLE IF EXISTS public.improvements CASCADE;
DROP TABLE IF EXISTS public.incident_timelines CASCADE;
DROP TABLE IF EXISTS public.incidents CASCADE;
DROP TABLE IF EXISTS public.inspection_templates CASCADE;
DROP TABLE IF EXISTS public.job_lock CASCADE;
DROP TABLE IF EXISTS public.job_run_attempts CASCADE;
DROP TABLE IF EXISTS public.job_runs CASCADE;
DROP TABLE IF EXISTS public.knowledge_articles CASCADE;
DROP TABLE IF EXISTS public.knowledge_drafts CASCADE;
DROP TABLE IF EXISTS public.knowledge_versions CASCADE;
DROP TABLE IF EXISTS public.kp_iperiod_stats CASCADE;
DROP TABLE IF EXISTS public.kpi_weights CASCADE;
DROP TABLE IF EXISTS public.leave_backups CASCADE;
DROP TABLE IF EXISTS public.leave_requests CASCADE;
DROP TABLE IF EXISTS public.projects CASCADE;
DROP TABLE IF EXISTS public.report_daily_stats CASCADE;
DROP TABLE IF EXISTS public.schedule_entries CASCADE;
DROP TABLE IF EXISTS public.schedule_histories CASCADE;
DROP TABLE IF EXISTS public.schedule_plans CASCADE;
DROP TABLE IF EXISTS public.seq_counters CASCADE;
DROP TABLE IF EXISTS public.shifts CASCADE;
DROP TABLE IF EXISTS public.sla_policies CASCADE;
DROP TABLE IF EXISTS public.stat_dirty_ranges CASCADE;
DROP TABLE IF EXISTS public.sys_user CASCADE;
DROP TABLE IF EXISTS public.task_handovers CASCADE;
DROP TABLE IF EXISTS public.task_items CASCADE;
DROP TABLE IF EXISTS public.tasks CASCADE;
DROP TABLE IF EXISTS public.teams CASCADE;
DROP TABLE IF EXISTS public.template_items CASCADE;
DROP TABLE IF EXISTS public.user_preferences CASCADE;
DROP TABLE IF EXISTS public.webhook_logs CASCADE;
DROP TABLE IF EXISTS public.webhook_tokens CASCADE;

CREATE TABLE public.audit_log (
    id bigint NOT NULL,
    trace_id character varying(64),
    operator_id bigint,
    operator_name character varying(64),
    action character varying(64),
    object_type character varying(32),
    object_id character varying(64),
    detail text,
    ip character varying(64),
    user_agent character varying(255),
    created_at timestamp with time zone
);


ALTER TABLE public.audit_log OWNER TO CURRENT_USER;

--
-- Name: audit_log_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.audit_log_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.audit_log_id_seq OWNER TO CURRENT_USER;

--
-- Name: audit_log_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.audit_log_id_seq OWNED BY public.audit_log.id;


--
-- Name: dict_items; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.dict_items (
    id bigint NOT NULL,
    dict_type character varying(32),
    code character varying(32),
    name character varying(64),
    remark character varying(255),
    extra text,
    sort_no bigint,
    enabled boolean DEFAULT true,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);


ALTER TABLE public.dict_items OWNER TO CURRENT_USER;

--
-- Name: dict_items_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.dict_items_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.dict_items_id_seq OWNER TO CURRENT_USER;

--
-- Name: dict_items_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.dict_items_id_seq OWNED BY public.dict_items.id;


--
-- Name: duty_adjustments; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.duty_adjustments (
    id bigint NOT NULL,
    adjust_date character varying(10),
    action character varying(16),
    shift_id bigint,
    plan_id bigint,
    from_user_id bigint,
    to_user_id bigint,
    reason character varying(500),
    before_snapshot text,
    after_snapshot text,
    operator_id bigint,
    created_at timestamp with time zone
);


ALTER TABLE public.duty_adjustments OWNER TO CURRENT_USER;

--
-- Name: duty_adjustments_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.duty_adjustments_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.duty_adjustments_id_seq OWNER TO CURRENT_USER;

--
-- Name: duty_adjustments_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.duty_adjustments_id_seq OWNED BY public.duty_adjustments.id;


--
-- Name: handover_items; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.handover_items (
    id bigint NOT NULL,
    handover_id bigint,
    object_type character varying(32),
    object_id bigint,
    from_user_id bigint,
    to_user_id bigint,
    created_at timestamp with time zone
);


ALTER TABLE public.handover_items OWNER TO CURRENT_USER;

--
-- Name: handover_items_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.handover_items_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.handover_items_id_seq OWNER TO CURRENT_USER;

--
-- Name: handover_items_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.handover_items_id_seq OWNED BY public.handover_items.id;


--
-- Name: handovers; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.handovers (
    id bigint NOT NULL,
    handover_no character varying(32),
    from_user_id bigint,
    to_user_id bigint,
    handover_type character varying(16),
    effective_date character varying(10),
    scopes text,
    stat_json text,
    description character varying(1000),
    disabled_from boolean,
    operated_by bigint,
    created_at timestamp with time zone
);


ALTER TABLE public.handovers OWNER TO CURRENT_USER;

--
-- Name: handovers_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.handovers_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.handovers_id_seq OWNER TO CURRENT_USER;

--
-- Name: handovers_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.handovers_id_seq OWNED BY public.handovers.id;


--
-- Name: holidays; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.holidays (
    id bigint NOT NULL,
    name character varying(64),
    start_date character varying(10),
    end_date character varying(10),
    created_by bigint,
    updated_by bigint,
    version bigint,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);


ALTER TABLE public.holidays OWNER TO CURRENT_USER;

--
-- Name: holidays_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.holidays_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.holidays_id_seq OWNER TO CURRENT_USER;

--
-- Name: holidays_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.holidays_id_seq OWNED BY public.holidays.id;


--
-- Name: improvement_logs; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.improvement_logs (
    id bigint NOT NULL,
    improvement_id bigint,
    log_type character varying(16),
    content character varying(2000),
    from_status character varying(16),
    to_status character varying(16),
    actor_id bigint,
    actor_name character varying(64),
    created_at timestamp with time zone
);


ALTER TABLE public.improvement_logs OWNER TO CURRENT_USER;

--
-- Name: improvement_logs_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.improvement_logs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.improvement_logs_id_seq OWNER TO CURRENT_USER;

--
-- Name: improvement_logs_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.improvement_logs_id_seq OWNED BY public.improvement_logs.id;


--
-- Name: improvements; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.improvements (
    id bigint NOT NULL,
    improvement_no character varying(32),
    title character varying(255),
    description character varying(2000),
    root_cause character varying(2000),
    measure character varying(2000),
    project_id bigint,
    priority character varying(8),
    due_date character varying(10),
    status character varying(16),
    submitted_by bigint,
    submitted_at timestamp with time zone,
    owner_id bigint,
    reviewed_by bigint,
    reviewed_at timestamp with time zone,
    review_note character varying(1000),
    verify_conclusion character varying(2000),
    verified_at timestamp with time zone,
    finished_at timestamp with time zone,
    closed_at timestamp with time zone,
    source_incident_id bigint,
    source_task_id bigint,
    source_item_id bigint,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    version bigint,
    deleted_at timestamp with time zone
);


ALTER TABLE public.improvements OWNER TO CURRENT_USER;

--
-- Name: improvements_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.improvements_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.improvements_id_seq OWNER TO CURRENT_USER;

--
-- Name: improvements_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.improvements_id_seq OWNED BY public.improvements.id;


--
-- Name: incident_timelines; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.incident_timelines (
    id bigint NOT NULL,
    incident_id bigint,
    event_type character varying(32),
    content character varying(2000),
    from_status character varying(16),
    to_status character varying(16),
    actor_id bigint,
    actor_name character varying(64),
    from_name character varying(64),
    to_name character varying(64),
    reason character varying(500),
    created_at timestamp with time zone
);


ALTER TABLE public.incident_timelines OWNER TO CURRENT_USER;

--
-- Name: incident_timelines_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.incident_timelines_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.incident_timelines_id_seq OWNER TO CURRENT_USER;

--
-- Name: incident_timelines_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.incident_timelines_id_seq OWNED BY public.incident_timelines.id;


--
-- Name: incidents; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.incidents (
    id bigint NOT NULL,
    incident_no character varying(32),
    title character varying(255),
    level character varying(8),
    category character varying(32),
    scope character varying(500),
    description character varying(2000),
    project_id bigint,
    env_code character varying(32),
    status character varying(16),
    reporter_id bigint,
    owner_id bigint,
    source character varying(16),
    source_task_id bigint,
    source_item_id bigint,
    resolution_reason character varying(2000),
    resolution_actions character varying(2000),
    resolution_root_cause character varying(2000),
    attribution character varying(32),
    closed_at timestamp with time zone,
    first_response_at timestamp with time zone,
    response_minutes bigint,
    close_minutes bigint,
    sla_response_minutes bigint,
    response_ok boolean,
    reopen_count bigint,
    dedupe_key character varying(255),
    alert_name character varying(255),
    alert_instance character varying(255),
    alert_severity character varying(32),
    alert_starts_at timestamp with time zone,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    created_by bigint,
    updated_by bigint,
    version bigint
);


ALTER TABLE public.incidents OWNER TO CURRENT_USER;

--
-- Name: incidents_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.incidents_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.incidents_id_seq OWNER TO CURRENT_USER;

--
-- Name: incidents_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.incidents_id_seq OWNED BY public.incidents.id;


--
-- Name: inspection_templates; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.inspection_templates (
    id bigint NOT NULL,
    name character varying(128),
    freq character varying(16),
    shift_ids text NOT NULL DEFAULT '[]',
    owner_ids text NOT NULL DEFAULT '[]',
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


ALTER TABLE public.inspection_templates OWNER TO CURRENT_USER;

--
-- Name: inspection_templates_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.inspection_templates_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.inspection_templates_id_seq OWNER TO CURRENT_USER;

--
-- Name: inspection_templates_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.inspection_templates_id_seq OWNED BY public.inspection_templates.id;


--
-- Name: job_lock; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.job_lock (
    lock_name character varying(64) NOT NULL,
    owner character varying(96),
    expires_at timestamp with time zone,
    updated_at timestamp with time zone
);


ALTER TABLE public.job_lock OWNER TO CURRENT_USER;

--
-- Name: job_runs; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.job_runs (
    id bigint NOT NULL,
    job_type character varying(32),
    biz_date character varying(10),
    status character varying(16),
    attempt bigint,
    affected_rows bigint,
    started_at timestamp with time zone,
    finished_at timestamp with time zone,
    error_msg character varying(1000),
    error_stack character varying(8000),
    trace_id character varying(64),
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);


ALTER TABLE public.job_runs OWNER TO CURRENT_USER;

--
-- Name: job_runs_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.job_runs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.job_runs_id_seq OWNER TO CURRENT_USER;

--
-- Name: job_runs_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.job_runs_id_seq OWNED BY public.job_runs.id;


--
-- Name: knowledge_articles; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.knowledge_articles (
    id bigint NOT NULL,
    article_type character varying(16),
    title character varying(255),
    content text,
    tags text,
    project_id bigint,
    category character varying(32),
    template_item_id bigint,
    status character varying(16),
    author_id bigint,
    published_at timestamp with time zone,
    current_version bigint,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    version bigint,
    deleted_at timestamp with time zone
);


ALTER TABLE public.knowledge_articles OWNER TO CURRENT_USER;

--
-- Name: knowledge_articles_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.knowledge_articles_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.knowledge_articles_id_seq OWNER TO CURRENT_USER;

--
-- Name: knowledge_articles_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.knowledge_articles_id_seq OWNED BY public.knowledge_articles.id;


--
-- Name: knowledge_drafts; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.knowledge_drafts (
    id bigint NOT NULL,
    article_id bigint,
    author_id bigint,
    title character varying(255),
    article_type character varying(16),
    tags text,
    content text,
    category character varying(32),
    template_item_id bigint,
    version bigint,
    updated_at timestamp with time zone
);


ALTER TABLE public.knowledge_drafts OWNER TO CURRENT_USER;

--
-- Name: knowledge_drafts_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.knowledge_drafts_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.knowledge_drafts_id_seq OWNER TO CURRENT_USER;

--
-- Name: knowledge_drafts_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.knowledge_drafts_id_seq OWNED BY public.knowledge_drafts.id;


--
-- Name: knowledge_versions; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.knowledge_versions (
    id bigint NOT NULL,
    article_id bigint,
    version_no bigint,
    title character varying(255),
    article_type character varying(16),
    tags text,
    content text,
    summary character varying(255),
    actor_id bigint,
    actor_name character varying(64),
    created_at timestamp with time zone
);


ALTER TABLE public.knowledge_versions OWNER TO CURRENT_USER;

--
-- Name: knowledge_versions_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.knowledge_versions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.knowledge_versions_id_seq OWNER TO CURRENT_USER;

--
-- Name: knowledge_versions_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.knowledge_versions_id_seq OWNED BY public.knowledge_versions.id;


--
-- Name: kp_iperiod_stats; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.kp_iperiod_stats (
    id bigint NOT NULL,
    period_type character varying(16),
    period character varying(16),
    project_id bigint,
    user_id bigint,
    raw_json text,
    score_json text,
    weight_json text,
    total_score numeric,
    bonus numeric,
    fingerprint character varying(32),
    caliber_version character varying(16),
    recalc_count bigint,
    computed_at timestamp with time zone
);


ALTER TABLE public.kp_iperiod_stats OWNER TO CURRENT_USER;

--
-- Name: kp_iperiod_stats_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.kp_iperiod_stats_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.kp_iperiod_stats_id_seq OWNER TO CURRENT_USER;

--
-- Name: kp_iperiod_stats_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.kp_iperiod_stats_id_seq OWNED BY public.kp_iperiod_stats.id;


--
-- Name: kpi_weights; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.kpi_weights (
    id bigint NOT NULL,
    task_rate bigint,
    miss_rate bigint,
    response_rate bigint,
    improvement_rate bigint,
    attendance_rate bigint,
    updated_by bigint,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);


ALTER TABLE public.kpi_weights OWNER TO CURRENT_USER;

--
-- Name: kpi_weights_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.kpi_weights_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.kpi_weights_id_seq OWNER TO CURRENT_USER;

--
-- Name: kpi_weights_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.kpi_weights_id_seq OWNED BY public.kpi_weights.id;


--
-- Name: leave_backups; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.leave_backups (
    id bigint NOT NULL,
    leave_id bigint,
    leave_date character varying(10),
    shift_id bigint,
    backup_user_id bigint,
    created_at timestamp with time zone
);


ALTER TABLE public.leave_backups OWNER TO CURRENT_USER;

--
-- Name: leave_backups_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.leave_backups_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.leave_backups_id_seq OWNER TO CURRENT_USER;

--
-- Name: leave_backups_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.leave_backups_id_seq OWNED BY public.leave_backups.id;


--
-- Name: leave_requests; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.leave_requests (
    id bigint NOT NULL,
    user_id bigint,
    start_date character varying(10),
    end_date character varying(10),
    shift_id bigint,
    mode character varying(16),
    start_time character varying(8),
    end_time character varying(8),
    reason character varying(500),
    status character varying(16),
    approver_id bigint,
    decided_at character varying(30),
    comment character varying(500),
    revoked_at character varying(30),
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    version bigint
);


ALTER TABLE public.leave_requests OWNER TO CURRENT_USER;

--
-- Name: leave_requests_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.leave_requests_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.leave_requests_id_seq OWNER TO CURRENT_USER;

--
-- Name: leave_requests_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.leave_requests_id_seq OWNED BY public.leave_requests.id;


--
-- Name: project_envs; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.project_envs (
    id bigint NOT NULL,
    project_id bigint,
    env_code character varying(32),
    sort_no bigint
);


ALTER TABLE public.project_envs OWNER TO CURRENT_USER;

--
-- Name: project_envs_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.project_envs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.project_envs_id_seq OWNER TO CURRENT_USER;

--
-- Name: project_envs_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.project_envs_id_seq OWNED BY public.project_envs.id;


--
-- Name: project_members; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.project_members (
    id bigint NOT NULL,
    project_id bigint,
    user_id bigint
);


ALTER TABLE public.project_members OWNER TO CURRENT_USER;

--
-- Name: project_members_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.project_members_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.project_members_id_seq OWNER TO CURRENT_USER;

--
-- Name: project_members_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.project_members_id_seq OWNED BY public.project_members.id;


--
-- Name: projects; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.projects (
    id bigint NOT NULL,
    code character varying(64),
    name character varying(128),
    status character varying(16),
    owner_id bigint,
    start_date character varying(10),
    end_date character varying(10),
    description character varying(1000),
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    created_by bigint,
    updated_by bigint,
    version bigint,
    deleted_at timestamp with time zone
);


ALTER TABLE public.projects OWNER TO CURRENT_USER;

--
-- Name: projects_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.projects_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.projects_id_seq OWNER TO CURRENT_USER;

--
-- Name: projects_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.projects_id_seq OWNED BY public.projects.id;


--
-- Name: report_daily_stats; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.report_daily_stats (
    id bigint NOT NULL,
    stat_date character varying(10),
    dim_type character varying(16),
    dim_id character varying(32),
    metrics text,
    task_rate numeric,
    duty_rate numeric,
    resp_rate numeric,
    imp_rate numeric,
    inc_total bigint,
    missed bigint,
    on_duty bigint,
    fingerprint character varying(32),
    caliber_version character varying(16),
    recalc_count bigint,
    computed_at timestamp with time zone
);


ALTER TABLE public.report_daily_stats OWNER TO CURRENT_USER;

--
-- Name: report_daily_stats_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.report_daily_stats_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.report_daily_stats_id_seq OWNER TO CURRENT_USER;

--
-- Name: report_daily_stats_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.report_daily_stats_id_seq OWNED BY public.report_daily_stats.id;


--
-- Name: schedule_entries; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.schedule_entries (
    id bigint NOT NULL,
    entry_date character varying(10),
    user_id bigint,
    planned_user_id bigint,
    shift_id bigint,
    plan_id bigint,
    source character varying(16) DEFAULT 'plan'::character varying,
    status character varying(16) DEFAULT 'normal'::character varying,
    leave_id bigint,
    adjust_id bigint,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);


ALTER TABLE public.schedule_entries OWNER TO CURRENT_USER;

--
-- Name: schedule_entries_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.schedule_entries_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.schedule_entries_id_seq OWNER TO CURRENT_USER;

--
-- Name: schedule_entries_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.schedule_entries_id_seq OWNED BY public.schedule_entries.id;


--
-- Name: schedule_histories; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.schedule_histories (
    id bigint NOT NULL,
    biz_type character varying(16),
    action character varying(32),
    biz_date character varying(10),
    target_id character varying(64),
    target_label character varying(255),
    before_snapshot text,
    after_snapshot text,
    note character varying(500),
    operator_id bigint,
    operator_name character varying(64),
    created_at timestamp with time zone
);


ALTER TABLE public.schedule_histories OWNER TO CURRENT_USER;

--
-- Name: schedule_histories_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.schedule_histories_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.schedule_histories_id_seq OWNER TO CURRENT_USER;

--
-- Name: schedule_histories_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.schedule_histories_id_seq OWNED BY public.schedule_histories.id;


--
-- Name: schedule_plans; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.schedule_plans (
    id bigint NOT NULL,
    name character varying(128),
    user_id bigint,
    shift_id bigint,
    freq character varying(16),
    weekdays character varying(32),
    repeat_interval integer NOT NULL DEFAULT 1,
    start_date character varying(10),
    end_date character varying(10),
    skip_holiday boolean,
    enabled boolean DEFAULT true,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    created_by bigint,
    updated_by bigint,
    version bigint,
    deleted_at timestamp with time zone
);


ALTER TABLE public.schedule_plans OWNER TO CURRENT_USER;

--
-- Name: schedule_plans_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.schedule_plans_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.schedule_plans_id_seq OWNER TO CURRENT_USER;

--
-- Name: schedule_plans_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.schedule_plans_id_seq OWNED BY public.schedule_plans.id;


--
-- Name: seq_counters; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.seq_counters (
    id bigint NOT NULL,
    biz_type character varying(16),
    period character varying(16),
    current_no bigint
);


ALTER TABLE public.seq_counters OWNER TO CURRENT_USER;

--
-- Name: seq_counters_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.seq_counters_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.seq_counters_id_seq OWNER TO CURRENT_USER;

--
-- Name: seq_counters_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.seq_counters_id_seq OWNED BY public.seq_counters.id;


--
-- Name: shifts; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.shifts (
    id bigint NOT NULL,
    name character varying(64),
    start_time character varying(8),
    end_time character varying(8),
    color character varying(16),
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone
);


ALTER TABLE public.shifts OWNER TO CURRENT_USER;

--
-- Name: shifts_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.shifts_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.shifts_id_seq OWNER TO CURRENT_USER;

--
-- Name: shifts_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.shifts_id_seq OWNED BY public.shifts.id;


--
-- Name: sla_policies; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.sla_policies (
    id bigint NOT NULL,
    level character varying(8),
    response_minutes bigint,
    resolve_minutes bigint,
    enabled boolean DEFAULT true,
    updated_by bigint,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);


ALTER TABLE public.sla_policies OWNER TO CURRENT_USER;

--
-- Name: sla_policies_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.sla_policies_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.sla_policies_id_seq OWNER TO CURRENT_USER;

--
-- Name: sla_policies_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.sla_policies_id_seq OWNED BY public.sla_policies.id;


--
-- Name: stat_dirty_ranges; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.stat_dirty_ranges (
    id bigint NOT NULL,
    start_date character varying(10),
    end_date character varying(10),
    reason character varying(64),
    source_type character varying(32),
    source_id bigint,
    created_at timestamp with time zone,
    processed_at timestamp with time zone
);


ALTER TABLE public.stat_dirty_ranges OWNER TO CURRENT_USER;

--
-- Name: stat_dirty_ranges_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.stat_dirty_ranges_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.stat_dirty_ranges_id_seq OWNER TO CURRENT_USER;

--
-- Name: stat_dirty_ranges_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.stat_dirty_ranges_id_seq OWNED BY public.stat_dirty_ranges.id;


--
-- Name: sys_session; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.sys_session (
    id bigint NOT NULL,
    user_id bigint,
    jti character varying(36),
    issued_at timestamp with time zone,
    expires_at timestamp with time zone,
    revoked_at timestamp with time zone,
    ip character varying(64),
    user_agent character varying(255)
);


ALTER TABLE public.sys_session OWNER TO CURRENT_USER;

--
-- Name: sys_session_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.sys_session_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.sys_session_id_seq OWNER TO CURRENT_USER;

--
-- Name: sys_session_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.sys_session_id_seq OWNED BY public.sys_session.id;


--
-- Name: sys_user; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.sys_user (
    id bigint NOT NULL,
    emp_no character varying(32),
    name character varying(64),
    email character varying(128),
    phone character varying(32),
    role character varying(16),
    team_id bigint,
    password_hash character varying(255),
    status character varying(16),
    login_fail_cnt bigint,
    locked_until timestamp with time zone,
    last_login_at timestamp with time zone,
    version bigint,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone
);


ALTER TABLE public.sys_user OWNER TO CURRENT_USER;

--
-- Name: sys_user_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.sys_user_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.sys_user_id_seq OWNER TO CURRENT_USER;

--
-- Name: sys_user_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.sys_user_id_seq OWNED BY public.sys_user.id;


--
-- Name: task_handovers; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.task_handovers (
    id bigint NOT NULL,
    task_id bigint,
    from_user_id bigint,
    to_user_id bigint,
    reason character varying(500),
    operated_by bigint,
    created_at timestamp with time zone
);


ALTER TABLE public.task_handovers OWNER TO CURRENT_USER;

--
-- Name: task_handovers_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.task_handovers_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.task_handovers_id_seq OWNER TO CURRENT_USER;

--
-- Name: task_handovers_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.task_handovers_id_seq OWNED BY public.task_handovers.id;


--
-- Name: task_items; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.task_items (
    id bigint NOT NULL,
    task_id bigint,
    source_item_id bigint,
    sort_no bigint,
    title character varying(255),
    required boolean DEFAULT true,
    done boolean,
    abnormal boolean,
    result character varying(1000),
    incident_id bigint,
    done_at timestamp with time zone,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    version bigint
);


ALTER TABLE public.task_items OWNER TO CURRENT_USER;

--
-- Name: task_items_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.task_items_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.task_items_id_seq OWNER TO CURRENT_USER;

--
-- Name: task_items_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.task_items_id_seq OWNED BY public.task_items.id;


--
-- Name: tasks; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.tasks (
    id bigint NOT NULL,
    task_no character varying(32),
    kind character varying(16),
    title character varying(255),
    template_id bigint,
    project_id bigint,
    env_code character varying(32),
    shift_id bigint,
    task_date character varying(10),
    task_time character varying(8),
    assignee_id bigint,
    origin_assignee_id bigint,
    executor_ids text NOT NULL DEFAULT '[]',
    status character varying(16),
    description character varying(1000),
    note character varying(500),
    completed_at timestamp with time zone,
    cancelled_at timestamp with time zone,
    cancelled_by bigint,
    cancel_reason character varying(500),
    reassigned_from bigint,
    item_total bigint,
    item_done bigint,
    required_total bigint,
    required_done bigint,
    abnormal_total bigint,
    dedupe_key character varying(255),
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    created_by bigint,
    updated_by bigint,
    version bigint
);


ALTER TABLE public.tasks OWNER TO CURRENT_USER;

--
-- Name: tasks_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.tasks_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.tasks_id_seq OWNER TO CURRENT_USER;

--
-- Name: tasks_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.tasks_id_seq OWNED BY public.tasks.id;


--
-- Name: teams; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.teams (
    id bigint NOT NULL,
    name character varying(64),
    description character varying(255),
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone
);


ALTER TABLE public.teams OWNER TO CURRENT_USER;

--
-- Name: teams_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.teams_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.teams_id_seq OWNER TO CURRENT_USER;

--
-- Name: teams_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.teams_id_seq OWNED BY public.teams.id;


--
-- Name: template_items; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.template_items (
    id bigint NOT NULL,
    template_id bigint,
    sort_no bigint,
    title character varying(255),
    required boolean DEFAULT true,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);


ALTER TABLE public.template_items OWNER TO CURRENT_USER;

--
-- Name: template_items_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.template_items_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.template_items_id_seq OWNER TO CURRENT_USER;

--
-- Name: template_items_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.template_items_id_seq OWNED BY public.template_items.id;


--
-- Name: user_preferences; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.user_preferences (
    id bigint NOT NULL,
    user_id bigint,
    page_key character varying(64),
    value_json text,
    updated_at timestamp with time zone
);


ALTER TABLE public.user_preferences OWNER TO CURRENT_USER;

--
-- Name: user_preferences_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.user_preferences_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.user_preferences_id_seq OWNER TO CURRENT_USER;

--
-- Name: user_preferences_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.user_preferences_id_seq OWNED BY public.user_preferences.id;


--
-- Name: webhook_logs; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.webhook_logs (
    id bigint NOT NULL,
    project_id bigint,
    env_code character varying(32),
    alert_name character varying(255),
    instance character varying(255),
    severity character varying(32),
    starts_at character varying(40),
    result character varying(16),
    incident_id bigint,
    payload text,
    created_at timestamp with time zone
);


ALTER TABLE public.webhook_logs OWNER TO CURRENT_USER;

--
-- Name: webhook_logs_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.webhook_logs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.webhook_logs_id_seq OWNER TO CURRENT_USER;

--
-- Name: webhook_logs_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.webhook_logs_id_seq OWNED BY public.webhook_logs.id;


--
-- Name: webhook_tokens; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.webhook_tokens (
    id bigint NOT NULL,
    project_id bigint,
    env_code character varying(32),
    token_prefix character varying(16),
    token_tail character varying(8),
    token_hash character varying(64),
    enabled boolean DEFAULT true,
    created_by bigint,
    created_at timestamp with time zone,
    revoked_at timestamp with time zone
);


ALTER TABLE public.webhook_tokens OWNER TO CURRENT_USER;

--
-- Name: webhook_tokens_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.webhook_tokens_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.webhook_tokens_id_seq OWNER TO CURRENT_USER;

--
-- Name: webhook_tokens_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.webhook_tokens_id_seq OWNED BY public.webhook_tokens.id;


--
-- Name: audit_log id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_log ALTER COLUMN id SET DEFAULT nextval('public.audit_log_id_seq'::regclass);


--
-- Name: dict_items id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.dict_items ALTER COLUMN id SET DEFAULT nextval('public.dict_items_id_seq'::regclass);


--
-- Name: duty_adjustments id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.duty_adjustments ALTER COLUMN id SET DEFAULT nextval('public.duty_adjustments_id_seq'::regclass);


--
-- Name: handover_items id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.handover_items ALTER COLUMN id SET DEFAULT nextval('public.handover_items_id_seq'::regclass);


--
-- Name: handovers id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.handovers ALTER COLUMN id SET DEFAULT nextval('public.handovers_id_seq'::regclass);


--
-- Name: holidays id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.holidays ALTER COLUMN id SET DEFAULT nextval('public.holidays_id_seq'::regclass);


--
-- Name: improvement_logs id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.improvement_logs ALTER COLUMN id SET DEFAULT nextval('public.improvement_logs_id_seq'::regclass);


--
-- Name: improvements id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.improvements ALTER COLUMN id SET DEFAULT nextval('public.improvements_id_seq'::regclass);


--
-- Name: incident_timelines id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.incident_timelines ALTER COLUMN id SET DEFAULT nextval('public.incident_timelines_id_seq'::regclass);


--
-- Name: incidents id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.incidents ALTER COLUMN id SET DEFAULT nextval('public.incidents_id_seq'::regclass);


--
-- Name: inspection_templates id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inspection_templates ALTER COLUMN id SET DEFAULT nextval('public.inspection_templates_id_seq'::regclass);


--
-- Name: job_runs id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.job_runs ALTER COLUMN id SET DEFAULT nextval('public.job_runs_id_seq'::regclass);


--
-- Name: knowledge_articles id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.knowledge_articles ALTER COLUMN id SET DEFAULT nextval('public.knowledge_articles_id_seq'::regclass);


--
-- Name: knowledge_drafts id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.knowledge_drafts ALTER COLUMN id SET DEFAULT nextval('public.knowledge_drafts_id_seq'::regclass);


--
-- Name: knowledge_versions id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.knowledge_versions ALTER COLUMN id SET DEFAULT nextval('public.knowledge_versions_id_seq'::regclass);


--
-- Name: kp_iperiod_stats id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.kp_iperiod_stats ALTER COLUMN id SET DEFAULT nextval('public.kp_iperiod_stats_id_seq'::regclass);


--
-- Name: kpi_weights id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.kpi_weights ALTER COLUMN id SET DEFAULT nextval('public.kpi_weights_id_seq'::regclass);


--
-- Name: leave_backups id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.leave_backups ALTER COLUMN id SET DEFAULT nextval('public.leave_backups_id_seq'::regclass);


--
-- Name: leave_requests id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.leave_requests ALTER COLUMN id SET DEFAULT nextval('public.leave_requests_id_seq'::regclass);


--
-- Name: project_envs id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_envs ALTER COLUMN id SET DEFAULT nextval('public.project_envs_id_seq'::regclass);


--
-- Name: project_members id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_members ALTER COLUMN id SET DEFAULT nextval('public.project_members_id_seq'::regclass);


--
-- Name: projects id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.projects ALTER COLUMN id SET DEFAULT nextval('public.projects_id_seq'::regclass);


--
-- Name: report_daily_stats id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.report_daily_stats ALTER COLUMN id SET DEFAULT nextval('public.report_daily_stats_id_seq'::regclass);


--
-- Name: schedule_entries id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.schedule_entries ALTER COLUMN id SET DEFAULT nextval('public.schedule_entries_id_seq'::regclass);


--
-- Name: schedule_histories id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.schedule_histories ALTER COLUMN id SET DEFAULT nextval('public.schedule_histories_id_seq'::regclass);


--
-- Name: schedule_plans id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.schedule_plans ALTER COLUMN id SET DEFAULT nextval('public.schedule_plans_id_seq'::regclass);


--
-- Name: seq_counters id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.seq_counters ALTER COLUMN id SET DEFAULT nextval('public.seq_counters_id_seq'::regclass);


--
-- Name: shifts id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.shifts ALTER COLUMN id SET DEFAULT nextval('public.shifts_id_seq'::regclass);


--
-- Name: sla_policies id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sla_policies ALTER COLUMN id SET DEFAULT nextval('public.sla_policies_id_seq'::regclass);


--
-- Name: stat_dirty_ranges id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.stat_dirty_ranges ALTER COLUMN id SET DEFAULT nextval('public.stat_dirty_ranges_id_seq'::regclass);


--
-- Name: sys_session id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sys_session ALTER COLUMN id SET DEFAULT nextval('public.sys_session_id_seq'::regclass);


--
-- Name: sys_user id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sys_user ALTER COLUMN id SET DEFAULT nextval('public.sys_user_id_seq'::regclass);


--
-- Name: task_handovers id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.task_handovers ALTER COLUMN id SET DEFAULT nextval('public.task_handovers_id_seq'::regclass);


--
-- Name: task_items id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.task_items ALTER COLUMN id SET DEFAULT nextval('public.task_items_id_seq'::regclass);


--
-- Name: tasks id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tasks ALTER COLUMN id SET DEFAULT nextval('public.tasks_id_seq'::regclass);


--
-- Name: teams id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.teams ALTER COLUMN id SET DEFAULT nextval('public.teams_id_seq'::regclass);


--
-- Name: template_items id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.template_items ALTER COLUMN id SET DEFAULT nextval('public.template_items_id_seq'::regclass);


--
-- Name: user_preferences id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.user_preferences ALTER COLUMN id SET DEFAULT nextval('public.user_preferences_id_seq'::regclass);


--
-- Name: webhook_logs id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.webhook_logs ALTER COLUMN id SET DEFAULT nextval('public.webhook_logs_id_seq'::regclass);


--
-- Name: webhook_tokens id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.webhook_tokens ALTER COLUMN id SET DEFAULT nextval('public.webhook_tokens_id_seq'::regclass);


--
-- Name: audit_log audit_log_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_log
    ADD CONSTRAINT audit_log_pkey PRIMARY KEY (id);


--
-- Name: dict_items dict_items_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.dict_items
    ADD CONSTRAINT dict_items_pkey PRIMARY KEY (id);


--
-- Name: duty_adjustments duty_adjustments_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.duty_adjustments
    ADD CONSTRAINT duty_adjustments_pkey PRIMARY KEY (id);


--
-- Name: handover_items handover_items_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.handover_items
    ADD CONSTRAINT handover_items_pkey PRIMARY KEY (id);


--
-- Name: handovers handovers_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.handovers
    ADD CONSTRAINT handovers_pkey PRIMARY KEY (id);


--
-- Name: holidays holidays_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.holidays
    ADD CONSTRAINT holidays_pkey PRIMARY KEY (id);


--
-- Name: improvement_logs improvement_logs_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.improvement_logs
    ADD CONSTRAINT improvement_logs_pkey PRIMARY KEY (id);


--
-- Name: improvements improvements_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.improvements
    ADD CONSTRAINT improvements_pkey PRIMARY KEY (id);


--
-- Name: incident_timelines incident_timelines_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.incident_timelines
    ADD CONSTRAINT incident_timelines_pkey PRIMARY KEY (id);


--
-- Name: incidents incidents_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.incidents
    ADD CONSTRAINT incidents_pkey PRIMARY KEY (id);


--
-- Name: inspection_templates inspection_templates_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inspection_templates
    ADD CONSTRAINT inspection_templates_pkey PRIMARY KEY (id);


--
-- Name: job_lock job_lock_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.job_lock
    ADD CONSTRAINT job_lock_pkey PRIMARY KEY (lock_name);


--
-- Name: job_runs job_runs_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.job_runs
    ADD CONSTRAINT job_runs_pkey PRIMARY KEY (id);


--
-- Name: knowledge_articles knowledge_articles_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.knowledge_articles
    ADD CONSTRAINT knowledge_articles_pkey PRIMARY KEY (id);


--
-- Name: knowledge_drafts knowledge_drafts_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.knowledge_drafts
    ADD CONSTRAINT knowledge_drafts_pkey PRIMARY KEY (id);


--
-- Name: knowledge_versions knowledge_versions_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.knowledge_versions
    ADD CONSTRAINT knowledge_versions_pkey PRIMARY KEY (id);


--
-- Name: kp_iperiod_stats kp_iperiod_stats_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.kp_iperiod_stats
    ADD CONSTRAINT kp_iperiod_stats_pkey PRIMARY KEY (id);


--
-- Name: kpi_weights kpi_weights_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.kpi_weights
    ADD CONSTRAINT kpi_weights_pkey PRIMARY KEY (id);


--
-- Name: leave_backups leave_backups_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.leave_backups
    ADD CONSTRAINT leave_backups_pkey PRIMARY KEY (id);


--
-- Name: leave_requests leave_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.leave_requests
    ADD CONSTRAINT leave_requests_pkey PRIMARY KEY (id);


--
-- Name: project_envs project_envs_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_envs
    ADD CONSTRAINT project_envs_pkey PRIMARY KEY (id);


--
-- Name: project_members project_members_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_pkey PRIMARY KEY (id);


--
-- Name: projects projects_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_pkey PRIMARY KEY (id);


--
-- Name: report_daily_stats report_daily_stats_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.report_daily_stats
    ADD CONSTRAINT report_daily_stats_pkey PRIMARY KEY (id);


--
-- Name: schedule_entries schedule_entries_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.schedule_entries
    ADD CONSTRAINT schedule_entries_pkey PRIMARY KEY (id);


--
-- Name: schedule_histories schedule_histories_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.schedule_histories
    ADD CONSTRAINT schedule_histories_pkey PRIMARY KEY (id);


--
-- Name: schedule_plans schedule_plans_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.schedule_plans
    ADD CONSTRAINT schedule_plans_pkey PRIMARY KEY (id);


--
-- Name: seq_counters seq_counters_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.seq_counters
    ADD CONSTRAINT seq_counters_pkey PRIMARY KEY (id);


--
-- Name: shifts shifts_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.shifts
    ADD CONSTRAINT shifts_pkey PRIMARY KEY (id);


--
-- Name: sla_policies sla_policies_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sla_policies
    ADD CONSTRAINT sla_policies_pkey PRIMARY KEY (id);


--
-- Name: stat_dirty_ranges stat_dirty_ranges_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.stat_dirty_ranges
    ADD CONSTRAINT stat_dirty_ranges_pkey PRIMARY KEY (id);


--
-- Name: sys_session sys_session_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sys_session
    ADD CONSTRAINT sys_session_pkey PRIMARY KEY (id);


--
-- Name: sys_user sys_user_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sys_user
    ADD CONSTRAINT sys_user_pkey PRIMARY KEY (id);


--
-- Name: task_handovers task_handovers_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.task_handovers
    ADD CONSTRAINT task_handovers_pkey PRIMARY KEY (id);


--
-- Name: task_items task_items_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.task_items
    ADD CONSTRAINT task_items_pkey PRIMARY KEY (id);


--
-- Name: tasks tasks_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_pkey PRIMARY KEY (id);


--
-- Name: teams teams_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.teams
    ADD CONSTRAINT teams_pkey PRIMARY KEY (id);


--
-- Name: template_items template_items_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.template_items
    ADD CONSTRAINT template_items_pkey PRIMARY KEY (id);


--
-- Name: user_preferences user_preferences_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.user_preferences
    ADD CONSTRAINT user_preferences_pkey PRIMARY KEY (id);


--
-- Name: webhook_logs webhook_logs_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.webhook_logs
    ADD CONSTRAINT webhook_logs_pkey PRIMARY KEY (id);


--
-- Name: webhook_tokens webhook_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.webhook_tokens
    ADD CONSTRAINT webhook_tokens_pkey PRIMARY KEY (id);


--
-- Name: idx_audit_log_action; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_audit_log_action ON public.audit_log USING btree (action);


--
-- Name: idx_audit_log_object_type; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_audit_log_object_type ON public.audit_log USING btree (object_type);


--
-- Name: idx_audit_log_operator_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_audit_log_operator_id ON public.audit_log USING btree (operator_id);


--
-- Name: idx_audit_log_trace_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_audit_log_trace_id ON public.audit_log USING btree (trace_id);


--
-- Name: idx_duty_adjustments_adjust_date; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_duty_adjustments_adjust_date ON public.duty_adjustments USING btree (adjust_date);


--
-- Name: idx_duty_adjustments_operator_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_duty_adjustments_operator_id ON public.duty_adjustments USING btree (operator_id);


--
-- Name: idx_handovers_from_user_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_handovers_from_user_id ON public.handovers USING btree (from_user_id);


--
-- Name: idx_handovers_to_user_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_handovers_to_user_id ON public.handovers USING btree (to_user_id);


--
-- Name: idx_holidays_end_date; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_holidays_end_date ON public.holidays USING btree (end_date);


--
-- Name: idx_holidays_start_date; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_holidays_start_date ON public.holidays USING btree (start_date);


--
-- Name: idx_improvement_logs_improvement_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_improvement_logs_improvement_id ON public.improvement_logs USING btree (improvement_id);


--
-- Name: idx_improvements_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_improvements_deleted_at ON public.improvements USING btree (deleted_at);


--
-- Name: idx_improvements_owner_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_improvements_owner_id ON public.improvements USING btree (owner_id);


--
-- Name: idx_improvements_project_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_improvements_project_id ON public.improvements USING btree (project_id);


--
-- Name: idx_improvements_source_incident_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_improvements_source_incident_id ON public.improvements USING btree (source_incident_id);


--
-- Name: idx_improvements_status; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_improvements_status ON public.improvements USING btree (status);


--
-- Name: idx_incident_timelines_incident_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_incident_timelines_incident_id ON public.incident_timelines USING btree (incident_id);


--
-- Name: idx_incidents_category; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_incidents_category ON public.incidents USING btree (category);


--
-- Name: idx_incidents_owner_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_incidents_owner_id ON public.incidents USING btree (owner_id);


--
-- Name: idx_incidents_project_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_incidents_project_id ON public.incidents USING btree (project_id);


--
-- Name: idx_incidents_status; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_incidents_status ON public.incidents USING btree (status);


--
-- Name: idx_inspection_templates_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_inspection_templates_deleted_at ON public.inspection_templates USING btree (deleted_at);


--
-- Name: idx_inspection_templates_project_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_inspection_templates_project_id ON public.inspection_templates USING btree (project_id);


--
-- Name: idx_job_lock_expires_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_job_lock_expires_at ON public.job_lock USING btree (expires_at);


--
-- Name: idx_knowledge_articles_article_type; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_knowledge_articles_article_type ON public.knowledge_articles USING btree (article_type);


--
-- Name: idx_knowledge_articles_category; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_knowledge_articles_category ON public.knowledge_articles USING btree (category);


--
-- Name: idx_knowledge_articles_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_knowledge_articles_deleted_at ON public.knowledge_articles USING btree (deleted_at);


--
-- Name: idx_knowledge_articles_project_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_knowledge_articles_project_id ON public.knowledge_articles USING btree (project_id);


--
-- Name: idx_knowledge_articles_status; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_knowledge_articles_status ON public.knowledge_articles USING btree (status);


--
-- Name: idx_knowledge_articles_template_item_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_knowledge_articles_template_item_id ON public.knowledge_articles USING btree (template_item_id);


--
-- Name: idx_kp_iperiod_stats_user_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_kp_iperiod_stats_user_id ON public.kp_iperiod_stats USING btree (user_id);


--
-- Name: idx_leave_backups_backup_user_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_leave_backups_backup_user_id ON public.leave_backups USING btree (backup_user_id);


--
-- Name: idx_leave_backups_leave_date; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_leave_backups_leave_date ON public.leave_backups USING btree (leave_date);


--
-- Name: idx_leave_requests_end_date; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_leave_requests_end_date ON public.leave_requests USING btree (end_date);


--
-- Name: idx_leave_requests_start_date; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_leave_requests_start_date ON public.leave_requests USING btree (start_date);


--
-- Name: idx_leave_requests_status; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_leave_requests_status ON public.leave_requests USING btree (status);


--
-- Name: idx_leave_requests_user_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_leave_requests_user_id ON public.leave_requests USING btree (user_id);


--
-- Name: idx_projects_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_projects_deleted_at ON public.projects USING btree (deleted_at);


--
-- Name: idx_projects_owner_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_projects_owner_id ON public.projects USING btree (owner_id);


--
-- Name: idx_projects_status; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_projects_status ON public.projects USING btree (status);


--
-- Name: idx_schedule_entries_entry_date; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_schedule_entries_entry_date ON public.schedule_entries USING btree (entry_date);


--
-- Name: idx_schedule_entries_status; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_schedule_entries_status ON public.schedule_entries USING btree (status);


--
-- Name: idx_schedule_entries_user_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_schedule_entries_user_id ON public.schedule_entries USING btree (user_id);


--
-- Name: idx_schedule_histories_biz_type; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_schedule_histories_biz_type ON public.schedule_histories USING btree (biz_type);


--
-- Name: idx_schedule_histories_target_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_schedule_histories_target_id ON public.schedule_histories USING btree (target_id);


--
-- Name: idx_schedule_plans_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_schedule_plans_deleted_at ON public.schedule_plans USING btree (deleted_at);


--
-- Name: idx_schedule_plans_user_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_schedule_plans_user_id ON public.schedule_plans USING btree (user_id);


--
-- Name: idx_shifts_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_shifts_deleted_at ON public.shifts USING btree (deleted_at);


--
-- Name: idx_stat_dirty_ranges_start_date; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_stat_dirty_ranges_start_date ON public.stat_dirty_ranges USING btree (start_date);


--
-- Name: idx_sys_session_user_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_sys_session_user_id ON public.sys_session USING btree (user_id);


--
-- Name: idx_sys_user_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_sys_user_deleted_at ON public.sys_user USING btree (deleted_at);


--
-- Name: idx_sys_user_status; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_sys_user_status ON public.sys_user USING btree (status);


--
-- Name: idx_sys_user_team_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_sys_user_team_id ON public.sys_user USING btree (team_id);


--
-- Name: idx_task_handovers_task_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_task_handovers_task_id ON public.task_handovers USING btree (task_id);


--
-- Name: idx_task_items_incident_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_task_items_incident_id ON public.task_items USING btree (incident_id);


--
-- Name: idx_task_items_task_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_task_items_task_id ON public.task_items USING btree (task_id);


--
-- Name: idx_tasks_assignee_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_tasks_assignee_id ON public.tasks USING btree (assignee_id);


--
-- Name: idx_tasks_project_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_tasks_project_id ON public.tasks USING btree (project_id);


--
-- Name: idx_tasks_status; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_tasks_status ON public.tasks USING btree (status);


--
-- Name: idx_tasks_task_date; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_tasks_task_date ON public.tasks USING btree (task_date);


--
-- Name: idx_tasks_template_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_tasks_template_id ON public.tasks USING btree (template_id);


--
-- Name: idx_teams_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_teams_deleted_at ON public.teams USING btree (deleted_at);


--
-- Name: idx_webhook_logs_result; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_webhook_logs_result ON public.webhook_logs USING btree (result);


--
-- Name: idx_webhook_tokens_token_hash; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_webhook_tokens_token_hash ON public.webhook_tokens USING btree (token_hash);


--
-- Name: uk_dict_item; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_dict_item ON public.dict_items USING btree (dict_type, code);


--
-- Name: uk_handover_no; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_handover_no ON public.handovers USING btree (handover_no);


--
-- Name: uk_improvement_no; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_improvement_no ON public.improvements USING btree (improvement_no);


--
-- Name: uk_incident_dedupe; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_incident_dedupe ON public.incidents USING btree (dedupe_key);


--
-- Name: uk_incident_no; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_incident_no ON public.incidents USING btree (incident_no);


--
-- Name: uk_job_run; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_job_run ON public.job_runs USING btree (job_type, biz_date);


--
-- Name: uk_knowledge_draft; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_knowledge_draft ON public.knowledge_drafts USING btree (article_id, author_id);


--
-- Name: uk_knowledge_version; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_knowledge_version ON public.knowledge_versions USING btree (article_id, version_no);


--
-- Name: uk_kpi_period; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_kpi_period ON public.kp_iperiod_stats USING btree (period_type, period, project_id, user_id);


--
-- Name: uk_leave_backup; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_leave_backup ON public.leave_backups USING btree (leave_id, leave_date, shift_id);


--
-- Name: uk_project_code; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_project_code ON public.projects USING btree (code);


--
-- Name: uk_project_env; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_project_env ON public.project_envs USING btree (project_id, env_code);


--
-- Name: uk_project_member; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_project_member ON public.project_members USING btree (project_id, user_id);


--
-- Name: uk_report_daily; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_report_daily ON public.report_daily_stats USING btree (stat_date, dim_type, dim_id);


--
-- Name: uk_schedule_entry; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_schedule_entry ON public.schedule_entries USING btree (entry_date, planned_user_id, shift_id);


--
-- Name: uk_seq; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_seq ON public.seq_counters USING btree (biz_type, period);


--
-- Name: uk_session_jti; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_session_jti ON public.sys_session USING btree (jti);


--
-- Name: uk_shift_name; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_shift_name ON public.shifts USING btree (name);


--
-- Name: uk_sla_level; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_sla_level ON public.sla_policies USING btree (level);


--
-- Name: uk_task_dedupe; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_task_dedupe ON public.tasks USING btree (dedupe_key);


--
-- Name: uk_task_item_sort; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_task_item_sort ON public.task_items USING btree (task_id, sort_no);


--
-- Name: uk_task_no; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_task_no ON public.tasks USING btree (task_no);


--
-- Name: uk_team_name; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_team_name ON public.teams USING btree (name);


--
-- Name: uk_tpl_item_sort; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_tpl_item_sort ON public.template_items USING btree (template_id, sort_no);


--
-- Name: uk_user_email; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_user_email ON public.sys_user USING btree (email);


--
-- Name: uk_user_emp_no; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_user_emp_no ON public.sys_user USING btree (emp_no);


--
-- Name: uk_user_pref; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_user_pref ON public.user_preferences USING btree (user_id, page_key);


--
-- Name: uk_webhook_project_env; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uk_webhook_project_env ON public.webhook_tokens USING btree (project_id, env_code);


--
-- PostgreSQL database dump complete
--






-- ===== 索引设计（按界面实际查询：等值列在前、排序列在后，计数类做覆盖） =====
-- 先移除被复合索引取代的单列冗余索引

-- 任务：列表按 task_date/task_time 倒序分页（等值前缀 + 排序后缀，免 filesort）
CREATE INDEX idx_tasks_date_time ON tasks (task_date, task_time);
CREATE INDEX idx_tasks_status_date_time ON tasks (status, task_date, task_time);
CREATE INDEX idx_tasks_project_date_time ON tasks (project_id, task_date, task_time);
CREATE INDEX idx_tasks_assignee_date_time ON tasks (assignee_id, task_date, task_time);
-- 任务：工作台「我的未完成任务」计数，覆盖索引
CREATE INDEX idx_tasks_assignee_status ON tasks (assignee_id, status);
-- 任务：任务统计按项目+状态分组，覆盖索引
CREATE INDEX idx_tasks_project_status ON tasks (project_id, status);
-- 任务：报表按原始责任人 + 日期，覆盖索引
CREATE INDEX idx_tasks_origin_assignee_date ON tasks (origin_assignee_id, task_date);

-- 故障：近 30 天归因分组，覆盖索引
CREATE INDEX idx_incidents_created_attribution ON incidents (created_at, attribution);
-- 故障：列表状态筛选 + id 倒序分页，免 filesort
CREATE INDEX idx_incidents_status_id ON incidents (status, id);
-- 故障：状态 + 日期区间
CREATE INDEX idx_incidents_status_created ON incidents (status, created_at);
CREATE INDEX idx_incidents_project_status_created ON incidents (project_id, status, created_at);
CREATE INDEX idx_incidents_project_created ON incidents (project_id, created_at);
CREATE INDEX idx_incidents_owner_created ON incidents (owner_id, created_at);
CREATE INDEX idx_incidents_category_created ON incidents (category, created_at);
-- 故障：我的故障（owner_id 或 reporter_id 走索引合并）
CREATE INDEX idx_incidents_reporter_id ON incidents (reporter_id);

-- 改进：待审批计数（含软删条件），覆盖索引
CREATE INDEX idx_improvements_status_deleted ON improvements (status, deleted_at);
CREATE INDEX idx_improvements_status_id ON improvements (status, id);
CREATE INDEX idx_improvements_submitted_at ON improvements (submitted_at);
CREATE INDEX idx_improvements_project_submitted ON improvements (project_id, submitted_at);
CREATE INDEX idx_improvements_submitter_submitted ON improvements (submitted_by, submitted_at);
CREATE INDEX idx_improvements_source_task_id ON improvements (source_task_id);

-- 请假：状态 + 日期区间
CREATE INDEX idx_leave_requests_status_range ON leave_requests (status, start_date, end_date);

-- 报表：趋势按 dim_type + dim_id + 日期
CREATE INDEX idx_report_daily_dim_date ON report_daily_stats (dim_type, dim_id, stat_date);

-- 审计：日期区间 / 对象类型 / 动作前缀
CREATE INDEX idx_audit_log_created_at ON audit_log (created_at);
CREATE INDEX idx_audit_log_object_created ON audit_log (object_type, created_at);
CREATE INDEX idx_audit_log_action_created ON audit_log (action, created_at);

-- 脏区间扫描
CREATE INDEX idx_stat_dirty_ranges_processed_at ON stat_dirty_ranges (processed_at);

-- 排班：个人按日期区间
CREATE INDEX idx_schedule_entries_user_date ON schedule_entries (user_id, entry_date);

-- ===== 原 V2 增量内容 =====
-- 1) 排班计划改为多人：新增 user_ids（JSON 数组），回填后删除 user_id。
ALTER TABLE public.schedule_plans ADD COLUMN user_ids text NOT NULL DEFAULT '[]';
UPDATE public.schedule_plans SET user_ids = '[' || user_id || ']' WHERE user_id IS NOT NULL;
DROP INDEX IF EXISTS public.idx_schedule_plans_user_id;
ALTER TABLE public.schedule_plans DROP COLUMN user_id;

-- 2) 项目环境与成员改为 JSON 字段，并移除关联表。
ALTER TABLE public.projects ADD COLUMN env_codes text NOT NULL DEFAULT '[]';
ALTER TABLE public.projects ADD COLUMN member_ids text NOT NULL DEFAULT '[]';
UPDATE public.projects p SET
  env_codes = COALESCE((SELECT json_agg(e.env_code ORDER BY e.sort_no)::text
    FROM public.project_envs e WHERE e.project_id = p.id), '[]'),
  member_ids = COALESCE((SELECT json_agg(m.user_id ORDER BY m.user_id)::text
    FROM public.project_members m WHERE m.project_id = p.id), '[]');
DROP TABLE public.project_envs;
DROP TABLE public.project_members;

-- 3) 认证为无状态 JWT，移除未使用的会话表。
DROP TABLE IF EXISTS public.sys_session;

-- ===== 原 V3 增量内容 =====
CREATE TABLE public.job_run_attempts (
  id bigserial PRIMARY KEY,
  job_type character varying(32) NOT NULL,
  biz_date character varying(10) NOT NULL,
  attempt bigint NOT NULL,
  status character varying(16) NOT NULL,
  affected_rows bigint NOT NULL DEFAULT 0,
  started_at timestamp with time zone,
  finished_at timestamp with time zone,
  error_msg character varying(1000),
  error_stack character varying(8000),
  created_at timestamp with time zone
);
CREATE INDEX idx_job_attempt ON public.job_run_attempts (job_type, biz_date, attempt);

INSERT INTO public.job_run_attempts
  (job_type, biz_date, attempt, status, affected_rows, started_at, finished_at, error_msg, error_stack, created_at)
SELECT job_type, biz_date, attempt, status, affected_rows, started_at, finished_at,
  error_msg, error_stack, COALESCE(updated_at, created_at, now())
FROM public.job_runs;

-- ===== 原 V4 增量内容 =====
DROP INDEX IF EXISTS public.uk_job_run;
CREATE INDEX idx_job_run_type_date ON public.job_runs (job_type, biz_date);

ALTER TABLE public.job_run_attempts ADD COLUMN run_id bigint;
UPDATE public.job_run_attempts a
SET run_id = j.id
FROM public.job_runs j
WHERE j.job_type = a.job_type AND j.biz_date = a.biz_date;
CREATE INDEX idx_job_attempt_run ON public.job_run_attempts (run_id);

-- ===== 原 V5 增量内容 =====
-- 排班计划：节假日与周末跳过拆分为两个独立开关
ALTER TABLE public.schedule_plans ADD COLUMN skip_weekend boolean;

-- 回填：原“节假日（含周末）跳过”的计划周末也跳过，其余不跳过；并收紧为 NOT NULL
UPDATE public.schedule_plans
SET skip_weekend = (skip_holiday IS TRUE)
WHERE skip_weekend IS NULL;
ALTER TABLE public.schedule_plans ALTER COLUMN skip_weekend SET DEFAULT false;
ALTER TABLE public.schedule_plans ALTER COLUMN skip_weekend SET NOT NULL;

-- ===== 原 V6 增量内容 =====
-- 故障单：新增标签（JSON 数组文本），用于召回同标签知识
ALTER TABLE public.incidents ADD COLUMN tags text;

-- ===== 原 V7 增量内容 =====
-- 故障单责任人追踪：owner_ids 记录全部责任人（JSON 数组），owner_manual 标记手工指定/转派后不再自动跟随排班
ALTER TABLE public.incidents ADD COLUMN owner_ids text NOT NULL DEFAULT '';
ALTER TABLE public.incidents ADD COLUMN owner_manual boolean NOT NULL DEFAULT false;

-- 存量故障保持原责任人，且不参与自动跟随
UPDATE public.incidents SET owner_ids = json_build_array(owner_id)::text, owner_manual = true WHERE owner_id > 0;

-- ===== 原 V8 增量内容 =====
-- owner_ids 增加表达式 GIN 索引，使责任人成员匹配（jsonb @>）可走索引
CREATE INDEX idx_incidents_owner_ids_gin ON public.incidents USING gin ((owner_ids::jsonb));

-- ===== 签到表 =====
-- 当日签到表，实到出勤以签到记录为准（多人当班共担口径）
CREATE TABLE IF NOT EXISTS public.duty_checkins (
  id BIGSERIAL PRIMARY KEY,
  checkin_date VARCHAR(10) NOT NULL,
  user_id BIGINT NOT NULL,
  shift_id BIGINT NOT NULL,
  source VARCHAR(16) NOT NULL DEFAULT 'auto',
  checked_at TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_checkin ON public.duty_checkins (checkin_date, user_id, shift_id);
CREATE INDEX IF NOT EXISTS idx_checkin_user_date ON public.duty_checkins (user_id, checkin_date);

-- ===== 基础数据（原程序启动 Seed 迁移至此） =====
-- 管理员初始账号 admin / admin123（bcrypt），首次登录后请立即修改
INSERT INTO public.teams (id, name, description, created_at, updated_at) VALUES
  (1, '平台组', '数据平台与中间件', '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08');

INSERT INTO public.shifts (id, name, start_time, end_time, color, created_at, updated_at) VALUES
  (1, '白班', '08:00', '16:00', '#2f6fed', '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  (2, '中班', '16:00', '00:00', '#e08a1e', '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  (3, '夜班', '00:00', '08:00', '#6b4fd8', '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08');

INSERT INTO public.sys_user (id, emp_no, name, email, phone, role, team_id, password_hash, status, created_at, updated_at, login_fail_cnt, version) VALUES
  (1, 'admin', '管理员', 'admin@ops.local', '00000000000', 'admin', 1, '$2a$10$ch1aa7Ht.NTXRB4RvPl0zO8uiVbzbEBVeGUnVRugtrcBVNA6TTGli', 'active', '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08', 0, 0);

INSERT INTO public.dict_items (dict_type, code, name, extra, sort_no, enabled, created_at, updated_at) VALUES
  ('incident_category', 'cache', '缓存', '', 1, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('incident_category', 'database', '数据库', '', 2, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('incident_category', 'network', '网络', '', 3, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('incident_category', 'host', '主机', '', 4, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('incident_category', 'idc', '机房', '', 5, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('incident_category', 'capacity', '容量', '', 6, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('incident_category', 'security', '安全', '', 7, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('incident_category', 'app', '应用', '', 8, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('incident_category', 'other', '其他', '', 9, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('attribution', 'ops_config', '运维配置问题', '{"ops_responsible":true}', 1, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('attribution', 'ops_change', '运维变更问题', '{"ops_responsible":true}', 2, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('attribution', 'ops_monitor', '监控告警缺失', '{"ops_responsible":true}', 3, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('attribution', 'dev_bug', '研发缺陷', '{"ops_responsible":false}', 4, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('attribution', 'vendor', '第三方厂商', '{"ops_responsible":false}', 5, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('attribution', 'force_majeure', '不可抗力', '{"ops_responsible":false}', 6, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('environment', 'prod', '生产', '', 1, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('environment', 'staging', '预发', '', 2, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('environment', 'test', '测试', '', 3, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('environment', 'dr', '灾备', '', 4, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('level', 'P1', 'P1 紧急', '', 1, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('level', 'P2', 'P2 严重', '', 2, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('level', 'P3', 'P3 一般', '', 3, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('level', 'P4', 'P4 轻微', '', 4, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08');

INSERT INTO public.sla_policies (level, response_minutes, resolve_minutes, enabled, created_at, updated_at) VALUES
  ('P1', 15, 120, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('P2', 30, 240, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('P3', 60, 480, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08'),
  ('P4', 120, 1440, true, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08');

INSERT INTO public.kpi_weights (id, task_rate, miss_rate, response_rate, improvement_rate, attendance_rate, created_at, updated_at) VALUES
  (1, 30, 20, 20, 15, 15, '2026-01-01 00:00:00+08', '2026-01-01 00:00:00+08');

-- 校准自增序列（显式插入 id 后需要前移序列起点）
SELECT setval(pg_get_serial_sequence('public.teams', 'id'), (SELECT MAX(id) FROM public.teams));
SELECT setval(pg_get_serial_sequence('public.shifts', 'id'), (SELECT MAX(id) FROM public.shifts));
SELECT setval(pg_get_serial_sequence('public.sys_user', 'id'), (SELECT MAX(id) FROM public.sys_user));
SELECT setval(pg_get_serial_sequence('public.dict_items', 'id'), (SELECT MAX(id) FROM public.dict_items));
SELECT setval(pg_get_serial_sequence('public.sla_policies', 'id'), (SELECT MAX(id) FROM public.sla_policies));
SELECT setval(pg_get_serial_sequence('public.kpi_weights', 'id'), (SELECT MAX(id) FROM public.kpi_weights));

-- 记录迁移版本（执行器检测到本行后不再重复写入）
INSERT INTO schema_migrations (version, name, applied_at) VALUES (1, 'V1__init.sql', NOW()) ON CONFLICT DO NOTHING;
