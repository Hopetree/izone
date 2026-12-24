package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Hopetree/izone/internal/store"
)

type feedbackMCPResponse struct {
	Result struct {
		IsError           bool           `json:"isError"`
		StructuredContent map[string]any `json:"structuredContent"`
		Content           []struct {
			Text string `json:"text"`
		} `json:"content"`
	} `json:"result"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
	raw []byte
}

func mcpFeedbackCall(t *testing.T, h http.Handler, token, method string, params any, headers map[string]string) feedbackMCPResponse {
	t.Helper()
	body := map[string]any{"jsonrpc": "2.0", "id": 1, "method": method}
	if params != nil {
		body["params"] = params
	}
	data, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(string(data)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("MCP %s status = %d body=%s", method, rec.Code, rec.Body.String())
	}
	var resp feedbackMCPResponse
	resp.raw = append([]byte(nil), rec.Body.Bytes()...)
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode MCP response: %v body=%s", err, rec.Body.String())
	}
	return resp
}

func mcpFeedbackTool(t *testing.T, h http.Handler, token, name string, args map[string]any, headers map[string]string) feedbackMCPResponse {
	t.Helper()
	return mcpFeedbackCall(t, h, token, "tools/call", map[string]any{"name": name, "arguments": args}, headers)
}

func decodeMCPMap(t *testing.T, resp feedbackMCPResponse) map[string]any {
	t.Helper()
	if resp.Error != nil {
		t.Fatalf("unexpected JSON-RPC error: %+v", resp.Error)
	}
	if resp.Result.IsError {
		t.Fatalf("unexpected tool error: %s", firstText(resp))
	}
	if len(resp.Result.Content) == 0 {
		t.Fatalf("empty content")
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(resp.Result.Content[0].Text), &out); err != nil {
		t.Fatalf("decode tool result: %v text=%s", err, resp.Result.Content[0].Text)
	}
	return out
}

func firstText(resp feedbackMCPResponse) string {
	if len(resp.Result.Content) == 0 {
		return ""
	}
	return resp.Result.Content[0].Text
}

func TestAgentFeedbackMCPFullLoop(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("feedback-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	tokenA, tokenAItem, err := st.CreateAPIToken("agent-a", store.TokenRoleReadonly, nil)
	if err != nil {
		t.Fatalf("create token A: %v", err)
	}
	tokenB, _, err := st.CreateAPIToken("agent-b", store.TokenRoleReadonly, nil)
	if err != nil {
		t.Fatalf("create token B: %v", err)
	}

	// initialize advertises workflow, feedback loop and stateless tool-list refresh.
	initResp := mcpFeedbackCall(t, h, tokenA, "initialize", map[string]any{
		"protocolVersion": "2025-03-26", "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "test-agent", "version": "1.0"},
	}, map[string]string{"User-Agent": "TestAgent/2.0", "X-MCP-Client-Name": "test-agent", "X-MCP-Client-Version": "2.0", "X-Forwarded-For": "203.0.113.9"})
	if initResp.Error != nil || initResp.Result.IsError {
		t.Fatalf("initialize failed: %+v", initResp)
	}
	rawInit := initResp.raw
	for _, want := range []string{"get_overview", "list_feedback", "submit_feedback", "tools/list_changed", "resolved", "ignored", "idempotency_key", "Authorization: Bearer"} {
		if !strings.Contains(string(rawInit), want) {
			t.Errorf("initialize response missing %q", want)
		}
	}
	if !strings.Contains(string(rawInit), `"title":"izone 个人博客管理 MCP 服务"`) {
		t.Errorf("initialize serverInfo missing title: %s", rawInit)
	}

	// tools/list: readonly can see overview + list/get/submit feedback, not update/delete; annotations and strict schema are present.
	listResp := mcpFeedbackCall(t, h, tokenA, "tools/list", map[string]any{}, nil)
	rawList := listResp.raw
	var listed struct {
		Result struct {
			Tools []struct {
				Name        string         `json:"name"`
				Description string         `json:"description"`
				InputSchema map[string]any `json:"inputSchema"`
				Annotations map[string]any `json:"annotations"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rawList, &listed); err != nil {
		t.Fatalf("decode tools/list: %v", err)
	}
	toolByName := map[string]struct {
		Description string
		InputSchema map[string]any
		Annotations map[string]any
	}{}
	for _, tool := range listed.Result.Tools {
		toolByName[tool.Name] = struct {
			Description string
			InputSchema map[string]any
			Annotations map[string]any
		}{tool.Description, tool.InputSchema, tool.Annotations}
	}
	for _, want := range []string{"get_overview", "list_feedback", "get_feedback", "submit_feedback"} {
		if _, ok := toolByName[want]; !ok {
			t.Errorf("readonly tools/list missing %s", want)
		}
	}
	for _, hidden := range []string{"update_feedback", "delete_feedback"} {
		if _, ok := toolByName[hidden]; ok {
			t.Errorf("readonly tools/list should not expose %s", hidden)
		}
	}
	submitTool := toolByName["submit_feedback"]
	if submitTool.Annotations["readOnlyHint"] != false || submitTool.Annotations["destructiveHint"] != false || submitTool.Annotations["openWorldHint"] != false {
		t.Errorf("submit_feedback annotations = %#v", submitTool.Annotations)
	}
	if submitTool.InputSchema["additionalProperties"] != false {
		t.Errorf("submit_feedback inputSchema should be strict: %#v", submitTool.InputSchema)
	}
	for _, want := range []string{"描述不符", "参数歧义", "错误信息不清", "能力缺失", "运行时报错", "其他", "priority", "list_feedback"} {
		if !strings.Contains(submitTool.Description, want) {
			t.Errorf("submit_feedback description missing %q", want)
		}
	}

	adminList := mcpFeedbackCall(t, h, adminToken, "tools/list", map[string]any{}, nil)
	if !strings.Contains(string(adminList.raw), "delete_feedback") {
		t.Errorf("admin tools/list missing delete_feedback")
	}

	// Overview for readonly token.
	overview := decodeMCPMap(t, mcpFeedbackTool(t, h, tokenA, "get_overview", map[string]any{}, nil))
	if overview["platform_version"] == "" || overview["available_tool_count"].(float64) < 30 {
		t.Errorf("unexpected overview: %#v", overview)
	}
	overviewFeedback, _ := overview["feedback"].(map[string]any)
	if overviewFeedback["list_tool"] != "list_feedback" || overviewFeedback["submit_tool"] != "submit_feedback" {
		t.Errorf("overview feedback entry = %#v", overviewFeedback)
	}

	// Validation errors are structured and do not recursively advertise feedback on feedback tools.
	badCategory := mcpFeedbackTool(t, h, tokenA, "submit_feedback", map[string]any{
		"category": "bad", "title": "x", "detail": "x",
	}, nil)
	if !badCategory.Result.IsError || badCategory.Result.StructuredContent == nil {
		t.Fatalf("bad category should fail with structured error: %+v", badCategory)
	}
	errObj := badCategory.Result.StructuredContent["error"].(map[string]any)
	if errObj["code"] != "invalid_arguments" || strings.Contains(errObj["hint"].(string), "submit_feedback 提交反馈") {
		t.Errorf("bad category error = %#v", errObj)
	}
	badOther := mcpFeedbackTool(t, h, tokenA, "submit_feedback", map[string]any{
		"category": "other", "title": "other feedback", "detail": "   ",
	}, nil)
	if !badOther.Result.IsError || !strings.Contains(firstText(badOther), "详情") {
		t.Errorf("other category with empty detail should fail: %s", firstText(badOther))
	}
	badToken := mcpFeedbackTool(t, h, tokenA, "submit_feedback", map[string]any{
		"category": "runtime_error", "title": "secret", "detail": "failed with izt_abcdefghijklmnopqrstuvwx12345678",
	}, nil)
	if !badToken.Result.IsError || !strings.Contains(firstText(badToken), "敏感值") {
		t.Errorf("token-like content should be rejected: %s", firstText(badToken))
	}

	// Normal tool errors include a feedback hint; feedback tools do not get recursive hints.
	normalErr := mcpFeedbackTool(t, h, tokenA, "get_category", map[string]any{"id": 999999}, nil)
	if !normalErr.Result.IsError || normalErr.Result.StructuredContent == nil {
		t.Fatalf("get_category missing should return structured error: %+v", normalErr)
	}
	normalErrObj := normalErr.Result.StructuredContent["error"].(map[string]any)
	if normalErrObj["code"] != "not_found" || !strings.Contains(normalErrObj["hint"].(string), "list_feedback") || !strings.Contains(firstText(normalErr), "submit_feedback") {
		t.Errorf("normal error hint = %#v text=%s", normalErrObj, firstText(normalErr))
	}

	// Submit with readonly token A and custom client metadata; receives Agent-safe view and structuredContent.
	headersA := map[string]string{
		"User-Agent": "TestAgent/2.0", "X-MCP-Client-Name": "test-agent", "X-MCP-Client-Version": "2.0",
		"X-Forwarded-For": "203.0.113.9",
	}
	submitArgs := map[string]any{
		"category": "param_ambiguity", "priority": "high", "tool_name": "list_articles",
		"title": "分类参数说明不清", "detail": "page_size 的默认值与最大值在描述中不一致", "suggestion": "统一说明默认值与上限",
		"idempotency_key": "retry-1",
	}
	submitResp := mcpFeedbackTool(t, h, tokenA, "submit_feedback", submitArgs, headersA)
	submitted := decodeMCPMap(t, submitResp)
	if submitted["id"].(float64) <= 0 || submitted["status"] != "open" || submitted["idempotent_replay"] != false || submitResp.Result.StructuredContent == nil {
		t.Fatalf("unexpected submit result: %#v structured=%#v", submitted, submitResp.Result.StructuredContent)
	}
	if _, ok := submitted["token_name"]; ok {
		t.Errorf("submit result must not expose token context: %#v", submitted)
	}
	fbView, _ := submitted["feedback"].(map[string]any)
	for _, secretKey := range []string{"submitter_user_id", "token_id", "token_name", "client_ip", "client_user_agent", "platform_version"} {
		if _, ok := fbView[secretKey]; ok {
			t.Errorf("agent feedback view leaks %s", secretKey)
		}
	}
	firstID := int64(submitted["id"].(float64))
	// Same idempotency key and credential replays the same record.
	replay := decodeMCPMap(t, mcpFeedbackTool(t, h, tokenA, "submit_feedback", submitArgs, headersA))
	if int64(replay["id"].(float64)) != firstID || replay["idempotent_replay"] != true {
		t.Errorf("idempotent replay mismatch: %#v", replay)
	}
	// Same key on a different credential creates a separate record.
	otherReplay := decodeMCPMap(t, mcpFeedbackTool(t, h, tokenB, "submit_feedback", submitArgs, nil))
	if int64(otherReplay["id"].(float64)) == firstID || otherReplay["idempotent_replay"] != false {
		t.Errorf("other credential with same idempotency key should create new feedback: %#v", otherReplay)
	}
	// A second feedback from token B.
	submittedB2 := decodeMCPMap(t, mcpFeedbackTool(t, h, tokenB, "submit_feedback", map[string]any{
		"category": "other", "priority": "low", "title": "第二个反馈", "detail": "分类能力缺失说明",
	}, nil))
	secondID := int64(submittedB2["id"].(float64))

	// Stored context snapshot includes submitter/credential/client/IP/platform version.
	stored, err := st.GetFeedback(firstID)
	if err != nil || stored == nil {
		t.Fatalf("get stored feedback: %v %v", stored, err)
	}
	if stored.TokenID != tokenAItem.ID || stored.TokenName != "agent-a" || stored.TokenRole != "readonly" ||
		stored.ClientName != "test-agent" || stored.ClientVersion != "2.0" ||
		stored.ClientUserAgent != "TestAgent/2.0" || stored.ClientIP != "203.0.113.9" ||
		stored.PlatformVersion == "" || stored.SubmitterUsername == "" || stored.SubmitterRole != "readonly" {
		t.Errorf("stored context snapshot = %+v", stored)
	}

	// list/get feedback: filters, pagination, is_mine and no internal context fields.
	listA := decodeMCPMap(t, mcpFeedbackTool(t, h, tokenA, "list_feedback", map[string]any{"only_mine": true}, nil))
	itemsA, _ := listA["items"].([]any)
	if len(itemsA) != 1 || int64(listA["total"].(float64)) != 1 {
		t.Fatalf("only_mine list = %#v", listA)
	}
	itemA := itemsA[0].(map[string]any)
	if itemA["is_mine"] != true || itemA["id"].(float64) != float64(firstID) {
		t.Errorf("only_mine item = %#v", itemA)
	}
	for _, hiddenKey := range []string{"token_name", "token_id", "client_ip", "client_user_agent", "submitter_user_id", "platform_version"} {
		if _, ok := itemA[hiddenKey]; ok {
			t.Errorf("list item leaks %s", hiddenKey)
		}
	}
	listAllB := decodeMCPMap(t, mcpFeedbackTool(t, h, tokenB, "list_feedback", map[string]any{"query": "分类", "tool_name": "list_articles", "category": "param_ambiguity", "priority": "high", "status": "open"}, nil))
	if int64(listAllB["total"].(float64)) != 2 {
		t.Errorf("filtered list total = %v", listAllB["total"])
	}
	listBOnly := decodeMCPMap(t, mcpFeedbackTool(t, h, tokenB, "list_feedback", map[string]any{"only_mine": true}, nil))
	if int64(listBOnly["total"].(float64)) != 2 {
		t.Errorf("token B only_mine total = %v", listBOnly["total"])
	}
	getA := decodeMCPMap(t, mcpFeedbackTool(t, h, tokenA, "get_feedback", map[string]any{"id": firstID}, nil))
	if getA["is_mine"] != true || getA["resolution_note"] != "" {
		t.Errorf("get_feedback = %#v", getA)
	}
	missing := mcpFeedbackTool(t, h, tokenA, "get_feedback", map[string]any{"id": 999999}, nil)
	if !missing.Result.IsError || missing.Result.StructuredContent["error"].(map[string]any)["code"] != "not_found" {
		t.Errorf("missing get_feedback = %+v", missing)
	}

	// Readonly token cannot update/delete via MCP.
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"update_feedback", map[string]any{"id": firstID, "status": "in_progress"}},
		{"delete_feedback", map[string]any{"id": firstID}},
	} {
		resp := mcpFeedbackTool(t, h, tokenA, tc.name, tc.args, nil)
		if resp.Error == nil || resp.Error.Code != -32003 {
			t.Errorf("readonly %s should return -32003: %+v", tc.name, resp)
		}
	}

	// Admin token updates status/note; omitted fields preserved; audit written without detail content.
	updated := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "update_feedback", map[string]any{"id": firstID, "status": "in_progress", "resolution_note": "已定位，准备修复说明"}, nil))
	if updated["status"] != "in_progress" || updated["resolution_note"] != "已定位，准备修复说明" {
		t.Errorf("update_feedback = %#v", updated)
	}
	updated2 := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "update_feedback", map[string]any{"id": firstID, "status": "resolved"}, nil))
	if updated2["status"] != "resolved" || updated2["resolution_note"] != "已定位，准备修复说明" {
		t.Errorf("partial update_feedback = %#v", updated2)
	}
	audits, err := st.ListFeedbackAuditLogs(firstID)
	if err != nil || len(audits) != 2 {
		t.Fatalf("audit logs = %+v err=%v", audits, err)
	}
	for _, a := range audits {
		if a.Action != "update" || !strings.Contains(a.Summary, "参数歧义") || strings.Contains(a.Summary, "page_size") {
			t.Errorf("unexpected update audit: %+v", a)
		}
	}
	if !strings.Contains(audits[1].Summary, "resolved") && !strings.Contains(audits[1].Summary, "已解决") {
		t.Errorf("update audit summary missing resolved status: %+v", audits[1])
	}

	// Admin REST list requires admin role even for GET, and exposes full context.
	if rec := doRequest(h, http.MethodGet, "/api/v1/admin/feedback", "", tokenA); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly REST feedback list status = %d, want 403 body=%s", rec.Code, rec.Body.String())
	}
	rec := doRequest(h, http.MethodGet, "/api/v1/admin/feedback?status=resolved&category=param_ambiguity&priority=high&q=分类", "", adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin REST feedback list status = %d body=%s", rec.Code, rec.Body.String())
	}
	var adminPage struct {
		Items []store.Feedback `json:"items"`
		Total int              `json:"total"`
		Page  int              `json:"page"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &adminPage); err != nil || adminPage.Total != 1 || len(adminPage.Items) != 1 {
		t.Fatalf("admin feedback list = %+v err=%v", adminPage, err)
	}
	if adminPage.Items[0].TokenName != "agent-a" || adminPage.Items[0].ClientIP != "203.0.113.9" || adminPage.Items[0].PlatformVersion == "" {
		t.Errorf("admin feedback context missing: %+v", adminPage.Items[0])
	}
	rec = doRequest(h, http.MethodGet, fmt.Sprintf("/api/v1/admin/feedback/%d", firstID), "", adminToken)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "已定位，准备修复说明") {
		t.Fatalf("admin feedback detail status=%d body=%s", rec.Code, rec.Body.String())
	}
	// Admin REST update with omitted status preserves it; empty resolution_note clears it.
	rec = doRequest(h, http.MethodPut, fmt.Sprintf("/api/v1/admin/feedback/%d", firstID), `{"resolution_note":""}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin feedback update status=%d body=%s", rec.Code, rec.Body.String())
	}
	var restUpdated store.Feedback
	if err := json.Unmarshal(rec.Body.Bytes(), &restUpdated); err != nil || restUpdated.Status != "resolved" || restUpdated.ResolutionNote != "" {
		t.Errorf("admin feedback partial update = %+v err=%v", restUpdated, err)
	}
	// Admin browser cookie auth also works for admin feedback endpoints.
	login := doRequest(h, http.MethodPost, "/api/v1/admin/login", `{"username":"admin","password":"pass"}`, "")
	if login.Code != http.StatusOK {
		t.Fatalf("admin login status=%d body=%s", login.Code, login.Body.String())
	}
	cookieReq := httptest.NewRequest(http.MethodGet, "/api/v1/admin/feedback", nil)
	for _, c := range login.Result().Cookies() {
		cookieReq.AddCookie(c)
	}
	cookieRec := httptest.NewRecorder()
	h.ServeHTTP(cookieRec, cookieReq)
	if cookieRec.Code != http.StatusOK {
		t.Fatalf("cookie admin feedback list status=%d body=%s", cookieRec.Code, cookieRec.Body.String())
	}

	// Single delete via admin REST writes audit; repeat returns 404.
	if rec := doRequest(h, http.MethodDelete, fmt.Sprintf("/api/v1/admin/feedback/%d", firstID), "", tokenA); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly delete status = %d, want 403", rec.Code)
	}
	if rec := doRequest(h, http.MethodDelete, fmt.Sprintf("/api/v1/admin/feedback/%d", firstID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("admin delete status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := doRequest(h, http.MethodDelete, fmt.Sprintf("/api/v1/admin/feedback/%d", firstID), "", adminToken); rec.Code != http.StatusNotFound {
		t.Fatalf("second delete status = %d, want 404", rec.Code)
	}
	allAudits, err := st.ListFeedbackAuditLogs(firstID)
	if err != nil || len(allAudits) != 4 {
		t.Fatalf("audits after delete = %+v err=%v", allAudits, err)
	}
	if allAudits[len(allAudits)-1].Action != "delete" || !strings.Contains(allAudits[len(allAudits)-1].Summary, "参数歧义") || !strings.Contains(allAudits[len(allAudits)-1].Summary, "已解决") {
		t.Errorf("delete audit = %+v", allAudits[len(allAudits)-1])
	}
	if strings.Contains(allAudits[len(allAudits)-1].Summary, "page_size") {
		t.Errorf("delete audit should not include feedback detail")
	}

	// Batch delete: server dedups IDs, deletes existing records, reports missing IDs, audits each deleted record.
	batchIDs := []int64{secondID, secondID, int64(otherReplay["id"].(float64)), 999999}
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/feedback/batch-delete", fmt.Sprintf(`{"ids":[%d,%d,%d,999999]}`, batchIDs[0], batchIDs[1], batchIDs[2]), adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("batch delete status=%d body=%s", rec.Code, rec.Body.String())
	}
	var batchResp struct {
		Deleted    int     `json:"deleted"`
		DeletedIDs []int64 `json:"deleted_ids"`
		MissingIDs []int64 `json:"missing_ids"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &batchResp); err != nil || batchResp.Deleted != 2 || len(batchResp.DeletedIDs) != 2 || len(batchResp.MissingIDs) != 1 || batchResp.MissingIDs[0] != 999999 {
		t.Errorf("batch delete response = %+v err=%v", batchResp, err)
	}
	for _, id := range []int64{secondID, int64(otherReplay["id"].(float64))} {
		logs, _ := st.ListFeedbackAuditLogs(id)
		if len(logs) != 1 || logs[0].Action != "delete" {
			t.Errorf("batch delete audit for %d = %+v", id, logs)
		}
	}
	// Batch delete limit: >100 IDs rejected.
	ids := make([]string, 101)
	for i := range ids {
		ids[i] = fmt.Sprintf("%d", i+1)
	}
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/feedback/batch-delete", `{"ids":[`+strings.Join(ids, ",")+`]}`, adminToken)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("oversized batch delete status = %d body=%s", rec.Code, rec.Body.String())
	}

	// MCP delete by admin works; readonly hidden.
	extra := decodeMCPMap(t, mcpFeedbackTool(t, h, tokenB, "submit_feedback", map[string]any{"category": "error_unclear", "title": "错误信息不清", "detail": "错误提示不明确"}, nil))
	extraID := int64(extra["id"].(float64))
	if resp := mcpFeedbackTool(t, h, adminToken, "delete_feedback", map[string]any{"id": extraID}, nil); resp.Result.IsError {
		t.Fatalf("admin MCP delete_feedback failed: %s", firstText(resp))
	}
	if resp := mcpFeedbackTool(t, h, adminToken, "delete_feedback", map[string]any{"id": extraID}, nil); !resp.Result.IsError || resp.Result.StructuredContent["error"].(map[string]any)["code"] != "not_found" {
		t.Errorf("missing MCP delete_feedback = %+v", resp)
	}

	// Expired token cannot submit feedback.
	past := time.Now().Add(-time.Hour)
	expired, _, _ := st.CreateAPIToken("expired-agent", store.TokenRoleReadonly, &past)
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+expired)
	expRec := httptest.NewRecorder()
	h.ServeHTTP(expRec, req)
	if expRec.Code != http.StatusUnauthorized {
		t.Errorf("expired token MCP status = %d, want 401", expRec.Code)
	}
}

func TestFeedbackMigrationIsEmbedded(t *testing.T) {
	// setupTestServer runs database.Open which applies embedded migrations including 018.
	st, _, _ := setupTestServer(t)
	for _, table := range []string{"agent_feedback", "audit_logs"} {
		var name string
		if err := st.DB.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&name); err != nil || name != table {
			t.Fatalf("%s table missing: name=%q err=%v", table, name, err)
		}
	}
}
