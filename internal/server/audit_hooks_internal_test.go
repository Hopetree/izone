package server

import (
	"strings"
	"testing"

	"github.com/Hopetree/izone/internal/store"
)

func TestMCPAuditMetaCoversAllWriteTools(t *testing.T) {
	// Feedback/prompt mutations write their own audit records inside store
	// transactions. Whitelist exact tool names so a future write tool added to
	// those categories cannot silently skip auditing.
	storeAudited := map[string]bool{
		"submit_feedback":       true, // agent submission keeps context in agent_feedback
		"update_feedback":       true,
		"delete_feedback":       true,
		"create_article_prompt": true,
		"update_article_prompt": true,
		"delete_article_prompt": true,
	}
	seenWrite := 0
	for _, tool := range mcpTools {
		resourceType, action, ok := mcpAuditMeta(tool)
		if tool.ReadOnly {
			if ok {
				t.Errorf("read-only tool %s should not map to audit hook", tool.Name)
			}
			continue
		}
		seenWrite++
		if storeAudited[tool.Name] {
			if ok {
				t.Errorf("tool %s audits in store and must not be double-audited by hook", tool.Name)
			}
			continue
		}
		if !ok {
			t.Errorf("write MCP tool %s is not mapped to any audit resource/action", tool.Name)
			continue
		}
		if !store.IsValidAuditResourceType(resourceType) {
			t.Errorf("tool %s maps invalid resource_type %q", tool.Name, resourceType)
		}
		if !store.IsValidAuditAction(action) {
			t.Errorf("tool %s maps invalid action %q", tool.Name, action)
		}
		wantAction := ""
		switch {
		case strings.HasPrefix(tool.Name, "create_"):
			wantAction = "create"
		case strings.HasPrefix(tool.Name, "update_"):
			wantAction = "update"
		case strings.HasPrefix(tool.Name, "delete_"):
			wantAction = "delete"
		case tool.Name == "upload_image":
			wantAction = "upload"
		case tool.Name == "change_password":
			wantAction = "change_password"
		}
		if wantAction == "" || action != wantAction {
			t.Errorf("tool %s action = %q, want %q", tool.Name, action, wantAction)
		}
	}
	if seenWrite != 43 {
		t.Fatalf("non-readonly MCP tools = %d, want 43", seenWrite)
	}
	// Spot-check special resource mappings.
	for name, want := range map[string][2]string{
		"upload_image":          {"image", "upload"},
		"change_password":       {"auth", "change_password"},
		"update_about":          {"about", "update"},
		"update_site_config":    {"site_config", "update"},
		"create_nav_category":   {"nav_category", "create"},
		"delete_nav_link":       {"nav_link", "delete"},
		"update_evolution_work": {"evolution_work", "update"},
		"create_friend_link":    {"friend_link", "create"},
	} {
		tool := mcpToolIndex[name]
		if tool == nil {
			t.Fatalf("missing MCP tool %s", name)
		}
		rt, action, ok := mcpAuditMeta(tool)
		if !ok || rt != want[0] || action != want[1] {
			t.Errorf("mcpAuditMeta(%s) = (%q,%q,%v), want (%q,%q,true)", name, rt, action, ok, want[0], want[1])
		}
	}
}

