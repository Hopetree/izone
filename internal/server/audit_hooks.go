package server

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/Hopetree/izone/internal/store"
)

const adminAuditBodyLimit = 8192

type auditResponseWriter struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (w *auditResponseWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *auditResponseWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	if w.body.Len() < adminAuditBodyLimit {
		remain := adminAuditBodyLimit - w.body.Len()
		if remain > len(b) {
			remain = len(b)
		}
		_, _ = w.body.Write(b[:remain])
	}
	return w.ResponseWriter.Write(b)
}

func shouldAuditAdminMutation(method, path string) bool {
	if method != http.MethodPost && method != http.MethodPut && method != http.MethodPatch && method != http.MethodDelete {
		return false
	}
	if !strings.HasPrefix(path, "/api/v1/admin/") {
		return false
	}
	for _, prefix := range []string{
		"/api/v1/admin/login",
		"/api/v1/admin/logout",
		"/api/v1/admin/feedback",
		"/api/v1/admin/article-prompts",
		"/api/v1/admin/audit-logs",
		"/api/v1/admin/markdown/preview",
	} {
		if strings.HasPrefix(path, prefix) {
			return false
		}
	}
	return true
}

var adminAuditResourceByPath = map[string]string{
	"articles":        "article",
	"categories":      "category",
	"tags":            "tag",
	"subjects":        "subject",
	"topics":          "topic",
	"notes":           "note",
	"friend-links":    "friend_link",
	"menu-links":      "menu_link",
	"nav-categories":  "nav_category",
	"nav-links":       "nav_link",
	"evolution-works": "evolution_work",
	"about":           "about",
	"site-config":     "site_config",
	"image-host":      "image_host",
	"upload":          "image",
	"tokens":          "token",
	"password":        "auth",
}

func adminAuditActionAndID(method, path string) (resourceType, action string, resourceID int64, ok bool) {
	rest := strings.TrimPrefix(path, "/api/v1/admin/")
	rest = strings.Trim(rest, "/")
	if rest == "" {
		return "", "", 0, false
	}
	parts := strings.Split(rest, "/")
	resourceType, ok = adminAuditResourceByPath[parts[0]]
	if !ok {
		return "", "", 0, false
	}
	for _, part := range parts[1:] {
		if n, err := strconv.ParseInt(part, 10, 64); err == nil && n > 0 {
			resourceID = n
			break
		}
	}
	switch parts[0] {
	case "upload":
		if method == http.MethodPost {
			return resourceType, "upload", resourceID, true
		}
	case "password":
		if method == http.MethodPut {
			return resourceType, "change_password", resourceID, true
		}
	case "tokens":
		if method == http.MethodPost && len(parts) >= 3 {
			switch parts[len(parts)-1] {
			case "rotate":
				return resourceType, "rotate", resourceID, true
			case "revoke":
				return resourceType, "revoke", resourceID, true
			}
		}
		switch method {
		case http.MethodPost:
			return resourceType, "create", resourceID, true
		case http.MethodDelete:
			return resourceType, "delete", resourceID, true
		case http.MethodPut, http.MethodPatch:
			return resourceType, "update", resourceID, true
		}
	default:
		switch method {
		case http.MethodPost:
			return resourceType, "create", resourceID, true
		case http.MethodPut, http.MethodPatch:
			return resourceType, "update", resourceID, true
		case http.MethodDelete:
			return resourceType, "delete", resourceID, true
		}
	}
	return "", "", 0, false
}

type auditResponseJSON struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Filename string `json:"filename"`
	Provider string `json:"provider"`
	Item     struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
		Role string `json:"role"`
	} `json:"item"`
}

func auditNameLabel(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	r := []rune(v)
	if len(r) > 80 {
		return string(r[:80]) + "…"
	}
	return v
}

func auditSummary(resourceType, action string, resourceID int64, info auditResponseJSON) string {
	title := auditNameLabel(info.Title)
	name := auditNameLabel(info.Name)
	nameLabel := name
	if nameLabel == "" {
		nameLabel = title
	}
	switch action {
	case "upload":
		if info.Filename != "" {
			if info.Provider != "" {
				return "上传图片 " + info.Filename + "（图床：" + info.Provider + "）"
			}
			return "上传图片 " + info.Filename
		}
		return "上传图片"
	case "change_password":
		return "修改管理员密码"
	case "revoke":
		if resourceID > 0 {
			label := "吊销" + store.AuditResourceLabel(resourceType) + " #" + strconv.FormatInt(resourceID, 10)
			if nameLabel != "" {
				label += "「" + nameLabel + "」"
			}
			return label
		}
	case "rotate":
		if resourceID > 0 {
			label := "轮换" + store.AuditResourceLabel(resourceType) + " #" + strconv.FormatInt(resourceID, 10)
			if nameLabel != "" {
				label += "「" + nameLabel + "」"
			}
			return label
		}
	}
	if resourceType == "token" && action == "create" && info.Item.Name != "" {
		return "创建访问令牌「" + auditNameLabel(info.Item.Name) + "」"
	}
	label := store.AuditActionLabel(action) + store.AuditResourceLabel(resourceType)
	if resourceID > 0 {
		label += " #" + strconv.FormatInt(resourceID, 10)
	}
	if title != "" {
		label += "「" + title + "」"
	} else if name != "" {
		label += "「" + name + "」"
	}
	return label
}

