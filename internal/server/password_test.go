package server_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Hopetree/izone/internal/store"
)

func TestAdminChangePasswordRESTAndMCP(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("pw-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	readonlyToken, _, err := st.CreateAPIToken("pw-readonly", store.TokenRoleReadonly, nil)
	if err != nil {
		t.Fatalf("create readonly token: %v", err)
	}

	// Readonly token cannot change the password.
	rec := doRequest(h, http.MethodPut, "/api/v1/admin/password", `{"current_password":"pass","new_password":"newpass123"}`, readonlyToken)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("readonly change password status = %d, want 403", rec.Code)
	}

	// Validation: wrong current password, short password, same password.
	rec = doRequest(h, http.MethodPut, "/api/v1/admin/password", `{"current_password":"wrong","new_password":"newpass123"}`, adminToken)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "当前密码不正确") {
		t.Fatalf("wrong current password status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodPut, "/api/v1/admin/password", `{"current_password":"pass","new_password":"short"}`, adminToken)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "至少需要 8 个字符") {
		t.Fatalf("short new password status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Successful REST password change.
	rec = doRequest(h, http.MethodPut, "/api/v1/admin/password", `{"current_password":"pass","new_password":"newpass123"}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("change password HTTP status = %d body=%s", rec.Code, rec.Body.String())
	}
	var okResp struct {
		OK bool `json:"ok"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &okResp); err != nil || !okResp.OK {
		t.Fatalf("unexpected change password response: %s err=%v", rec.Body.String(), err)
	}
	if rec := doRequest(h, http.MethodPost, "/api/v1/admin/login", `{"username":"admin","password":"pass"}`, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("old password login status = %d, want 401", rec.Code)
	}
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/login", `{"username":"admin","password":"newpass123"}`, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Set-Cookie"), "izone_admin=") {
		t.Fatalf("new password login status=%d cookie=%q", rec.Code, rec.Header().Get("Set-Cookie"))
	}
	rec = doRequest(h, http.MethodPut, "/api/v1/admin/password", `{"current_password":"newpass123","new_password":"newpass123"}`, adminToken)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "不能与当前密码相同") {
		t.Fatalf("same new password status=%d body=%s", rec.Code, rec.Body.String())
	}

	// MCP change_password works with admin token and is rejected for readonly token.
	mcpBody := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"change_password","arguments":{"current_password":"newpass123","new_password":"mcp-pass-456"}}}`
	rec = doRequest(h, http.MethodPost, "/mcp", mcpBody, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("MCP change_password status = %d body=%s", rec.Code, rec.Body.String())
	}
	var mcpResp struct {
		Result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
		Error *struct {
			Code int `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &mcpResp); err != nil || mcpResp.Error != nil || mcpResp.Result.IsError || len(mcpResp.Result.Content) == 0 {
		t.Fatalf("MCP change_password failed: %s err=%v", rec.Body.String(), err)
	}
	if rec := doRequest(h, http.MethodPost, "/api/v1/admin/login", `{"username":"admin","password":"newpass123"}`, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("pre-MCP password login status = %d, want 401", rec.Code)
	}
	if rec := doRequest(h, http.MethodPost, "/api/v1/admin/login", `{"username":"admin","password":"mcp-pass-456"}`, ""); rec.Code != http.StatusOK {
		t.Fatalf("MCP new password login status = %d, want 200", rec.Code)
	}

	rec = doRequest(h, http.MethodPost, "/mcp", mcpBody, readonlyToken)
	if err := json.Unmarshal(rec.Body.Bytes(), &mcpResp); err != nil || mcpResp.Error == nil || mcpResp.Error.Code != -32003 {
		t.Fatalf("readonly MCP change_password should return -32003, got %s err=%v", rec.Body.String(), err)
	}
}