func TestAdminAuditRouteMappingCompleteness(t *testing.T) {
	type routeCase struct {
		method, path string
		rt, action   string
		id           int64
		audited      bool
	}
	cases := []routeCase{
		// Audited management mutations.
		{"POST", "/api/v1/admin/upload", "image", "upload", 0, true},
		{"PUT", "/api/v1/admin/password", "auth", "change_password", 0, true},
		{"POST", "/api/v1/admin/articles", "article", "create", 0, true},
		{"PUT", "/api/v1/admin/articles/42", "article", "update", 42, true},
		{"DELETE", "/api/v1/admin/articles/42", "article", "delete", 42, true},
		{"POST", "/api/v1/admin/categories", "category", "create", 0, true},
		{"PUT", "/api/v1/admin/categories/42", "category", "update", 42, true},
		{"DELETE", "/api/v1/admin/categories/42", "category", "delete", 42, true},
		{"POST", "/api/v1/admin/tags", "tag", "create", 0, true},
		{"PUT", "/api/v1/admin/tags/42", "tag", "update", 42, true},
		{"DELETE", "/api/v1/admin/tags/42", "tag", "delete", 42, true},
		{"POST", "/api/v1/admin/subjects", "subject", "create", 0, true},
		{"PUT", "/api/v1/admin/subjects/42", "subject", "update", 42, true},
		{"DELETE", "/api/v1/admin/subjects/42", "subject", "delete", 42, true},
		{"POST", "/api/v1/admin/topics", "topic", "create", 0, true},
		{"PUT", "/api/v1/admin/topics/42", "topic", "update", 42, true},
		{"DELETE", "/api/v1/admin/topics/42", "topic", "delete", 42, true},
		{"POST", "/api/v1/admin/notes", "note", "create", 0, true},
		{"PUT", "/api/v1/admin/notes/42", "note", "update", 42, true},
		{"DELETE", "/api/v1/admin/notes/42", "note", "delete", 42, true},
		{"POST", "/api/v1/admin/friend-links", "friend_link", "create", 0, true},
		{"PUT", "/api/v1/admin/friend-links/42", "friend_link", "update", 42, true},
		{"DELETE", "/api/v1/admin/friend-links/42", "friend_link", "delete", 42, true},
		{"POST", "/api/v1/admin/menu-links", "menu_link", "create", 0, true},
		{"PUT", "/api/v1/admin/menu-links/42", "menu_link", "update", 42, true},
		{"DELETE", "/api/v1/admin/menu-links/42", "menu_link", "delete", 42, true},
		{"POST", "/api/v1/admin/nav-categories", "nav_category", "create", 0, true},
		{"PUT", "/api/v1/admin/nav-categories/42", "nav_category", "update", 42, true},
		{"DELETE", "/api/v1/admin/nav-categories/42", "nav_category", "delete", 42, true},
		{"POST", "/api/v1/admin/nav-links", "nav_link", "create", 0, true},
		{"PUT", "/api/v1/admin/nav-links/42", "nav_link", "update", 42, true},
		{"DELETE", "/api/v1/admin/nav-links/42", "nav_link", "delete", 42, true},
		{"POST", "/api/v1/admin/evolution-works", "evolution_work", "create", 0, true},
		{"PUT", "/api/v1/admin/evolution-works/42", "evolution_work", "update", 42, true},
		{"DELETE", "/api/v1/admin/evolution-works/42", "evolution_work", "delete", 42, true},
		{"PUT", "/api/v1/admin/about", "about", "update", 0, true},
		{"PUT", "/api/v1/admin/site-config", "site_config", "update", 0, true},
		{"PUT", "/api/v1/admin/image-host", "image_host", "update", 0, true},
		{"POST", "/api/v1/admin/tokens", "token", "create", 0, true},
		{"POST", "/api/v1/admin/tokens/42/rotate", "token", "rotate", 42, true},
		{"POST", "/api/v1/admin/tokens/42/revoke", "token", "revoke", 42, true},
		{"DELETE", "/api/v1/admin/tokens/42", "token", "delete", 42, true},
		// Non-audited routes (own store audit, non-mutating, login/logout, public).
		{"POST", "/api/v1/admin/feedback/batch-delete", "", "", 0, false},
		{"PUT", "/api/v1/admin/feedback/42", "", "", 0, false},
		{"DELETE", "/api/v1/admin/feedback/42", "", "", 0, false},
		{"POST", "/api/v1/admin/article-prompts", "", "", 0, false},
		{"PUT", "/api/v1/admin/article-prompts/42", "", "", 0, false},
		{"DELETE", "/api/v1/admin/article-prompts/42", "", "", 0, false},
		{"POST", "/api/v1/admin/audit-logs/cleanup", "", "", 0, false},
		{"POST", "/api/v1/admin/markdown/preview", "", "", 0, false},
		{"POST", "/api/v1/admin/login", "", "", 0, false},
		{"POST", "/api/v1/admin/logout", "", "", 0, false},
		{"GET", "/api/v1/admin/articles", "", "", 0, false},
		{"POST", "/api/v1/articles", "", "", 0, false},
	}
	for _, tc := range cases {
		if got := shouldAuditAdminMutation(tc.method, tc.path); got != tc.audited {
			t.Errorf("shouldAuditAdminMutation(%s %s) = %v, want %v", tc.method, tc.path, got, tc.audited)
		}
		if !tc.audited {
			continue
		}
		rt, action, id, ok := adminAuditActionAndID(tc.method, tc.path)
		if !ok || rt != tc.rt || action != tc.action || id != tc.id {
			t.Errorf("adminAuditActionAndID(%s %s) = (%q,%q,%d,%v), want (%q,%q,%d,true)",
				tc.method, tc.path, rt, action, id, ok, tc.rt, tc.action, tc.id)
		}
	}
}