func (s *Server) auditResourcePreLabel(r *http.Request) string {
	resourceType, action, resourceID, ok := adminAuditActionAndID(r.Method, r.URL.Path)
	if !ok || action != "delete" || resourceID <= 0 {
		return ""
	}
	return s.store.LookupAuditResourceName(resourceType, resourceID)
}

func (s *Server) recordAdminMutationAudit(r *http.Request, principal *AuthPrincipal, aw *auditResponseWriter, preName string) {
	if aw == nil || aw.status < 200 || aw.status >= 300 {
		return
	}
	resourceType, action, resourceID, ok := adminAuditActionAndID(r.Method, r.URL.Path)
	if !ok {
		return
	}
	var info auditResponseJSON
	if aw.body.Len() > 0 {
		_ = json.Unmarshal(aw.body.Bytes(), &info)
	}
	if resourceID == 0 && info.ID > 0 {
		resourceID = info.ID
	}
	if resourceID == 0 && info.Item.ID > 0 {
		resourceID = info.Item.ID
	}
	if info.Name == "" && info.Item.Name != "" {
		info.Name = info.Item.Name
	}
	if info.Name == "" && info.Title == "" {
		if action == "delete" {
			info.Name = preName
		} else if resourceID > 0 {
			info.Name = s.store.LookupAuditResourceName(resourceType, resourceID)
		}
	}
	summary := auditSummary(resourceType, action, resourceID, info)
	if err := s.store.RecordAuditLog(feedbackActorFromPrincipal(principal), resourceType, resourceID, action, summary); err != nil {
		log.Printf("admin audit write failed: %v", err)
	}
}

var mcpAuditResourceBySuffix = map[string]string{
	"article":        "article",
	"category":       "category",
	"tag":            "tag",
	"subject":        "subject",
	"topic":          "topic",
	"note":           "note",
	"friend_link":    "friend_link",
	"menu_link":      "menu_link",
	"nav_category":   "nav_category",
	"nav_link":       "nav_link",
	"evolution_work": "evolution_work",
}

func mcpAuditMeta(tool *mcpTool) (resourceType, action string, ok bool) {
	if tool == nil || tool.ReadOnly || tool.Category == "feedback" || tool.Category == "article_prompts" {
		return "", "", false
	}
	switch tool.Name {
	case "upload_image":
		return "image", "upload", true
	case "change_password":
		return "auth", "change_password", true
	case "update_about":
		return "about", "update", true
	case "update_site_config":
		return "site_config", "update", true
	}
	for _, prefix := range []string{"create_", "update_", "delete_"} {
		if strings.HasPrefix(tool.Name, prefix) {
			suffix := strings.TrimPrefix(tool.Name, prefix)
			resource, exists := mcpAuditResourceBySuffix[suffix]
			if exists {
				return resource, strings.TrimSuffix(prefix, "_"), true
			}
		}
	}
	return "", "", false
}

func mapInt64(m map[string]any, key string) int64 {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	case json.Number:
		n, _ := v.Int64()
		return n
	}
	return 0
}

func mapString(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func (s *Server) mcpAuditPreLabel(tool *mcpTool, args map[string]any) string {
	resourceType, action, ok := mcpAuditMeta(tool)
	if !ok || action != "delete" {
		return ""
	}
	return s.store.LookupAuditResourceName(resourceType, mapInt64(args, "id"))
}

func (s *Server) recordMCPToolAudit(tool *mcpTool, result map[string]any, call *mcpCallContext, preName string) {
	resourceType, action, ok := mcpAuditMeta(tool)
	if !ok {
		return
	}
	resourceID := mapInt64(result, "id")
	info := auditResponseJSON{
		ID:       resourceID,
		Title:    mapString(result, "title"),
		Name:     mapString(result, "name"),
		Slug:     mapString(result, "slug"),
		Filename: mapString(result, "filename"),
		Provider: mapString(result, "provider"),
	}
	if info.Name == "" && info.Title == "" {
		if action == "delete" {
			info.Name = preName
		} else if resourceID > 0 {
			info.Name = s.store.LookupAuditResourceName(resourceType, resourceID)
		}
	}
	summary := auditSummary(resourceType, action, resourceID, info)
	if tool.Name == "change_password" {
		summary = "修改管理员密码"
	}
	if err := s.store.RecordAuditLog(feedbackActorFromCall(call), resourceType, resourceID, action, summary); err != nil {
		log.Printf("MCP audit write failed: %v", err)
	}
}
