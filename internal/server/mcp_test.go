package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/Hopetree/izone/internal/config"
	"github.com/Hopetree/izone/internal/database"
	"github.com/Hopetree/izone/internal/server"
	"github.com/Hopetree/izone/internal/store"
)

func TestMCPAuthInitializeListAndToolCall(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "mcp.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	st := store.New(db)
	if _, err := st.EnsureAdmin("admin", "pass"); err != nil {
		t.Fatalf("ensure admin: %v", err)
	}
	cfg := config.Config{
		SiteURL:   "http://example.test",
		AdminUser: "admin",
		MCPToken:  "test-token",
	}
	srv := server.New(cfg, st, fstest.MapFS{"assets/keep": &fstest.MapFile{Data: []byte("x")}}, fstest.MapFS{})
	defer srv.Close()
	h := srv.Handler()

	call := func(body string, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// Unauthorized request is rejected.
	rec := call(`{"jsonrpc":"2.0","id":1,"method":"ping"}`, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d, want 401", rec.Code)
	}

	// Wrong token is rejected.
	rec = call(`{"jsonrpc":"2.0","id":1,"method":"ping"}`, "wrong")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong token status = %d, want 401", rec.Code)
	}

	// Initialize negotiates the requested protocol version.
	rec = call(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`, "test-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("initialize status = %d, body=%s", rec.Code, rec.Body.String())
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

	// Notification returns 202 without body.
	rec = call(`{"jsonrpc":"2.0","method":"notifications/initialized"}`, "test-token")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("notification status = %d, want 202", rec.Code)
	}

	// tools/list returns all tools.
	rec = call(`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`, "test-token")
	var listResp struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode tools/list: %v", err)
	}
	if len(listResp.Result.Tools) != 48 {
		t.Fatalf("tools count = %d, want 48", len(listResp.Result.Tools))
	}

	// Create a category via tools/call then delete it.
	rec = call(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"create_category","arguments":{"name":"MCP 测试分类","slug":"mcp-test-cat"}}}`, "test-token")
	var callResp struct {
		Result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &callResp); err != nil {
		t.Fatalf("decode tools/call: %v", err)
	}
	if callResp.Result.IsError {
		t.Fatalf("create_category failed: %+v", callResp.Result.Content)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal([]byte(callResp.Result.Content[0].Text), &created); err != nil || created.ID <= 0 {
		t.Fatalf("created category = %s, err=%v", callResp.Result.Content[0].Text, err)
	}
	rec = call(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"delete_category","arguments":{"id":`+jsonInt(created.ID)+`}}}`, "test-token")
	if err := json.Unmarshal(rec.Body.Bytes(), &callResp); err != nil || callResp.Result.IsError {
		t.Fatalf("delete_category failed: %s err=%v", rec.Body.String(), err)
	}

	// Unknown tool returns JSON-RPC error.
	rec = call(`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"unknown_tool","arguments":{}}}`, "test-token")
	var rpcErr struct {
		Error *struct {
			Code int `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &rpcErr); err != nil || rpcErr.Error == nil || rpcErr.Error.Code != -32602 {
		t.Fatalf("unexpected unknown tool response: %s err=%v", rec.Body.String(), err)
	}
}

func jsonInt(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
