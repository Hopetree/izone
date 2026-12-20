package server

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/Hopetree/izone/internal/store"
)

var navColorHexRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func normalizeNavCategory(c *store.NavCategory) error {
	c.Name = strings.TrimSpace(c.Name)
	c.Color = strings.TrimSpace(c.Color)
	c.Description = strings.TrimSpace(c.Description)
	if c.Name == "" {
		return errors.New("分类名称不能为空")
	}
	if c.Color == "" {
		c.Color = "#38bdf8"
	}
	if !navColorHexRe.MatchString(c.Color) {
		return errors.New("分类颜色需为 #RRGGBB 格式")
	}
	return nil
}

func normalizeNavLink(l *store.NavLink) error {
	l.Name = strings.TrimSpace(l.Name)
	l.URL = strings.TrimSpace(l.URL)
	l.Icon = strings.TrimSpace(l.Icon)
	l.Description = strings.TrimSpace(l.Description)
	if l.Name == "" || l.URL == "" {
		return errors.New("站点名称和链接不能为空")
	}
	if l.CategoryID <= 0 {
		return errors.New("请选择站点分类")
	}
	if !strings.HasPrefix(l.URL, "http://") && !strings.HasPrefix(l.URL, "https://") {
		return errors.New("站点链接必须以 http:// 或 https:// 开头")
	}
	return nil
}

// ---------- public navigation ----------

func (s *Server) handleNavigation(w http.ResponseWriter, r *http.Request) {
	data, err := s.store.Navigation()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, data)
}

// ---------- admin nav categories ----------

func (s *Server) handleAdminListNavCategories(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListNavCategories(false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleAdminCreateNavCategory(w http.ResponseWriter, r *http.Request) {
	var c store.NavCategory
	if err := decodeJSON(r, &c); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := normalizeNavCategory(&c); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := s.store.SaveNavCategory(&c, 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminGetNavCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	c, err := s.store.GetNavCategory(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if c == nil {
		writeError(w, http.StatusNotFound, "导航分类不存在")
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) handleAdminUpdateNavCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	existing, err := s.store.GetNavCategory(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if existing == nil {
		writeError(w, http.StatusNotFound, "导航分类不存在")
		return
	}
	var c store.NavCategory
	if err := decodeJSON(r, &c); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := normalizeNavCategory(&c); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := s.store.SaveNavCategory(&c, id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminDeleteNavCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	if err := s.store.DeleteNavCategory(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---------- admin nav links ----------

func (s *Server) handleAdminListNavLinks(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListNavLinks(false, 0)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleAdminCreateNavLink(w http.ResponseWriter, r *http.Request) {
	var l store.NavLink
	if err := decodeJSON(r, &l); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := normalizeNavLink(&l); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := s.store.SaveNavLink(&l, 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminGetNavLink(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	l, err := s.store.GetNavLink(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if l == nil {
		writeError(w, http.StatusNotFound, "导航站点不存在")
		return
	}
	writeJSON(w, http.StatusOK, l)
}

func (s *Server) handleAdminUpdateNavLink(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	existing, err := s.store.GetNavLink(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if existing == nil {
		writeError(w, http.StatusNotFound, "导航站点不存在")
		return
	}
	var l store.NavLink
	if err := decodeJSON(r, &l); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := normalizeNavLink(&l); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := s.store.SaveNavLink(&l, id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminDeleteNavLink(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	if err := s.store.DeleteNavLink(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
