package handler

import (
	"github.com/gin-gonic/gin"

	"ops-server/internal/dto"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/response"
)

type loginReq struct {
	Account  string `json:"account"`
	Password string `json:"password"`
}

func (h *Handler) Login(c *gin.Context) {
	var req loginReq
	if !h.bind(c, &req) {
		return
	}
	res, err := h.S.Auth.Login(req.Account, req.Password, c.ClientIP(), c.GetHeader("User-Agent"))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) Logout(c *gin.Context) {
	p := h.user(c)
	if err := h.S.Auth.Logout(p.UserID, p.JTI); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) Me(c *gin.Context) {
	res, err := h.S.Auth.CurrentUser(h.user(c))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	var req struct {
		Name  string `json:"name"`
		Email string `json:"email"`
		Phone string `json:"phone"`
	}
	if !h.bind(c, &req) {
		return
	}
	if err := h.S.Auth.UpdateProfile(h.user(c), dto.ProfileInput{Name: req.Name, Email: req.Email, Phone: req.Phone}); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) ChangePassword(c *gin.Context) {
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
		Confirm     string `json:"confirm_password"`
	}
	if !h.bind(c, &req) {
		return
	}
	if err := h.S.Auth.ChangePassword(h.user(c), req.OldPassword, req.NewPassword, req.Confirm); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) Overview(c *gin.Context) {
	p := h.user(c)
	// 融合角标计数与顶栏当班/签到状态，前端 60s 轮询一次即同时刷新两者
	response.OK(c, gin.H{
		"metrics": h.Q.Overview(p),
		"shifts":  h.Q.TodayCheckin(p.UserID, dateutil.Today()),
	})
}

func (h *Handler) Dashboard(c *gin.Context) {
	res, err := h.S.Analytics.Dashboard(h.user(c))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}
