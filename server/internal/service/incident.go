package service

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/domain/state"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/principal"
	"ops-server/internal/query"
	"ops-server/internal/repository"
)

type IncidentService struct {
	base
	Projects *ProjectService
}

func NewIncidentService(repo *repository.Repository) *IncidentService {
	return &IncidentService{base: base{repo: repo}}
}

// tagsJSON 把标签列表编码为 JSON 数组文本，空列表存空串。
func tagsJSON(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	b, err := json.Marshal(tags)
	if err != nil {
		return ""
	}
	return string(b)
}

// idsJSON 把责任人 ID 列表编码为 JSON 字符串数组文本（如 ["2","5"]）。
// owner_ids 列为 JSON 类型且 NOT NULL，空集合必须写 [] 而不能写空串。
func idsJSON(ids []uint64) string {
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		if id > 0 {
			parts = append(parts, strconv.FormatUint(id, 10))
		}
	}
	b, err := json.Marshal(parts)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// sameIDs 按顺序比较存量责任人列表与新列表是否一致。
// owner_ids 为 JSON 类型列，读回的是数据库规范化文本（MySQL 8 / JSONB 会在逗号后加空格），
// 与 idsJSON 生成的紧凑文本做字符串比较永远不等，会导致每轮刷新误判“有变化”并刷屏时间线，
// 因此必须解析成 ID 后按序比较（顺序含主责任人语义，不能改用集合比较）。
func sameIDs(raw string, ids []uint64) bool {
	parsed := parseIDsJSON(raw)
	if len(parsed) != len(ids) {
		return false
	}
	for i := range parsed {
		if parsed[i] != ids[i] {
			return false
		}
	}
	return true
}

// parseIDsJSON 解析 JSON 数组形式的用户 ID 列表，兼容历史数字数组与新的字符串数组。
func parseIDsJSON(raw string) []uint64 {
	if raw == "" {
		return nil
	}
	var items []interface{}
	if json.Unmarshal([]byte(raw), &items) != nil {
		return nil
	}
	out := make([]uint64, 0, len(items))
	for _, it := range items {
		switch v := it.(type) {
		case float64:
			out = append(out, uint64(v))
		case string:
			if n, err := strconv.ParseUint(v, 10, 64); err == nil {
				out = append(out, n)
			}
		}
	}
	return out
}

// 对外类型统一由 dto 定义，业务层只保留别名，避免页面模型散落。
type (
	IncidentRow         = dto.IncidentRow
	IncidentQuery       = dto.IncidentQuery
	IncidentStats       = dto.IncidentStats
	IncidentTimelineRow = dto.IncidentTimelineRow
	IncidentDetail      = dto.IncidentDetail
	IncidentInput       = dto.IncidentInput
	TaskIncidentInput   = dto.TaskIncidentInput
	NoteInput           = dto.NoteInput
	CloseInput          = dto.CloseInput
)

// 分析聚合仍在 service 内直接拼接故障 JOIN，这里复用 query 定义，避免 SQL 文本散落到业务层。
const incidentJoinSelect = query.IncidentJoinSelect

var incidentJoinTables = query.IncidentJoinTables

type incidentJoined = query.IncidentJoined

func mapIncidentJoined(items []query.IncidentJoined) []IncidentRow {
	return query.MapIncidentJoined(items)
}

func derefID(v *uint64) uint64 {
	if v == nil {
		return 0
	}
	return *v
}

func (s *IncidentService) List(q IncidentQuery) []IncidentRow {
	rows, _ := query.New(s.repo).ListIncidents(principal.Principal{}, q)
	return rows
}

// decorate 为已有故障实体补齐展示字段，供分析聚合复用。
func (s *IncidentService) decorate(items []entity.Incident) []IncidentRow {
	return query.New(s.repo).DecorateIncidents(items)
}

