package server

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Hopetree/izone/internal/store"
)

const adminCookieName = "izone_admin"

func (s *Server) sign(payload string) string {
	mac := hmac.New(sha256.New, s.cfg.SecretBytes())
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *Server) makeAdminCookie(u *store.User) string {
	exp := time.Now().Add(30 * 24 * time.Hour).Unix()
	payload := strconv.FormatInt(u.ID, 10) + "|" + strconv.FormatInt(exp, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + s.sign(payload)
}

func (s *Server) setAdminCookie(w http.ResponseWriter, u *store.User) {
	c := &http.Cookie{
		Name:     adminCookieName,
		Value:    s.makeAdminCookie(u),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   30 * 24 * 3600,
		Secure:   strings.HasPrefix(s.cfg.SiteURL, "https://"),
	}
	http.SetCookie(w, c)
}

func (s *Server) clearAdminCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     adminCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func (s *Server) parseAdminCookie(r *http.Request) (*store.User, error) {
	c, err := r.Cookie(adminCookieName)
	if err != nil {
		return nil, nil
	}
	parts := strings.Split(c.Value, ".")
	if len(parts) != 2 {
		return nil, errors.New("invalid cookie")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, err
	}
	payload := string(raw)
	if !hmac.Equal([]byte(parts[1]), []byte(s.sign(payload))) {
		return nil, errors.New("bad signature")
	}
	fields := strings.Split(payload, "|")
	if len(fields) != 2 {
		return nil, errors.New("invalid payload")
	}
	uid, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil {
		return nil, err
	}
	exp, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return nil, errors.New("expired")
	}
	return s.store.GetUserByID(uid)
}

// AuthPrincipal represents an authenticated caller: either the admin browser
// session (Cookie) or a platform access token (Bearer / X-API-Token).
type AuthPrincipal struct {
	User     *store.User
	Token    *store.APIToken
	Role     string // "admin" or "readonly"
	ViaToken bool
}

func (p *AuthPrincipal) IsAdmin() bool {
	return p.Role == store.TokenRoleAdmin
}

type authPrincipalKey struct{}

func (s *Server) currentPrincipal(r *http.Request) *AuthPrincipal {
	if p, ok := r.Context().Value(authPrincipalKey{}).(*AuthPrincipal); ok && p != nil {
		return p
	}
	return s.authenticateRequest(r)
}

func extractBearerToken(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	const prefix = "Bearer "
	if len(auth) > len(prefix) && strings.EqualFold(auth[:len(prefix)], prefix) {
		return strings.TrimSpace(auth[len(prefix):])
	}
	if token := strings.TrimSpace(r.Header.Get("X-API-Token")); token != "" {
		return token
	}
	return ""
}

func (s *Server) touchToken(id int64) {
	if id <= 0 {
		return
	}
	now := time.Now()
	s.tokenMu.Lock()
	if last, ok := s.tokenTouched[id]; ok && now.Sub(last) < time.Minute {
		s.tokenMu.Unlock()
		return
	}
	if len(s.tokenTouched) > 5000 {
		for k, t := range s.tokenTouched {
			if now.Sub(t) > 10*time.Minute {
				delete(s.tokenTouched, k)
			}
		}
	}
	s.tokenTouched[id] = now
	s.tokenMu.Unlock()
	_ = s.store.TouchAPIToken(id)
}

// authenticateRequest authenticates an admin Cookie or a platform access token.
// Expired or deleted tokens are rejected.
func (s *Server) authenticateRequest(r *http.Request) *AuthPrincipal {
	if u, err := s.parseAdminCookie(r); err == nil && u != nil {
		return &AuthPrincipal{User: u, Role: store.TokenRoleAdmin}
	}
	raw := extractBearerToken(r)
	if raw == "" {
		return nil
	}
	token, err := s.store.GetAPITokenByToken(raw)
	if err != nil || token == nil {
		return nil
	}
	if token.RevokedAt != nil {
		return nil
	}
	if token.ExpiresAt != nil && store.Now() >= *token.ExpiresAt {
		return nil
	}
	s.touchToken(token.ID)
	user := &store.User{ID: 1, Username: "token:" + token.Name, IsSuperuser: token.Role == store.TokenRoleAdmin}
	if token.Role == store.TokenRoleAdmin {
		if real, err := s.store.GetUserByUsername(s.cfg.AdminUser); err == nil && real != nil {
			user = real
		}
	}
	return &AuthPrincipal{User: user, Token: token, Role: token.Role, ViaToken: true}
}

func (s *Server) requireAuth(next http.HandlerFunc, adminOnly bool, allowReadonlyAnyMethod bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := s.authenticateRequest(r)
		if p == nil {
			writeError(w, http.StatusUnauthorized, "请先登录管理后台或使用有效的访问令牌")
			return
		}
		if adminOnly && !p.IsAdmin() {
			writeError(w, http.StatusForbidden, "当前访问令牌为只读角色，需要管理权限")
			return
		}
		if !adminOnly && p.ViaToken && !p.IsAdmin() && !allowReadonlyAnyMethod && r.Method != http.MethodGet {
			writeError(w, http.StatusForbidden, "当前访问令牌为只读角色，无权执行该操作")
			return
		}
		ctx := context.WithValue(r.Context(), authPrincipalKey{}, p)
		if shouldAuditAdminMutation(r.Method, r.URL.Path) {
			preName := s.auditResourcePreLabel(r)
			aw := &auditResponseWriter{ResponseWriter: w}
			next(aw, r.WithContext(ctx))
			s.recordAdminMutationAudit(r, p, aw, preName)
			return
		}
		next(w, r.WithContext(ctx))
	}
}

// requireAdmin allows admin cookie or admin token full access; a read-only
// token is only allowed to call GET (read) endpoints.
func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return s.requireAuth(next, false, false)
}

// requireAdminOnly requires full admin role even for GET endpoints (e.g. token
// management, which is sensitive).
func (s *Server) requireAdminOnly(next http.HandlerFunc) http.HandlerFunc {
	return s.requireAuth(next, true, true)
}

// requireReadable allows cookie or any valid token, including read-only tokens,
// for non-mutating POST endpoints such as Markdown preview.
func (s *Server) requireReadable(next http.HandlerFunc) http.HandlerFunc {
	return s.requireAuth(next, false, true)
}
