package server

import (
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

func (s *Server) currentAdmin(r *http.Request) *store.User {
	u, err := s.parseAdminCookie(r)
	if err != nil {
		return nil
	}
	return u
}

func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := s.currentAdmin(r)
		if u == nil {
			writeError(w, http.StatusUnauthorized, "请先登录管理后台")
			return
		}
		next(w, r)
	}
}