func (s *IncidentService) attributionInfo(code string) (string, bool) {
	if code == "" {
		return "", false
	}
	d, ok := s.repo.DictItems("attribution")[code]
	if !ok {
		return code, false
	}
	if d.Extra != "" {
		var extra struct {
			OpsResponsible bool `json:"ops_responsible"`
		}
		if json.Unmarshal([]byte(d.Extra), &extra) == nil {
			return d.Name, extra.OpsResponsible
		}
	}
	return d.Name, false
}

func validLevel(l string) bool {
	switch l {
	case "P1", "P2", "P3", "P4":
		return true
	}
	return false
}

func (s *IncidentService) slaSnapshot(level string) *int {
	v, err := s.repo.IncidentSLAResponseMinutes(level)
	if err != nil {
		return nil
	}
	return v
}

func (s *IncidentService) Create(p principal.Principal, in IncidentInput) (uint64, error) {
	if strings.TrimSpace(in.Title) == "" {
		return 0, apperr.BadRequest("故障标题不能为空")
	}
	if !validLevel(in.Level) {
		return 0, apperr.BadRequest("故障等级不合法")
	}
	category := in.Category
	if category == "" {
		category = "other"
	}
	if in.Description == "" {
		in.Description = in.Title
	}
	projID := parseID(in.ProjectID)
	// 项目结项后仍允许登记故障，但禁止新增任务/改进/知识（Q08）。
	// 责任人：显式指定则按手工指定处理；否则自动指派为当前当班人/顶班人（可能多人）。
	var owners []uint64
	ownerManual := false
	if o := parseID(in.OwnerID); o > 0 {
		owners, ownerManual = []uint64{o}, true
	} else {
		owners = s.dutyOwnerIDs()
		if len(owners) == 0 {
			owners = []uint64{p.UserID}
		}
	}
	owner := owners[0]
	var projectArg *uint64
	if projID > 0 {
		projectArg = &projID
	}
	var id uint64
	err := s.tx(context.Background(), func(tx *sqlx.Tx) error {
		no, err := nextNo(tx, "incident", time.Now().Format("20060102"), "INC", 2)
		if err != nil {
			return err
		}
		now := time.Now()
		id, err = s.repo.InsertIncidentTx(tx, repository.IncidentCreate{
			No: no, Title: in.Title, Level: in.Level, Category: category, Scope: in.Scope,
			Tags: tagsJSON(in.Tags), Description: in.Description, ProjectID: projectArg, EnvCode: in.EnvCode,
			ReporterID: p.UserID, OwnerID: owner, OwnerIDs: idsJSON(owners), OwnerManual: ownerManual,
			Source:             "manual",
			SLAResponseMinutes: s.slaSnapshot(in.Level), CreatedBy: p.UserID, At: now,
		})
		if err != nil {
			return err
		}
		if err := s.repo.AddIncidentTimelineTx(tx, repository.IncidentTimelineEntry{
			IncidentID: id, EventType: "create", Content: "登记故障：" + in.Title,
			ToStatus: "open", ActorID: &p.UserID, ActorName: p.Name, At: now,
		}); err != nil {
			return err
		}
		return s.auditTx(tx, p, "incident.create", "incident", uintToString(id), in)
	})
	return id, err
}

