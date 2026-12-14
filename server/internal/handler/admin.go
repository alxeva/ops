package handler

import (
	"github.com/gin-gonic/gin"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/response"
)

// MetaOptions 返回各页面共用的基础选项数据。
func (h *Handler) MetaOptions(c *gin.Context) {
	response.OK(c, gin.H{
		"users":    h.Q.ListUsers("", "", "active", 0),
		"teams":    h.Q.ListTeams(),
		"shifts":   h.Q.ListShifts(),
		"dicts":    h.Q.ListDicts("", false),
		"types":    h.Q.DictTypes(),
		"projects": h.Q.ListProjectBrief(),
	})
}

// ---------- 人员 ----------

func (h *Handler) ListUsers(c *gin.Context) {
	response.OK(c, h.Q.ListUsers(c.Query("keyword"), c.Query("role"), c.Query("status"), queryID(c, "team_id")))
}

func (h *Handler) CreateUser(c *gin.Context) {
	var in dto.UserInput
	if !h.bind(c, &in) {
		return
	}
	row, err := h.S.Org.CreateUser(h.user(c), in)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, row)
}

func (h *Handler) UpdateUser(c *gin.Context) {
	var in dto.UserInput
	if !h.bind(c, &in) {
		return
	}
	if err := h.S.Org.UpdateUser(h.user(c), pathID(c, "id"), in); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) UserStatus(c *gin.Context) {
	var req struct {
		Status string `json:"status"`
	}
	if !h.bind(c, &req) {
		return
	}
	if err := h.S.Org.SetUserStatus(h.user(c), pathID(c, "id"), req.Status); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) ResetUserPassword(c *gin.Context) {
	var req struct {
		Password string `json:"password"`
		Confirm  string `json:"confirm"`
	}
	// 兼容旧调用：空请求体表示恢复默认密码；显式传入时必须二次确认。
	_ = c.ShouldBindJSON(&req)
	if err := h.S.Org.ResetPassword(h.user(c), pathID(c, "id"), req.Password, req.Confirm); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// ---------- 班组 / 班次 / 字典 ----------

func (h *Handler) ListTeams(c *gin.Context) { response.OK(c, h.Q.ListTeams()) }

func (h *Handler) SaveTeam(c *gin.Context) {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if !h.bind(c, &req) {
		return
	}
	if err := h.S.Org.SaveTeam(h.user(c), pathID(c, "id"), req.Name, req.Description); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) DeleteTeam(c *gin.Context) {
	if err := h.S.Org.DeleteTeam(h.user(c), pathID(c, "id")); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) ListShifts(c *gin.Context) { response.OK(c, h.Q.ListShifts()) }

func (h *Handler) SaveShift(c *gin.Context) {
	var in dto.ShiftInput
	if !h.bind(c, &in) {
		return
	}
	if id := pathID(c, "id"); id > 0 {
		in.ID = id
	}
	if err := h.S.Org.SaveShift(h.user(c), in); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) DeleteShift(c *gin.Context) {
	if err := h.S.Org.DeleteShift(h.user(c), pathID(c, "id")); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) ListDicts(c *gin.Context) {
	response.OK(c, gin.H{
		"types": h.Q.DictTypes(),
		"items": h.Q.ListDicts(c.Query("type"), true),
	})
}

func (h *Handler) SaveDict(c *gin.Context) {
	var in dto.DictInput
	if !h.bind(c, &in) {
		return
	}
	if id := pathID(c, "id"); id > 0 {
		in.ID = id
	}
	if err := h.S.Org.SaveDict(h.user(c), in); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) DeleteDict(c *gin.Context) {
	if err := h.S.Org.DeleteDict(h.user(c), pathID(c, "id")); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// ---------- SLA / KPI 权重 ----------

func (h *Handler) ListSLA(c *gin.Context) { response.OK(c, h.Q.ListSLA()) }

func (h *Handler) UpdateSLA(c *gin.Context) {
	var items []entity.SLAPolicy
	if !h.bind(c, &items) {
		return
	}
	if err := h.S.Org.UpdateSLA(h.user(c), items); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) GetWeights(c *gin.Context) {
	w, err := h.Q.GetKPIWeight()
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, w)
}

func (h *Handler) UpdateWeights(c *gin.Context) {
	var in entity.KPIWeight
	if !h.bind(c, &in) {
		return
	}
	if err := h.S.Org.UpdateWeights(h.user(c), in); err != nil {
		fail(c, err)
		return
	}
	// 权重变更后立即失效页面缓存，历史周期按权重差异自动重算
	h.S.Analytics.InvalidateKPICache()
	response.OK(c, gin.H{"ok": true})
}

// ---------- 人员交接 ----------

func (h *Handler) PreviewHandover(c *gin.Context) {
	var scopes []string
	for _, s := range c.QueryArray("scope") {
		scopes = append(scopes, s)
	}
	if len(scopes) == 0 {
		scopes = c.QueryArray("scopes")
	}
	res, err := h.S.Handover.Preview(queryID(c, "staff_id"), scopes)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) ListHandovers(c *gin.Context) {
	response.OK(c, h.Q.ListHandovers())
}

func (h *Handler) ExecuteHandover(c *gin.Context) {
	var in dto.HandoverInput
	if !h.bind(c, &in) {
		return
	}
	row, err := h.S.Handover.Execute(h.user(c), in)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, row)
}
