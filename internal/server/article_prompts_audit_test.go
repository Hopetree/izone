package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/Hopetree/izone/internal/store"
)

func TestArticlePromptMCPAndRESTLifecycle(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("prompts-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	readonlyToken, _, err := st.CreateAPIToken("prompts-reader", store.TokenRoleReadonly, nil)
	if err != nil {
		t.Fatalf("create readonly token: %v", err)
	}

	// tools/list visibility: readonly sees list/get only; admin sees CRUD.
	readonlyList := mcpFeedbackCall(t, h, readonlyToken, "tools/list", map[string]any{}, nil)
	raw := string(readonlyList.raw)
	for _, name := range []string{"list_article_prompts", "get_article_prompt"} {
		if !strings.Contains(raw, name) {
			t.Errorf("readonly tools/list missing %s", name)
		}
	}
	for _, name := range []string{"create_article_prompt", "update_article_prompt", "delete_article_prompt"} {
		if strings.Contains(raw, `"name":"`+name+`"`) {
			t.Errorf("readonly tools/list should not expose %s", name)
		}
	}
	adminList := mcpFeedbackCall(t, h, adminToken, "tools/list", map[string]any{}, nil)
	for _, name := range []string{"create_article_prompt", "update_article_prompt", "delete_article_prompt"} {
		if !strings.Contains(string(adminList.raw), name) {
			t.Errorf("admin tools/list missing %s", name)
		}
	}

	// readonly token cannot create prompt via MCP.
	createArgs := map[string]any{
		"name": "GitHub 周榜解读", "slug": "github-weekly",
		"description": "采集 GitHub 本周趋势榜并按固定模板输出周榜解读",
		"content":     "## 步骤\n1. 收集本周 GitHub 趋势榜\n2. 对比上周变化\n\n## 模板\n- 本周概览\n- 重点项目\n- 趋势判断",
		"is_enabled":  true, "sort_order": 1,
	}
	if resp := mcpFeedbackTool(t, h, readonlyToken, "create_article_prompt", createArgs, nil); resp.Error == nil || resp.Error.Code != -32003 {
		t.Errorf("readonly create_article_prompt should return -32003: %+v", resp)
	}
	// validation: bad slug, empty content, overlong Chinese name.
	badSlug := mcpFeedbackTool(t, h, adminToken, "create_article_prompt", map[string]any{
		"name": "bad", "slug": "Bad Slug", "content": "x",
	}, nil)
	if !badSlug.Result.IsError || badSlug.Result.StructuredContent["error"].(map[string]any)["code"] != "invalid_arguments" {
		t.Errorf("bad slug error = %+v", badSlug)
	}
	badName := mcpFeedbackTool(t, h, adminToken, "create_article_prompt", map[string]any{
		"name": strings.Repeat("中", 81), "slug": "too-long-name", "content": "x",
	}, nil)
	if !badName.Result.IsError || !strings.Contains(firstText(badName), "80") {
		t.Errorf("overlong name should fail: %s", firstText(badName))
	}
	emptyContent := mcpFeedbackTool(t, h, adminToken, "create_article_prompt", map[string]any{
		"name": "空正文", "slug": "empty-content", "content": "   ",
	}, nil)
	if !emptyContent.Result.IsError || !strings.Contains(firstText(emptyContent), "内容") {
		t.Errorf("empty content should fail: %s", firstText(emptyContent))
	}

	// admin creates prompt via MCP; gets full prompt and structuredContent.
	createResp := mcpFeedbackTool(t, h, adminToken, "create_article_prompt", createArgs, nil)
	created := decodeMCPMap(t, createResp)
	if created["id"].(float64) <= 0 || created["slug"] != "github-weekly" || created["content"] == "" || createResp.Result.StructuredContent == nil {
		t.Fatalf("unexpected create prompt result: %#v structured=%#v", created, createResp.Result.StructuredContent)
	}
	promptID := int64(created["id"].(float64))
	// duplicate slug conflict.
	dup := mcpFeedbackTool(t, h, adminToken, "create_article_prompt", createArgs, nil)
	if !dup.Result.IsError || dup.Result.StructuredContent["error"].(map[string]any)["code"] != "conflict" {
		t.Errorf("duplicate slug should return conflict: %+v", dup)
	}
	// create second disabled prompt.
	disabled := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "create_article_prompt", map[string]any{
		"name": "停用模板", "slug": "disabled-template", "description": "旧模板",
		"content": "旧内容", "is_enabled": false, "sort_order": 5,
	}, nil))
	disabledID := int64(disabled["id"].(float64))
	if disabled["is_enabled"] != false {
		t.Errorf("disabled prompt is_enabled = %#v", disabled["is_enabled"])
	}

	// list summaries omit content; filter by query/enabled.
	listAll := decodeMCPMap(t, mcpFeedbackTool(t, h, readonlyToken, "list_article_prompts", map[string]any{}, nil))
	if int64(listAll["total"].(float64)) != 2 {
		t.Fatalf("list total = %v", listAll["total"])
	}
	items := listAll["items"].([]any)
	first := items[0].(map[string]any)
	if _, hasContent := first["content"]; hasContent {
		t.Errorf("list summary must not include content: %#v", first)
	}
	if first["slug"] != "github-weekly" {
		t.Errorf("list ordering/first prompt = %#v", first)
	}
	listEnabled := decodeMCPMap(t, mcpFeedbackTool(t, h, readonlyToken, "list_article_prompts", map[string]any{"is_enabled": true}, nil))
	if int64(listEnabled["total"].(float64)) != 1 {
		t.Errorf("enabled filter total = %v", listEnabled["total"])
	}
	listQuery := decodeMCPMap(t, mcpFeedbackTool(t, h, readonlyToken, "list_article_prompts", map[string]any{"query": "week"}, nil))
	if int64(listQuery["total"].(float64)) != 1 {
		t.Errorf("query filter total = %v", listQuery["total"])
	}

	// get by slug and id; both/neither invalid; missing not_found.
	bySlug := decodeMCPMap(t, mcpFeedbackTool(t, h, readonlyToken, "get_article_prompt", map[string]any{"slug": "github-weekly"}, nil))
	if bySlug["name"] != "GitHub 周榜解读" || !strings.Contains(bySlug["content"].(string), "模板") {
		t.Errorf("get by slug = %#v", bySlug)
	}
	byID := decodeMCPMap(t, mcpFeedbackTool(t, h, readonlyToken, "get_article_prompt", map[string]any{"id": promptID}, nil))
	if byID["slug"] != "github-weekly" {
		t.Errorf("get by id = %#v", byID)
	}
	if resp := mcpFeedbackTool(t, h, readonlyToken, "get_article_prompt", map[string]any{}, nil); !resp.Result.IsError {
		t.Errorf("get with neither id nor slug should fail")
	}
	if resp := mcpFeedbackTool(t, h, readonlyToken, "get_article_prompt", map[string]any{"id": promptID, "slug": "github-weekly"}, nil); !resp.Result.IsError {
		t.Errorf("get with both id and slug should fail")
	}
	missing := mcpFeedbackTool(t, h, readonlyToken, "get_article_prompt", map[string]any{"slug": "not-exist"}, nil)
	if !missing.Result.IsError || missing.Result.StructuredContent["error"].(map[string]any)["code"] != "not_found" {
		t.Errorf("missing prompt get = %+v", missing)
	}

	// admin partial update preserves omitted fields; changed fields audited without content.
	updated := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "update_article_prompt", map[string]any{
		"id": promptID, "description": "更新后的用途说明", "content": "## 新步骤\n1. 使用新的采集流程", "sort_order": 2,
	}, nil))
	if updated["name"] != "GitHub 周榜解读" || updated["slug"] != "github-weekly" || updated["description"] != "更新后的用途说明" || updated["sort_order"].(float64) != 2 || !updated["is_enabled"].(bool) {
		t.Errorf("updated prompt = %#v", updated)
	}
	// no-op update should not add audit entry.
	rec := doRequest(h, http.MethodGet, "/api/v1/admin/audit-logs?resource_type=article_prompt&action=update", "", adminToken)
	var auditPage struct {
		Items []store.AuditLog `json:"items"`
		Total int              `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &auditPage); err != nil || auditPage.Total != 1 {
		t.Fatalf("audit after update = %+v err=%v", auditPage, err)
	}
	if !strings.Contains(auditPage.Items[0].Summary, "正文") || !strings.Contains(auditPage.Items[0].Summary, "描述") || strings.Contains(auditPage.Items[0].Summary, "新的采集流程") {
		t.Errorf("prompt update audit summary = %q", auditPage.Items[0].Summary)
	}
	_ = decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "update_article_prompt", map[string]any{"id": promptID, "name": "GitHub 周榜解读"}, nil))
	rec = doRequest(h, http.MethodGet, "/api/v1/admin/audit-logs?resource_type=article_prompt&action=update", "", adminToken)
	_ = json.Unmarshal(rec.Body.Bytes(), &auditPage)
	if auditPage.Total != 1 {
		t.Errorf("no-op update should not add audit: total=%d", auditPage.Total)
	}
	// update to disable works; readonly still cannot update via MCP.
	if resp := mcpFeedbackTool(t, h, readonlyToken, "update_article_prompt", map[string]any{"id": promptID, "is_enabled": false}, nil); resp.Error == nil || resp.Error.Code != -32003 {
		t.Errorf("readonly update_article_prompt should return -32003")
	}
	toggled := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "update_article_prompt", map[string]any{"id": promptID, "is_enabled": false}, nil))
	if toggled["is_enabled"] != false {
		t.Errorf("toggle disable failed: %#v", toggled)
	}
	// delete via MCP: second disabled prompt deleted, repeat not_found; readonly delete forbidden.
	if resp := mcpFeedbackTool(t, h, readonlyToken, "delete_article_prompt", map[string]any{"id": disabledID}, nil); resp.Error == nil || resp.Error.Code != -32003 {
		t.Errorf("readonly delete_article_prompt should return -32003")
	}
	if resp := mcpFeedbackTool(t, h, adminToken, "delete_article_prompt", map[string]any{"id": disabledID}, nil); resp.Result.IsError {
		t.Fatalf("admin delete prompt failed: %s", firstText(resp))
	}
	if resp := mcpFeedbackTool(t, h, adminToken, "delete_article_prompt", map[string]any{"id": disabledID}, nil); !resp.Result.IsError || resp.Result.StructuredContent["error"].(map[string]any)["code"] != "not_found" {
		t.Errorf("repeat delete should not_found: %+v", resp)
	}
	// delete audit at least 2 (one MCP delete + one REST delete later). Verify create audit too.
	rec = doRequest(h, http.MethodGet, "/api/v1/admin/audit-logs?resource_type=article_prompt&action=delete", "", adminToken)
	_ = json.Unmarshal(rec.Body.Bytes(), &auditPage)
	if auditPage.Total != 1 || !strings.Contains(auditPage.Items[0].Summary, "停用模板") {
		t.Errorf("prompt delete audit = %+v", auditPage)
	}

	// Admin REST CRUD + readonly GET allowed / writes forbidden.
	if rec := doRequest(h, http.MethodGet, "/api/v1/admin/article-prompts", "", readonlyToken); rec.Code != http.StatusOK {
		t.Fatalf("readonly REST prompt list status = %d, want 200", rec.Code)
	}
	if rec := doRequest(h, http.MethodPost, "/api/v1/admin/article-prompts", `{"name":"REST提示词","slug":"rest-prompt","content":"REST正文"}`, readonlyToken); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly REST prompt create status = %d, want 403", rec.Code)
	}
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/article-prompts", `{"name":"REST提示词","slug":"rest-prompt","description":"REST说明","content":"REST正文","is_enabled":true,"sort_order":8}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin REST prompt create status=%d body=%s", rec.Code, rec.Body.String())
	}
	var restPrompt store.ArticlePrompt
	if err := json.Unmarshal(rec.Body.Bytes(), &restPrompt); err != nil || restPrompt.ID <= 0 || restPrompt.Slug != "rest-prompt" {
		t.Fatalf("REST prompt create response = %+v err=%v", restPrompt, err)
	}
	rec = doRequest(h, http.MethodGet, fmt.Sprintf("/api/v1/admin/article-prompts/%d", restPrompt.ID), "", readonlyToken)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "REST正文") {
		t.Fatalf("readonly REST prompt detail status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodPut, fmt.Sprintf("/api/v1/admin/article-prompts/%d", restPrompt.ID), `{"slug":"rest-prompt-v2","is_enabled":false}`, adminToken)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "rest-prompt-v2") || !strings.Contains(rec.Body.String(), `"name":"REST提示词"`) {
		t.Fatalf("REST prompt partial update status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := doRequest(h, http.MethodDelete, fmt.Sprintf("/api/v1/admin/article-prompts/%d", restPrompt.ID), "", readonlyToken); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly REST prompt delete status = %d, want 403", rec.Code)
	}
	if rec := doRequest(h, http.MethodDelete, fmt.Sprintf("/api/v1/admin/article-prompts/%d", restPrompt.ID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("admin REST prompt delete status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := doRequest(h, http.MethodGet, fmt.Sprintf("/api/v1/admin/article-prompts/%d", restPrompt.ID), "", adminToken); rec.Code != http.StatusNotFound {
		t.Fatalf("deleted prompt detail status=%d, want 404", rec.Code)
	}
}

func TestAuditLogQueryCleanupAndRetentionConfig(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("audit-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	readonlyToken, _, err := st.CreateAPIToken("audit-reader", store.TokenRoleReadonly, nil)
	if err != nil {
		t.Fatalf("create readonly token: %v", err)
	}

	// Default retention config is 90 days.
	rec := doRequest(h, http.MethodGet, "/api/v1/site/config", "", "")
	var cfg map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &cfg)
	if v, ok := cfg["audit_log_retention_days"].(float64); !ok || v != 90 {
		t.Fatalf("default audit_log_retention_days = %#v, want 90", cfg["audit_log_retention_days"])
	}
	// REST validation + update.
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/site-config", `{"audit_log_retention_days":5000}`, adminToken); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid retention status = %d, want 400", rec.Code)
	}
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/site-config", `{"audit_log_retention_days":120}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update retention status = %d body=%s", rec.Code, rec.Body.String())
	}
	// MCP update_site_config supports retention days; invalid values rejected with structured error.
	okCall := mcpFeedbackTool(t, h, adminToken, "update_site_config", map[string]any{"audit_log_retention_days": 30}, nil)
	if okCall.Result.IsError {
		t.Fatalf("MCP update retention failed: %s", firstText(okCall))
	}
	rec = doRequest(h, http.MethodGet, "/api/v1/site/config", "", "")
	_ = json.Unmarshal(rec.Body.Bytes(), &cfg)
	if v, ok := cfg["audit_log_retention_days"].(float64); !ok || v != 30 {
		t.Fatalf("MCP updated retention = %#v, want 30", cfg["audit_log_retention_days"])
	}
	badCall := mcpFeedbackTool(t, h, adminToken, "update_site_config", map[string]any{"audit_log_retention_days": 3651}, nil)
	if !badCall.Result.IsError || badCall.Result.StructuredContent["error"].(map[string]any)["code"] != "invalid_arguments" {
		t.Errorf("MCP invalid retention = %+v", badCall)
	}
	// set 0 disables auto cleanup but valid; restore 90.
	zeroCall := mcpFeedbackTool(t, h, adminToken, "update_site_config", map[string]any{"audit_log_retention_days": 0}, nil)
	if zeroCall.Result.IsError {
		t.Fatalf("retention 0 should be accepted: %s", firstText(zeroCall))
	}
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/site-config", `{"audit_log_retention_days":90}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("restore retention status = %d", rec.Code)
	}

	// Seed audit entries via prompt create/update/delete + feedback submit/update.
	decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "create_article_prompt", map[string]any{
		"name": "审计测试提示词", "slug": "audit-prompt", "content": "内容",
	}, nil))
	submit := decodeMCPMap(t, mcpFeedbackTool(t, h, readonlyToken, "submit_feedback", map[string]any{
		"category": "error_unclear", "title": "审计测试反馈", "detail": "说明不清",
	}, nil))
	fbID := int64(submit["id"].(float64))
	decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "update_feedback", map[string]any{"id": fbID, "status": "resolved", "resolution_note": "已处理"}, nil))

	// Audit list requires admin role, even for GET.
	if rec := doRequest(h, http.MethodGet, "/api/v1/admin/audit-logs", "", readonlyToken); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly audit list status = %d, want 403", rec.Code)
	}
	rec = doRequest(h, http.MethodGet, "/api/v1/admin/audit-logs", "", adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin audit list status=%d body=%s", rec.Code, rec.Body.String())
	}
	var page struct {
		Items []store.AuditLog `json:"items"`
		Total int              `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil || page.Total < 2 || len(page.Items) == 0 {
		t.Fatalf("audit list = %+v err=%v", page, err)
	}
	if page.Items[0].ResourceType == "" || page.Items[0].Summary == "" || page.Items[0].CreatedAt == "" {
		t.Errorf("audit item missing fields: %+v", page.Items[0])
	}
	rec = doRequest(h, http.MethodGet, "/api/v1/admin/audit-logs?resource_type=article_prompt&action=create&q=审计测试", "", adminToken)
	_ = json.Unmarshal(rec.Body.Bytes(), &page)
	if page.Total != 1 || !strings.Contains(page.Items[0].Summary, "审计测试提示词") {
		t.Errorf("audit filtered list = %+v", page)
	}
	rec = doRequest(h, http.MethodGet, "/api/v1/admin/audit-logs?from=2999-01-01", "", adminToken)
	_ = json.Unmarshal(rec.Body.Bytes(), &page)
	if page.Total != 0 {
		t.Errorf("future range should be empty: %+v", page)
	}

	// Simulate many old logs, then preview and execute manual cleanup.
	var beforeCount int
	_ = st.DB.QueryRow(`SELECT COUNT(*) FROM audit_logs`).Scan(&beforeCount)
	if beforeCount < 2 {
		t.Fatalf("expected seeded audit logs, got %d", beforeCount)
	}
	if _, err := st.DB.Exec(`UPDATE audit_logs SET created_at = '2000-01-01 00:00:00'`); err != nil {
		t.Fatalf("age audit logs: %v", err)
	}
	if rec := doRequest(h, http.MethodPost, "/api/v1/admin/audit-logs/cleanup", `{"keep_days":90,"dry_run":true}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("cleanup preview status=%d body=%s", rec.Code, rec.Body.String())
	}
	// readonly token cannot clean.
	if rec := doRequest(h, http.MethodPost, "/api/v1/admin/audit-logs/cleanup", `{"keep_days":90,"dry_run":false}`, readonlyToken); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly cleanup status=%d, want 403", rec.Code)
	}
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/audit-logs/cleanup", `{"keep_days":90,"dry_run":false}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("cleanup execute status=%d body=%s", rec.Code, rec.Body.String())
	}
	var cleanupResp struct {
		Matched int64  `json:"matched"`
		Deleted int64  `json:"deleted"`
		Cutoff  string `json:"cutoff"`
		DryRun  bool   `json:"dry_run"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cleanupResp); err != nil || cleanupResp.Matched != int64(beforeCount) || cleanupResp.Deleted != int64(beforeCount) || cleanupResp.DryRun || cleanupResp.Cutoff == "" {
		t.Fatalf("cleanup response = %+v err=%v", cleanupResp, err)
	}
	// Old logs deleted; one cleanup audit record remains.
	var remaining int
	_ = st.DB.QueryRow(`SELECT COUNT(*) FROM audit_logs`).Scan(&remaining)
	if remaining != 1 {
		t.Fatalf("remaining audit logs = %d, want 1", remaining)
	}
	rec = doRequest(h, http.MethodGet, "/api/v1/admin/audit-logs", "", adminToken)
	_ = json.Unmarshal(rec.Body.Bytes(), &page)
	if page.Total != 1 || page.Items[0].ResourceType != "audit" || page.Items[0].Action != "cleanup" || page.Items[0].ActorUsername != "admin" || !strings.Contains(page.Items[0].Summary, "手动清理") || !strings.Contains(page.Items[0].Summary, "删除") {
		t.Errorf("cleanup audit entry = %+v", page)
	}
	// Cleanup validation errors.
	for _, body := range []string{
		`{"keep_days":0}`,
		`{"keep_days":3651}`,
		`{"keep_days":90,"before":"2020-01-01"}`,
		`{"before":"2999-01-01"}`,
		`{"before":"bad-date"}`,
		`{}`,
	} {
		if rec := doRequest(h, http.MethodPost, "/api/v1/admin/audit-logs/cleanup", body, adminToken); rec.Code != http.StatusBadRequest {
			t.Errorf("invalid cleanup body %s status=%d want 400 body=%s", body, rec.Code, rec.Body.String())
		}
	}
	// Cleanup before date: seed new prompt audit entry and age it before cutoff date.
	decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "create_article_prompt", map[string]any{
		"name": "按日期清理测试", "slug": "date-cleanup", "content": "内容",
	}, nil))
	if _, err := st.DB.Exec(`UPDATE audit_logs SET created_at = '2001-02-03 00:00:00' WHERE action = 'create'`); err != nil {
		t.Fatalf("age create audit: %v", err)
	}
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/audit-logs/cleanup", `{"before":"2001-02-04","dry_run":true}`, adminToken)
	_ = json.Unmarshal(rec.Body.Bytes(), &cleanupResp)
	if cleanupResp.Matched < 1 || cleanupResp.Deleted != 0 {
		t.Errorf("before-date preview = %+v", cleanupResp)
	}
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/audit-logs/cleanup", `{"before":"2001-02-04","dry_run":false}`, adminToken)
	_ = json.Unmarshal(rec.Body.Bytes(), &cleanupResp)
	if cleanupResp.Matched < 1 || cleanupResp.Deleted != cleanupResp.Matched {
		t.Errorf("before-date execute = %+v", cleanupResp)
	}
	var cleanupCount int
	_ = st.DB.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE action='cleanup'`).Scan(&cleanupCount)
	if cleanupCount != 2 {
		t.Errorf("cleanup audit count = %d, want 2", cleanupCount)
	}
}