// CreateFromTask 将巡检异常检查项转故障单，并回填关联。
func (s *IncidentService) CreateFromTask(p principal.Principal, in TaskIncidentInput) (uint64, error) {
	task, err := s.repo.IncidentTask(in.TaskID)
	if err != nil {
		return 0, apperr.NotFound("任务不存在")
	}
	if task.AssigneeID != p.UserID && !p.IsManager() {
		return 0, apperr.Forbidden("只能处理本人负责的任务")
	}
	if task.Category == TaskCategoryOperation {
		return 0, apperr.Rule("操作类任务不支持转故障单")
	}
	item, err := s.repo.IncidentTaskItem(in.ItemID)
	if err != nil || item.TaskID != task.ID {
		return 0, apperr.NotFound("检查项不存在")
	}
	if !item.Done || !item.Abnormal {
		return 0, apperr.Rule("仅已标记异常的检查项可转故障单")
	}
	if item.IncidentID != nil {
		return 0, apperr.Conflict("该检查项已关联故障单")
	}
	if in.Title == "" {
		in.Title = item.Title + " 异常"
	}
	if in.Level == "" {
		in.Level = "P3"
	}
	if !validLevel(in.Level) {
		return 0, apperr.BadRequest("故障等级不合法")
	}
	if in.Category == "" {
		in.Category = "other"
	}
	if in.Description == "" {
		in.Description = item.Result
		if in.Description == "" {
			in.Description = in.Title
		}
	}
	var id uint64
	// 责任人自动指派为当前当班人/顶班人（可能多人）；无人当班时回退任务负责人。
	owners := s.dutyOwnerIDs()
	if len(owners) == 0 {
		owners = []uint64{task.AssigneeID}
	}
	err = s.tx(context.Background(), func(tx *sqlx.Tx) error {
		no, err := nextNo(tx, "incident", time.Now().Format("20060102"), "INC", 2)
		if err != nil {
			return err
		}
		now := time.Now()
		id, err = s.repo.InsertIncidentTx(tx, repository.IncidentCreate{
			No: no, Title: in.Title, Level: in.Level, Category: in.Category, Scope: in.Scope,
			Tags: tagsJSON(in.Tags), Description: in.Description, ProjectID: task.ProjectID, EnvCode: task.EnvCode,
			ReporterID: p.UserID, OwnerID: owners[0], OwnerIDs: idsJSON(owners), OwnerManual: false,
			Source:       "task",
			SourceTaskID: &task.ID, SourceItemID: &item.ID,
			SLAResponseMinutes: s.slaSnapshot(in.Level), CreatedBy: p.UserID, At: now,
		})
		if err != nil {
			return err
		}
		if err := s.repo.AttachIncidentToTaskItemTx(tx, item.ID, id, now); err != nil {
			return err
		}
		if err := s.repo.StartIncidentSourceTaskTx(tx, task.ID, now); err != nil {
			return err
		}
		if err := s.repo.AddIncidentTimelineTx(tx, repository.IncidentTimelineEntry{
			IncidentID: id, EventType: "create",
			Content:  "由巡检任务 " + task.TaskNo + " 检查项「" + item.Title + "」转入",
			ToStatus: "open", ActorID: &p.UserID, ActorName: p.Name, At: now,
		}); err != nil {
			return err
		}
		return s.auditTx(tx, p, "incident.from_task", "incident", uintToString(id), in)
	})
	return id, err
}

// canHandleIncident 仅责任人（含多责任人）或主管/管理员可跟进、关闭和转派；登记/只读不授予处置权。
func canHandleIncident(p principal.Principal, it entity.Incident) bool {
	if p.IsManager() || it.OwnerID == p.UserID {
		return true
	}
	for _, id := range parseIDsJSON(it.OwnerIDs) {
		if id == p.UserID {
			return true
		}
	}
	return false
}

