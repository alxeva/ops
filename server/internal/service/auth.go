package service

import (
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/auth"
	"ops-server/internal/pkg/dbx"
	"ops-server/internal/pkg/principal"
	"ops-server/internal/repository"
)

type AuthService struct {
	base
	jwt *auth.Manager
}

func NewAuthService(repo *repository.Repository, jwt *auth.Manager) *AuthService {
	return &AuthService{base: base{repo: repo}, jwt: jwt}
}

// 对外类型统一由 dto 定义，业务层只保留别名，避免页面模型散落。
type (
	LoginResult  = dto.LoginResult
	MeResult     = dto.MeResult
	MeUser       = dto.MeUser
	ProfileInput = dto.ProfileInput
)

func (s *AuthService) Login(account, password, ip, ua string) (*LoginResult, error) {
	account = strings.TrimSpace(account)
	if account == "" || password == "" {
		return nil, apperr.Unauthorized("账号或密码不正确")
	}
	user, teamName, err := s.repo.FindUserByAccount(account)
	if err != nil || user.Status != "active" {
		return nil, apperr.Unauthorized("账号或密码不正确")
	}
	now := time.Now()
	if user.LockedUntil != nil && user.LockedUntil.After(now) {
		return nil, apperr.New(401, 40103, "账号已锁定，请稍后再试")
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		failCnt := user.LoginFailCnt + 1
		var lockUntil *time.Time
		if failCnt >= 5 {
			failCnt = 0
			at := now.Add(15 * time.Minute)
			lockUntil = &at
		}
		_ = s.repo.RecordLoginFailure(user.ID, failCnt, lockUntil)
		return nil, apperr.Unauthorized("账号或密码不正确")
	}
	_ = s.repo.RecordLoginSuccess(user.ID, now)
	token, _, err := s.jwt.Issue(user.ID, user.Name, user.EmpNo, user.Role, dbx.NewID("jti"))
	if err != nil {
		return nil, apperr.Internal("签发令牌失败")
	}
	// 无状态 JWT：不落库会话，登录只写审计。
	s.audit(principal.Principal{UserID: user.ID, Name: user.Name, Role: user.Role},
		"auth.login", "user", uintToString(user.ID), map[string]string{"ip": ip})
	return &LoginResult{
		Token: token, ExpiresIn: int(s.jwt.TTL().Seconds()),
		User: meUser(user, teamName),
	}, nil
}

// Authenticate 校验令牌并返回请求主体。
// 无状态 JWT：中间件不查库，身份信息来自令牌声明；需要完整资料时由 /auth/me 单独查。
func (s *AuthService) Authenticate(token string) (principal.Principal, error) {
	if strings.TrimSpace(token) == "" {
		return principal.Principal{}, apperr.Unauthorized("未登录或登录已过期")
	}
	claims, err := s.jwt.Parse(token)
	if err != nil {
		return principal.Principal{}, apperr.New(401, 40102, "登录已过期，请重新登录")
	}
	userID, err := strconv.ParseUint(claims.Subject, 10, 64)
	if err != nil || userID == 0 {
		return principal.Principal{}, apperr.New(401, 40102, "登录已过期，请重新登录")
	}
	return principal.Principal{
		UserID: userID, EmpNo: claims.EmpNo, Name: claims.Name, Role: claims.Role, JTI: claims.ID,
	}, nil
}

func (s *AuthService) Logout(userID uint64, jti string) error {
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return nil
	}
	s.audit(principal.Principal{UserID: user.ID, Name: user.Name, Role: user.Role},
		"auth.logout", "user", uintToString(userID), nil)
	return nil
}

func (s *AuthService) CurrentUser(p principal.Principal) (*MeResult, error) {
	// 中间件不查库，完整资料在这里单独取一次（含账号状态校验）。
	row, err := s.repo.ProfileByID(p.UserID)
	if err != nil {
		return nil, apperr.New(401, 40102, "登录已过期，请重新登录")
	}
	if row.Status != "active" {
		return nil, apperr.Unauthorized("账号已停用")
	}
	perms := []string{}
	if p.IsManager() {
		perms = append(perms, "manage")
	}
	if p.IsAdmin() {
		perms = append(perms, "admin")
	}
	d := MeUser{
		ID: row.ID, EmpNo: row.EmpNo, Name: row.Name, Phone: row.Phone,
		Role: row.Role, Status: row.Status, Team: row.TeamName,
	}
	if row.Email != nil {
		d.Email = *row.Email
	}
	if row.TeamID != nil {
		d.TeamID = uintToString(*row.TeamID)
	}
	return &MeResult{User: d, Permissions: perms}, nil
}

func (s *AuthService) UpdateProfile(p principal.Principal, in ProfileInput) error {
	if strings.TrimSpace(in.Name) == "" {
		return apperr.BadRequest("姓名不能为空")
	}
	if in.Email != "" && !strings.Contains(in.Email, "@") {
		return apperr.BadRequest("邮箱格式不正确")
	}
	if in.Email != "" {
		used, err := s.repo.EmailInUse(in.Email, p.UserID)
		if err == nil && used {
			return apperr.Duplicate("邮箱已被占用")
		}
	}
	var email *string
	if in.Email != "" {
		email = &in.Email
	}
	if err := s.repo.UpdateProfile(p.UserID, in.Name, email, in.Phone); err != nil {
		return err
	}
	s.audit(p, "auth.profile", "user", uintToString(p.UserID), in)
	return nil
}

func (s *AuthService) ChangePassword(p principal.Principal, oldPwd, newPwd, confirm string) error {
	if len(newPwd) < 6 {
		return apperr.BadRequest("新密码长度不得少于 6 位")
	}
	if newPwd != confirm {
		return apperr.BadRequest("两次输入的密码不一致")
	}
	user, err := s.repo.FindUserByID(p.UserID)
	if err != nil {
		return apperr.NotFound("用户不存在")
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPwd)) != nil {
		return apperr.BadRequest("当前密码不正确")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPwd), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.UpdatePassword(p.UserID, string(hash)); err != nil {
		return err
	}
	s.audit(p, "auth.password", "user", uintToString(p.UserID), nil)
	return nil
}

func meUser(u entity.User, teamName string) MeUser {
	d := MeUser{ID: u.ID, EmpNo: u.EmpNo, Name: u.Name, Role: u.Role, Status: u.Status, Team: teamName}
	if u.Email != nil {
		d.Email = *u.Email
	}
	d.Phone = u.Phone
	if u.TeamID != nil {
		d.TeamID = uintToString(*u.TeamID)
	}
	return d
}
