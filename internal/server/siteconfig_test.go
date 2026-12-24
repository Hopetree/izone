package server_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Hopetree/izone/internal/store"
)

func TestRemovedSiteConfigFields(t *testing.T) {
	st, _, h := setupTestServer(t)
	removed := []string{"site_cnzz_protocol", "site_la51_protocol", "site_verification"}
	legacy := map[string]any{
		"site_logo_name":     "LegacyName",
		"site_cnzz_protocol": "<script>cnzz</script>",
		"site_la51_protocol": "<script>51la</script>",
		"site_verification":  `<meta name="verify" content="x">`,
	}
	if err := st.SaveSiteConfig(legacy); err != nil {
		t.Fatalf("seed legacy config: %v", err)
	}

	// Public config must ignore legacy removed keys, while keeping valid fields.
	rec := doRequest(h, http.MethodGet, "/api/v1/site/config", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("public site config status = %d body=%s", rec.Code, rec.Body.String())
	}
	for _, key := range removed {
		if strings.Contains(rec.Body.String(), key) {
			t.Fatalf("public site config still exposes %s: %s", key, rec.Body.String())
		}
	}
	if !strings.Contains(rec.Body.String(), "LegacyName") {
		t.Fatalf("public site config lost valid legacy value: %s", rec.Body.String())
	}

	adminToken, _, err := st.CreateAPIToken("site-config-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}

	// Admin read must also omit removed keys.
	rec = doRequest(h, http.MethodGet, "/api/v1/admin/site-config", "", adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin site config status = %d body=%s", rec.Code, rec.Body.String())
	}
	for _, key := range removed {
		if strings.Contains(rec.Body.String(), key) {
			t.Fatalf("admin site config still exposes %s: %s", key, rec.Body.String())
		}
	}

	// Admin update ignores removed keys and persists valid fields.
	payload := `{"site_logo_name":"UpdatedName","site_cnzz_protocol":"x","site_la51_protocol":"y","site_verification":"z"}`
	rec = doRequest(h, http.MethodPut, "/api/v1/admin/site-config", payload, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin update site config status = %d body=%s", rec.Code, rec.Body.String())
	}
	raw, err := st.SiteConfig()
	if err != nil {
		t.Fatalf("read stored config: %v", err)
	}
	for _, key := range removed {
		if _, ok := raw[key]; ok {
			t.Fatalf("stored config still contains removed key %s", key)
		}
	}
	if raw["site_logo_name"] != "UpdatedName" {
		t.Fatalf("valid config field not saved: %#v", raw)
	}

	// MCP get/update site config schema and result must also omit removed keys.
	rec = doRequest(h, http.MethodPost, "/mcp", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("MCP tools/list status = %d body=%s", rec.Code, rec.Body.String())
	}
	var toolsResp struct {
		Result struct {
			Tools []struct {
				Name        string         `json:"name"`
				InputSchema map[string]any `json:"inputSchema"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &toolsResp); err != nil {
		t.Fatalf("decode tools/list: %v", err)
	}
	for _, tool := range toolsResp.Result.Tools {
		if tool.Name != "update_site_config" {
			continue
		}
		props, _ := tool.InputSchema["properties"].(map[string]any)
		for _, key := range removed {
			if _, ok := props[key]; ok {
				t.Fatalf("update_site_config schema still includes %s", key)
			}
		}
	}

	call := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"update_site_config","arguments":{"site_logo_name":"MCPName","site_cnzz_protocol":"x","site_la51_protocol":"y","site_verification":"z"}}}`
	rec = doRequest(h, http.MethodPost, "/mcp", call, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("MCP update_site_config status = %d body=%s", rec.Code, rec.Body.String())
	}
	var callResp struct {
		Result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &callResp); err != nil || callResp.Result.IsError || len(callResp.Result.Content) == 0 {
		t.Fatalf("MCP update_site_config failed: %s err=%v", rec.Body.String(), err)
	}
	for _, key := range removed {
		if strings.Contains(callResp.Result.Content[0].Text, key) {
			t.Fatalf("MCP update_site_config result still includes %s: %s", key, callResp.Result.Content[0].Text)
		}
	}
	if !strings.Contains(callResp.Result.Content[0].Text, "MCPName") {
		t.Fatalf("MCP update_site_config did not save valid field: %s", callResp.Result.Content[0].Text)
	}
}

func TestSiteNavEnabledConfig(t *testing.T) {
	st, _, h := setupTestServer(t)
	if err := st.SaveSiteConfig(map[string]any{"site_logo_name": "KeepName"}); err != nil {
		t.Fatalf("seed site config: %v", err)
	}

	readPublic := func() map[string]any {
		t.Helper()
		rec := doRequest(h, http.MethodGet, "/api/v1/site/config", "", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("public site config status = %d body=%s", rec.Code, rec.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode public site config: %v", err)
		}
		return out
	}

	cfg := readPublic()
	if v, ok := cfg["site_nav_enabled"].(bool); !ok || !v {
		t.Fatalf("default site_nav_enabled = %#v, want true", cfg["site_nav_enabled"])
	}

	adminToken, _, err := st.CreateAPIToken("nav-config-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	// Partial update merges with stored config and toggles only menu visibility.
	rec := doRequest(h, http.MethodPut, "/api/v1/admin/site-config", `{"site_nav_enabled":false}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("update site_nav_enabled status = %d body=%s", rec.Code, rec.Body.String())
	}
	raw, err := st.SiteConfig()
	if err != nil {
		t.Fatalf("read stored config: %v", err)
	}
	if raw["site_logo_name"] != "KeepName" {
		t.Fatalf("partial site config update lost existing field: %#v", raw)
	}
	if v, ok := raw["site_nav_enabled"].(bool); !ok || v {
		t.Fatalf("stored site_nav_enabled = %#v, want false", raw["site_nav_enabled"])
	}
	cfg = readPublic()
	if v, ok := cfg["site_nav_enabled"].(bool); !ok || v {
		t.Fatalf("public site_nav_enabled after disable = %#v, want false", cfg["site_nav_enabled"])
	}
	// Disabling menu must not affect public navigation page/data API.
	rec = doRequest(h, http.MethodGet, "/api/v1/navigation", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("navigation API should remain accessible when menu disabled: status=%d body=%s", rec.Code, rec.Body.String())
	}

	// MCP update_site_config also supports the boolean field.
	call := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"update_site_config","arguments":{"site_nav_enabled":true}}}`
	rec = doRequest(h, http.MethodPost, "/mcp", call, adminToken)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), `"isError":true`) {
		t.Fatalf("MCP update site_nav_enabled failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
	cfg = readPublic()
	if v, ok := cfg["site_nav_enabled"].(bool); !ok || !v {
		t.Fatalf("public site_nav_enabled after MCP enable = %#v, want true", cfg["site_nav_enabled"])
	}
}
func TestSiteEvolutionEnabledConfig(t *testing.T) {
	st, _, h := setupTestServer(t)
	readPublic := func() map[string]any {
		t.Helper()
		rec := doRequest(h, http.MethodGet, "/api/v1/site/config", "", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("public site config status = %d body=%s", rec.Code, rec.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode public site config: %v", err)
		}
		return out
	}
	cfg := readPublic()
	if v, ok := cfg["site_evolution_enabled"].(bool); !ok || !v {
		t.Fatalf("default site_evolution_enabled = %#v, want true", cfg["site_evolution_enabled"])
	}
	adminToken, _, err := st.CreateAPIToken("evolution-config-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/site-config", `{"site_evolution_enabled":false}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update site_evolution_enabled status = %d body=%s", rec.Code, rec.Body.String())
	}
	raw, err := st.SiteConfig()
	if err != nil {
		t.Fatalf("read stored config: %v", err)
	}
	if v, ok := raw["site_evolution_enabled"].(bool); !ok || v {
		t.Fatalf("stored site_evolution_enabled = %#v, want false", raw["site_evolution_enabled"])
	}
	cfg = readPublic()
	if v, ok := cfg["site_evolution_enabled"].(bool); !ok || v {
		t.Fatalf("public site_evolution_enabled after disable = %#v, want false", cfg["site_evolution_enabled"])
	}
	// UI switch must not affect public works data API or admin CRUD.
	if rec := doRequest(h, http.MethodGet, "/api/v1/evolution-works", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("evolution works API should remain accessible when page disabled: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := doRequest(h, http.MethodGet, "/api/v1/admin/evolution-works", "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("admin evolution works API should remain accessible when page disabled: status=%d body=%s", rec.Code, rec.Body.String())
	}
	call := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"update_site_config","arguments":{"site_evolution_enabled":true}}}`
	rec := doRequest(h, http.MethodPost, "/mcp", call, adminToken)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), `"isError":true`) {
		t.Fatalf("MCP update site_evolution_enabled failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
	cfg = readPublic()
	if v, ok := cfg["site_evolution_enabled"].(bool); !ok || !v {
		t.Fatalf("public site_evolution_enabled after MCP enable = %#v, want true", cfg["site_evolution_enabled"])
	}
}