func (s *IncidentService) AddNote(p principal.Principal, id uint64, in NoteInput) error {
	if strings.TrimSpace(in.Content) == "" {
		return apperr.BadRequest("跟进内容不能为空")
	}
	// 行锁内完成 读-校验-写：并发跟进/关闭时后到者基于最新状态校验，不会互相覆盖
	var firstRespDirty bool
	var created time.Time
	err := s.tx(context.Background(), func(tx *sqlx.Tx) error {
		it, err := s.repo.FindIncidentForUpdateTx(tx, id)
		if err != nil {
			return apperr.NotFound("故障单不存在")
		}
		if !canHandleIncident(p, it) {
			return apperr.Forbidden("只能跟进本人负责的故障")
		}
		created = it.CreatedAt
		to := in.Status
		if to == "" {
			to = it.Status
		}
		if to != it.Status {
			if err := state.Incident.Must(it.Status, to); err != nil {
				return apperr.Rule(err.Error())
			}
			if to == "closed" {
				return apperr.Rule("关闭故障请使用关闭操作并填写归因")
			}
		}
		now := time.Now()
		updates := map[string]interface{}{"status": to, "updated_by": p.UserID, "updated_at": now}
		if it.FirstResponseAt == nil {
			firstRespDirty = true
			updates["first_response_at"] = now
			minutes := int(now.Sub(it.CreatedAt).Minutes())
			updates["response_minutes"] = minutes
			if it.SLAResponseMinutes != nil {
				updates["response_ok"] = minutes <= *it.SLAResponseMinutes
			} else {
				updates["response_ok"] = true
			}
		}
		if err := s.repo.UpdateIncidentFieldsTx(tx, id, updates); err != nil {
			return err
		}
		if err := s.repo.AddIncidentTimelineTx(tx, repository.IncidentTimelineEntry{
			IncidentID: id, EventType: "note", Content: in.Content,
			FromStatus: it.Status, ToStatus: to, ActorID: &p.UserID, ActorName: p.Name, At: now,
		}); err != nil {
			return err
		}
		// 审计记录实际生效的目标状态：in.Status 为空表示保持当前状态，直接透传会得到空 status
		return s.auditTx(tx, p, "incident.note", "incident", uintToString(id), map[string]string{"content": in.Content, "status": to})
	})
	if err != nil {
		return err
	}
	if firstRespDirty {
		// 首次响应会写入响应时长与达标标记，需重算故障创建日的统计
		s.markStatDirty(created.Format(dateutil.DateLayout), created.Format(dateutil.DateLayout), "incident_response", "incident", id)
	}
	return nil
}

func (s *IncidentService) Close(p principal.Principal, id uint64, in CloseInput) error {
	if strings.TrimSpace(in.Reason) == "" || strings.TrimSpace(in.Actions) == "" || strings.TrimSpace(in.RootCause) == "" {
		return apperr.BadRequest("关闭故障需填写原因、处置措施与根因")
	}
	if in.Attribution == "" {
		return apperr.BadRequest("请选择归因结论")
	}
	dict, err := s.repo.IncidentDictItem("attribution", in.Attribution, true)
	if err != nil {
		return apperr.BadRequest("归因结论不在字典范围内")
	}
	// 行锁内完成 读-校验-写：并发关闭/跟进时后到者基于最新状态校验，杜绝重复关闭与状态覆盖
	var createdAt time.Time
	err = s.tx(context.Background(), func(tx *sqlx.Tx) error {
		it, err := s.repo.FindIncidentForUpdateTx(tx, id)
		if err != nil {
			return apperr.NotFound("故障单不存在")
		}
		if !canHandleIncident(p, it) {
			return apperr.Forbidden("只能关闭本人负责的故障")
		}
		createdAt = it.CreatedAt
		if it.Status == "closed" {
			return apperr.Conflict("故障单已被关闭，请刷新后重试")
		}
		if err := state.Incident.Must(it.Status, "closed"); err != nil {
			return apperr.Rule(err.Error())
		}
		now := time.Now()
		closeMin := int(now.Sub(it.CreatedAt).Minutes())
		respMinutes := it.ResponseMinutes
		respOK := it.ResponseOK
		if it.FirstResponseAt == nil {
			m := closeMin
			respMinutes = &m
			ok := true
			if it.SLAResponseMinutes != nil {
				ok = m <= *it.SLAResponseMinutes
			}
			respOK = &ok
		}
		if err := s.repo.CloseIncidentTx(tx, id, in.Reason, in.Actions, in.RootCause, in.Attribution,
			closeMin, respMinutes, respOK, now, p.UserID); err != nil {
			return err
		}
		if err := s.repo.AddIncidentTimelineTx(tx, repository.IncidentTimelineEntry{
			IncidentID: id, EventType: "close",
			Content:    "关闭故障，归因：" + dict.Name + "；原因：" + in.Reason,
			FromStatus: it.Status, ToStatus: "closed", ActorID: &p.UserID, ActorName: p.Name, At: now,
		}); err != nil {
			return err
		}
		return s.auditTx(tx, p, "incident.close", "incident", uintToString(id), in)
	})
	if err != nil {
		return err
	}
	_ = s.repo.InsertIncidentDirtyRange(createdAt.Format("2006-01-02"), time.Now().Format("2006-01-02"),
		"incident_close", "incident", &id)
	return nil
}

