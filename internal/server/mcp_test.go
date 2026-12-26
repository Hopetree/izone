package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Hopetree/izone/internal/config"
	"github.com/Hopetree/izone/internal/database"
	"github.com/Hopetree/izone/internal/server"
	"github.com/Hopetree/izone/internal/store"
)

func setupTestServer(t *testing.T) (*store.Store, *server.Server, http.Handler) {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	st := store.New(db)
	if _, err := st.EnsureAdmin("admin", "pass"); err != nil {
		t.Fatalf("ensure admin: %v", err)
	}
	cfg := config.Config{SiteURL: "http://example.test", AdminUser: "admin", MediaDir: filepath.Join(t.TempDir(), "media")}
	srv := server.New(cfg, st, fstest.MapFS{
		"assets/keep": &fstest.MapFile{Data: []byte("x")},
		"index.html":  &fstest.MapFile{Data: []byte(`<!doctype html><html lang="zh-CN"><head><title>TendCode</title></head><body><div id="app"></div></body></html>`)},
	}, fstest.MapFS{})
	t.Cleanup(srv.Close)
	return st, srv, srv.Handler()
}

func doRequest(h http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestMCPTokenRolesFilteringAndAuth(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("admin-token", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	readonlyToken, _, err := st.CreateAPIToken("readonly-token", store.TokenRoleReadonly, nil)
	if err != nil {
		t.Fatalf("create readonly token: %v", err)
	}
	past := store.NowDateTime().Add(-time.Hour)
	expiredToken, _, err := st.CreateAPIToken("expired-token", store.TokenRoleAdmin, &past)
	if err != nil {
		t.Fatalf("create expired token: %v", err)
	}

	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	if rec := doRequest(h, http.MethodPost, "/mcp", ping, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d, want 401", rec.Code)
	}
	if rec := doRequest(h, http.MethodPost, "/mcp", ping, "izt_invalid"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("invalid token status = %d, want 401", rec.Code)
	}
	if rec := doRequest(h, http.MethodPost, "/mcp", ping, expiredToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expired token status = %d, want 401", rec.Code)
	}

	// Readonly token: initialize + filtered tools/list (28 read-only tools).
	initBody := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`
	rec := doRequest(h, http.MethodPost, "/mcp", initBody, readonlyToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("initialize status = %d body=%s", rec.Code, rec.Body.String())
	}
	var initResp struct {
		Result struct {
			ProtocolVersion string         `json:"protocolVersion"`
			Capabilities    map[string]any `json:"capabilities"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &initResp); err != nil {
		t.Fatalf("decode initialize: %v", err)
	}
	if initResp.Result.ProtocolVersion != "2025-03-26" || initResp.Result.Capabilities["tools"] == nil {
		t.Fatalf("unexpected initialize result: %+v", initResp.Result)
	}

	countTools := func(token string) int {
		rec := doRequest(h, http.MethodPost, "/mcp", `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`, token)
		var resp struct {
			Result struct {
				Tools []struct {
					Name string `json:"name"`
				} `json:"tools"`
			} `json:"result"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode tools/list: %v", err)
		}
		return len(resp.Result.Tools)
	}
	if n := countTools(readonlyToken); n != 34 {
		t.Fatalf("readonly tools count = %d, want 34", n)
	}
	if n := countTools(adminToken); n != 76 {
		t.Fatalf("admin tools count = %d, want 76", n)
	}

	// Notification returns 202 without body.
	rec = doRequest(h, http.MethodPost, "/mcp", `{"jsonrpc":"2.0","method":"notifications/initialized"}`, readonlyToken)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("notification status = %d, want 202", rec.Code)
	}

	// Readonly token can call read-only tool but not write tool.
	rec = doRequest(h, http.MethodPost, "/mcp", `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"list_categories","arguments":{}}}`, readonlyToken)
	var callResp struct {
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
	if err := json.Unmarshal(rec.Body.Bytes(), &callResp); err != nil || callResp.Result.IsError || callResp.Error != nil {
		t.Fatalf("readonly read tool failed: %s err=%v", rec.Body.String(), err)
	}
	rec = doRequest(h, http.MethodPost, "/mcp", `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"create_category","arguments":{"name":"blocked"}}}`, readonlyToken)
	if err := json.Unmarshal(rec.Body.Bytes(), &callResp); err != nil || callResp.Error == nil || callResp.Error.Code != -32003 {
		t.Fatalf("readonly write tool should return -32003, got: %s err=%v", rec.Body.String(), err)
	}

	// Admin token can call write tools.
	rec = doRequest(h, http.MethodPost, "/mcp", `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"create_category","arguments":{"name":"MCP 测试分类","slug":"mcp-test-cat"}}}`, adminToken)
	if err := json.Unmarshal(rec.Body.Bytes(), &callResp); err != nil || callResp.Result.IsError {
		t.Fatalf("admin create_category failed: %s err=%v", rec.Body.String(), err)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal([]byte(callResp.Result.Content[0].Text), &created); err != nil || created.ID <= 0 {
		t.Fatalf("created category = %s, err=%v", callResp.Result.Content[0].Text, err)
	}
	rec = doRequest(h, http.MethodPost, "/mcp", `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"delete_category","arguments":{"id":`+jsonInt(created.ID)+`}}}`, adminToken)
	if err := json.Unmarshal(rec.Body.Bytes(), &callResp); err != nil || callResp.Result.IsError {
		t.Fatalf("admin delete_category failed: %s err=%v", rec.Body.String(), err)
	}
}

func TestRESTAPITokenAuthAndTokenManagement(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("admin-rest", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	readonlyToken, _, err := st.CreateAPIToken("readonly-rest", store.TokenRoleReadonly, nil)
	if err != nil {
		t.Fatalf("create readonly token: %v", err)
	}

	// Readonly token can read admin GET APIs.
	if rec := doRequest(h, http.MethodGet, "/api/v1/admin/categories", "", readonlyToken); rec.Code != http.StatusOK {
		t.Fatalf("readonly GET status = %d, want 200 body=%s", rec.Code, rec.Body.String())
	}
	// Readonly token cannot create resources.
	rec := doRequest(h, http.MethodPost, "/api/v1/admin/categories", `{"name":"token test"}`, readonlyToken)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("readonly POST status = %d, want 403", rec.Code)
	}
	// Readonly token can call non-mutating markdown preview.
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/markdown/preview", `{"body":"# hi"}`, readonlyToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("readonly preview status = %d, want 200", rec.Code)
	}
	// Readonly token cannot manage tokens.
	if rec := doRequest(h, http.MethodGet, "/api/v1/admin/tokens", "", readonlyToken); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly token list status = %d, want 403", rec.Code)
	}

	// Admin token can create and delete a category.
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/categories", `{"name":"token test","slug":"token-test"}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin POST status = %d, want 200 body=%s", rec.Code, rec.Body.String())
	}
	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil || created.ID <= 0 {
		t.Fatalf("decode created category: %s err=%v", rec.Body.String(), err)
	}
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/categories/"+jsonInt(created.ID), "", readonlyToken); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly DELETE status = %d, want 403", rec.Code)
	}
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/categories/"+jsonInt(created.ID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("admin DELETE status = %d, want 200", rec.Code)
	}

	// Admin token can manage tokens with custom expiry.
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/tokens", `{"name":"临时只读","role":"readonly","expires_in_days":7}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("create token HTTP status = %d body=%s", rec.Code, rec.Body.String())
	}
	var tokenResp struct {
		Token string         `json:"token"`
		Item  store.APIToken `json:"item"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &tokenResp); err != nil || !strings.HasPrefix(tokenResp.Token, "izt_") || tokenResp.Item.ExpiresAt == nil {
		t.Fatalf("unexpected create token response: %s err=%v", rec.Body.String(), err)
	}
	// New token works for readonly requests.
	if rec := doRequest(h, http.MethodGet, "/api/v1/admin/categories", "", tokenResp.Token); rec.Code != http.StatusOK {
		t.Fatalf("new token GET status = %d, want 200", rec.Code)
	}
	// Rotate: old token is invalidated immediately and a new plaintext is returned.
	oldToken := tokenResp.Token
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/tokens/"+jsonInt(tokenResp.Item.ID)+"/rotate", `{}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("rotate token HTTP status = %d body=%s", rec.Code, rec.Body.String())
	}
	var rotated struct {
		Token string         `json:"token"`
		Item  store.APIToken `json:"item"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &rotated); err != nil || !strings.HasPrefix(rotated.Token, "izt_") || rotated.Token == oldToken || rotated.Item.TokenPrefix == tokenResp.Item.TokenPrefix {
		t.Fatalf("unexpected rotate response: %s err=%v", rec.Body.String(), err)
	}
	if rec := doRequest(h, http.MethodGet, "/api/v1/admin/categories", "", oldToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("old token after rotate status = %d, want 401", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/api/v1/admin/categories", "", rotated.Token); rec.Code != http.StatusOK {
		t.Fatalf("rotated token GET status = %d, want 200", rec.Code)
	}
	// Revoke: token stops working but record remains; revoked tokens cannot be rotated.
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/tokens/"+jsonInt(tokenResp.Item.ID)+"/revoke", `{}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("revoke token HTTP status = %d body=%s", rec.Code, rec.Body.String())
	}
	var revoked struct {
		Item store.APIToken `json:"item"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &revoked); err != nil || revoked.Item.RevokedAt == nil {
		t.Fatalf("unexpected revoke response: %s err=%v", rec.Body.String(), err)
	}
	if rec := doRequest(h, http.MethodGet, "/api/v1/admin/categories", "", rotated.Token); rec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked token GET status = %d, want 401", rec.Code)
	}
	if rec := doRequest(h, http.MethodPost, "/api/v1/admin/tokens/"+jsonInt(tokenResp.Item.ID)+"/rotate", `{}`, adminToken); rec.Code != http.StatusBadRequest {
		t.Fatalf("rotate revoked token status = %d, want 400", rec.Code)
	}
	// Delete it and verify deleting removes it.
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/tokens/"+jsonInt(tokenResp.Item.ID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("delete token HTTP status = %d, want 200", rec.Code)
	}
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/tokens/"+jsonInt(tokenResp.Item.ID), "", adminToken); rec.Code != http.StatusNotFound {
		t.Fatalf("delete missing token status = %d, want 404", rec.Code)
	}
	// Expired tokens cannot be rotated.
	past := store.NowDateTime().Add(-time.Hour)
	expiredToken, expiredItem, err := st.CreateAPIToken("expired-rotate", store.TokenRoleAdmin, &past)
	if err != nil {
		t.Fatalf("create expired token: %v", err)
	}
	if rec := doRequest(h, http.MethodGet, "/api/v1/admin/categories", "", expiredToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expired token GET status = %d, want 401", rec.Code)
	}
	if rec := doRequest(h, http.MethodPost, "/api/v1/admin/tokens/"+jsonInt(expiredItem.ID)+"/rotate", `{}`, adminToken); rec.Code != http.StatusBadRequest {
		t.Fatalf("rotate expired token status = %d, want 400", rec.Code)
	}
}

func jsonInt(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