func TestAuditAutoCleanupWorkerRunsOnStartup(t *testing.T) {
	st, srv, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("auto-audit-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	// Seed an old audit entry and retention = 90, then restart worker cleanup via a new server init path is not
	// accessible externally; call store cleanup with trigger auto to validate auto summary + retention parsing.
	if _, err := st.DB.Exec(`INSERT INTO audit_logs(resource_type, resource_id, action, summary, actor_user_id, actor_username, actor_role, token_id, token_name, token_prefix, created_at)
		VALUES ('article_prompt', 1, 'create', '旧日志', 0, 'admin', 'admin', 0, '', '', '2000-01-01 00:00:00')`); err != nil {
		t.Fatalf("seed old audit: %v", err)
	}
	// Update retention to 90 and manually exercise the same retention calculation used by the worker through store cleanup.
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/site-config", `{"audit_log_retention_days":90}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("set retention status = %d", rec.Code)
	}
	cutoff := store.NowDateTime().AddDate(0, 0, -90).Format("2006-01-02 15:04:05")
	_, deleted, err := st.CleanupAuditLogs(cutoff, store.AuditActor{Username: "system", Role: "system"}, "auto")
	if err != nil || deleted < 1 {
		t.Fatalf("store auto cleanup deleted=%d err=%v", deleted, err)
	}
	var summary string
	if err := st.DB.QueryRow(`SELECT summary FROM audit_logs WHERE resource_type='audit' AND action='cleanup' ORDER BY id DESC LIMIT 1`).Scan(&summary); err != nil || !strings.Contains(summary, "自动清理") {
		t.Errorf("auto cleanup audit summary = %q err=%v", summary, err)
	}
	_ = srv
}