func (s *IncidentService) Reopen(p principal.Principal, id uint64, reason string) error {
	if !p.IsManager() {
		return apperr.Forbidden("仅主管或管理员可重开故障")
	}
	it, err := s.repo.FindIncident(id)
	if err != nil {
		return apperr.NotFound("故障单不存在")
	}
	if it.Status != "closed" {
		return apperr.Rule("仅已关闭的故障可重开")
	}
	if strings.TrimSpace(reason) == "" {
		return apperr.BadRequest("请填写重开原因")
	}
	now := time.Now()
	if err := s.repo.ReopenIncident(id, it.ReopenCount+1, now, p.UserID); err != nil {
		return err
	}
	if err := s.repo.AddIncidentTimeline(repository.IncidentTimelineEntry{
		IncidentID: id, EventType: "reopen", Content: reason,
		FromStatus: "closed", ToStatus: "processing", ActorID: &p.UserID, ActorName: p.Name, At: now,
	}); err != nil {
		return err
	}
	s.audit(p, "incident.reopen", "incident", uintToString(id), map[string]string{"reason": reason})
	return nil
}

func (s *IncidentService) ReviseAttribution(p principal.Principal, id uint64, attribution, reason string) error {
	if !p.IsManager() {
		return apperr.Forbidden("仅主管或管理员可修订归因")
	}
	it, err := s.repo.FindIncident(id)
	if err != nil {
		return apperr.NotFound("故障单不存在")
	}
	if it.Status != "closed" {
		return apperr.Rule("仅已关闭的故障可修订归因")
	}
	if strings.TrimSpace(reason) == "" {
		return apperr.BadRequest("请填写修订原因")
	}
	if _, err := s.repo.IncidentDictItem("attribution", attribution, false); err != nil {
		return apperr.BadRequest("归因结论不在字典范围内")
	}
	old := it.Attribution
	now := time.Now()
	if err := s.repo.UpdateIncidentFields(id, map[string]interface{}{
		"attribution": attribution, "updated_by": p.UserID, "updated_at": now,
	}); err != nil {
		return err
	}
	content := "归因修订：" + old + " → " + attribution + "；原因：" + reason
	_ = s.repo.AddIncidentTimeline(repository.IncidentTimelineEntry{
		IncidentID: id, EventType: "attribution", Content: content,
		ActorID: &p.UserID, ActorName: p.Name, At: now,
	})
	s.audit(p, "incident.attribution", "incident", uintToString(id), map[string]string{"from": old, "to": attribution, "reason": reason})
	created := it.CreatedAt.Format(dateutil.DateLayout)
	s.markStatDirty(created, created, "incident_attribution", "incident", id)
	return nil
}

