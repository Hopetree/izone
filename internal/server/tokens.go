package server

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Hopetree/izone/internal/store"
)

func (s *Server) handleAdminListTokens(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListAPITokens()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleAdminCreateToken(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name          string `json:"name"`
		Role          string `json:"role"`
		ExpiresInDays *int   `json:"expires_in_days"`
		ExpiresAt     string `json:"expires_at"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "令牌名称不能为空")
		return
	}
	role := strings.TrimSpace(req.Role)
	if role == "" {
		role = store.TokenRoleReadonly
	}
	if role != store.TokenRoleReadonly && role != store.TokenRoleAdmin {
		writeError(w, http.StatusBadRequest, "令牌角色仅支持 readonly 或 admin")
		return
	}
	var expiresAt *time.Time
	if raw := strings.TrimSpace(req.ExpiresAt); raw != "" {
		var t time.Time
		var err error
		loc := store.NowDateTime().Location()
		for _, layout := range []string{"2006-01-02 15:04:05", time.RFC3339} {
			t, err = time.ParseInLocation(layout, raw, loc)
			if err == nil {
				break
			}
		}
		if err != nil {
			writeError(w, http.StatusBadRequest, "过期时间格式应为 YYYY-MM-DD HH:mm:ss")
			return
		}
		if !t.After(store.NowDateTime()) {
			writeError(w, http.StatusBadRequest, "过期时间必须晚于当前时间")
			return
		}
		expiresAt = &t
	} else if req.ExpiresInDays != nil {
		days := *req.ExpiresInDays
		if days < 0 || days > 3650 {
			writeError(w, http.StatusBadRequest, "有效期天数需在 0-3650 之间（0 表示永不过期）")
			return
		}
		if days > 0 {
			t := store.NowDateTime().Add(time.Duration(days) * 24 * time.Hour)
			expiresAt = &t
		}
	}
	plaintext, item, err := s.store.CreateAPIToken(name, role, expiresAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": plaintext, "item": item})
}

func (s *Server) handleAdminRotateToken(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效令牌 ID")
		return
	}
	plaintext, item, err := s.store.RotateAPIToken(id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrTokenNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, store.ErrTokenRevoked), errors.Is(err, store.ErrTokenExpired):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": plaintext, "item": item})
}

func (s *Server) handleAdminRevokeToken(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效令牌 ID")
		return
	}
	item, err := s.store.RevokeAPIToken(id)
	if err != nil {
		if errors.Is(err, store.ErrTokenNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
		} else {
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"item": item})
}

func (s *Server) handleAdminDeleteToken(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效令牌 ID")
		return
	}
	deleted, err := s.store.DeleteAPIToken(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "访问令牌不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