func (s *IncidentService) Handover(p principal.Principal, id, to uint64, reason string) error {
	it, err := s.repo.FindIncident(id)
	if err != nil {
		return apperr.NotFound("故障单不存在")
	}
	// 多责任人（当班人/顶班人共同负责）时任一责任人均可转派
	if !canHandleIncident(p, it) {
		return apperr.Forbidden("只能转派本人负责的故障")
	}
	if it.Status == "closed" {
		return apperr.Rule("已关闭的故障不可转派")
	}
	if to == 0 || to == it.OwnerID {
		return apperr.BadRequest("处置人不能为空且不能是当前处置人")
	}
	u, err := s.repo.FindUserByID(to)
	if err != nil || u.Status != "active" {
		return apperr.BadRequest("处置人不存在或已停用")
	}
	from := it.OwnerID
	now := time.Now()
	if err := s.repo.HandoverIncident(id, to, idsJSON([]uint64{to}), now); err != nil {
		return err
	}
	fromName := ""
	if from > 0 {
		if fromUser, err := s.repo.FindUserByID(from); err == nil {
			fromName = fromUser.Name
		}
	}
	_ = s.repo.AddIncidentTimeline(repository.IncidentTimelineEntry{
		IncidentID: id, EventType: "handover",
		Content:  "处置转派：" + fromName + " → " + u.Name + "；原因：" + reason,
		FromName: fromName, ToName: u.Name, Reason: reason, ActorID: &p.UserID, ActorName: p.Name, At: now,
	})
	s.audit(p, "incident.handover", "incident", uintToString(id), map[string]interface{}{"from": from, "to": to, "reason": reason})
	// 处置人变化会影响人员维度的故障数与响应指标
	created := it.CreatedAt.Format(dateutil.DateLayout)
	s.markStatDirty(created, created, "incident_handover", "incident", id)
	return nil
}

// dutyOwnerIDs 计算当前的当班人/顶班人（按今日投影，去重，跳过无人顶班的空缺班次）。
func (s *IncidentService) dutyOwnerIDs() []uint64 {
	proj, err := query.New(s.repo).ProjectionFor(dateutil.Today())
	if err != nil {
		return nil
	}
	seen := map[uint64]bool{}
	var ids []uint64
	for _, pe := range proj {
		if pe.Status != "normal" || pe.UserID == 0 || seen[pe.UserID] {
			continue
		}
		seen[pe.UserID] = true
		ids = append(ids, pe.UserID)
	}
	return ids
}

// SyncOwnersByDuty 将未闭合且未手工指定的故障责任人同步为当前当班人/顶班人。
// 仅由排班计划变更、手工调班、请假审批与销假触发；手工指定或转派过的故障不在此列。
func (s *IncidentService) SyncOwnersByDuty(reason string) (int, error) {
	owners := s.dutyOwnerIDs()
	if len(owners) == 0 {
		return 0, nil
	}
	items, err := s.repo.AutoOwnerIncidents()
	if err != nil {
		return 0, err
	}
	newJSON := idsJSON(owners)
	changed := make([]entity.Incident, 0, len(items))
	for _, it := range items {
		if !sameIDs(it.OwnerIDs, owners) {
			changed = append(changed, it)
		}
	}
	if len(changed) == 0 {
		return 0, nil
	}
	// 时间线展示需要新旧责任人姓名，一次批量取回
	idSet := map[uint64]bool{}
	for _, o := range owners {
		idSet[o] = true
	}
	for _, it := range changed {
		for _, id := range parseIDsJSON(it.OwnerIDs) {
			idSet[id] = true
		}
	}
	ids := make([]uint64, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}
	briefs := s.repo.UserBriefs(ids...)
	nameOf := func(list []uint64) string {
		names := make([]string, 0, len(list))
		for _, id := range list {
			if b, ok := briefs[id]; ok && b.Name != "" {
				names = append(names, b.Name)
			}
		}
		if len(names) == 0 {
			return "—"
		}
		return strings.Join(names, "、")
	}
	now := time.Now()
	for _, it := range changed {
		if err := s.repo.UpdateIncidentFields(it.ID, map[string]interface{}{
			"owner_id": owners[0], "owner_ids": newJSON, "updated_at": now,
		}); err != nil {
			return len(changed), err
		}
		_ = s.repo.AddIncidentTimeline(repository.IncidentTimelineEntry{
			IncidentID: it.ID, EventType: "owner_sync",
			Content:   "责任人自动调整（" + reason + "）：" + nameOf(parseIDsJSON(it.OwnerIDs)) + " → " + nameOf(owners),
			ActorName: "系统", At: now,
		})
	}
	s.audit(principal.Principal{Name: "系统"}, "incident.owner_sync", "incident", reason,
		map[string]int{"changed": len(changed)})
	return len(changed), nil
}
