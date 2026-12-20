package server_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Hopetree/izone/internal/store"
)

func TestArticleGuidelinesConfigAndTool(t *testing.T) {
	st, _, h := setupTestServer(t)

	// The embedded default is exposed by the public site config field.
	rec := doRequest(h, http.MethodGet, "/api/v1/site/config", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("public site config status = %d body=%s", rec.Code, rec.Body.String())
	}
	var configResp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &configResp); err != nil {
		t.Fatalf("decode site config: %v", err)
	}
	seed, _ := configResp["site_article_guidelines"].(string)
	if !strings.Contains(seed, "# izone 博客文章写文规范") || !strings.Contains(seed, "参考") {
		t.Fatalf("default guidelines missing expected content: %.120s", seed)
	}

	// Dedicated public endpoint returns field + purpose + precedence.
	rec = doRequest(h, http.MethodGet, "/api/v1/site/article-guidelines", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("article guidelines status = %d body=%s", rec.Code, rec.Body.String())
	}
	var guidelinesResp struct {
		SiteArticleGuidelines string `json:"site_article_guidelines"`
		Purpose               string `json:"purpose"`
		Precedence            string `json:"precedence"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &guidelinesResp); err != nil {
		t.Fatalf("decode article guidelines: %v", err)
	}
	if guidelinesResp.SiteArticleGuidelines != seed || guidelinesResp.Purpose == "" || !strings.Contains(guidelinesResp.Precedence, "用户") {
		t.Fatalf("unexpected article guidelines response: %+v", guidelinesResp)
	}

	readonlyToken, _, err := st.CreateAPIToken("guidelines-reader", store.TokenRoleReadonly, nil)
	if err != nil {
		t.Fatalf("create readonly token: %v", err)
	}
	adminToken, _, err := st.CreateAPIToken("guidelines-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}

	// MCP tool list exposes get_article_guidelines and points article tools at it.
	rec = doRequest(h, http.MethodPost, "/mcp", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`, readonlyToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("tools/list status = %d body=%s", rec.Code, rec.Body.String())
	}
	var toolsResp struct {
		Result struct {
			Tools []struct {
				Name        string `json:"name"`
				Description string `json:"description"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &toolsResp); err != nil {
		t.Fatalf("decode tools/list: %v", err)
	}
	foundGuidelines := false
	for _, tool := range toolsResp.Result.Tools {
		switch tool.Name {
		case "get_article_guidelines":
			foundGuidelines = true
		case "create_article", "update_article":
			if !strings.Contains(tool.Description, "get_article_guidelines") {
				t.Errorf("%s description does not reference get_article_guidelines: %s", tool.Name, tool.Description)
			}
		}
	}
	if !foundGuidelines {
		t.Fatalf("readonly tools/list missing get_article_guidelines")
	}

	// Readonly token can call get_article_guidelines.
	call := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"get_article_guidelines","arguments":{}}}`
	rec = doRequest(h, http.MethodPost, "/mcp", call, readonlyToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("get_article_guidelines status = %d body=%s", rec.Code, rec.Body.String())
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
		t.Fatalf("get_article_guidelines failed: %s err=%v", rec.Body.String(), err)
	}
	if !strings.Contains(callResp.Result.Content[0].Text, "site_article_guidelines") || !strings.Contains(callResp.Result.Content[0].Text, "precedence") {
		t.Fatalf("get_article_guidelines result missing fields: %s", callResp.Result.Content[0].Text)
	}

	// MCP update_site_config can update the field; the dedicated endpoint reflects it.
	updateCall := `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"update_site_config","arguments":{"site_article_guidelines":"自定义站点规范"}}}`
	rec = doRequest(h, http.MethodPost, "/mcp", updateCall, adminToken)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), `"isError":true`) {
		t.Fatalf("MCP update_site_config failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodGet, "/api/v1/site/article-guidelines", "", "")
	if err := json.Unmarshal(rec.Body.Bytes(), &guidelinesResp); err != nil {
		t.Fatalf("decode updated guidelines: %v", err)
	}
	if guidelinesResp.SiteArticleGuidelines != "自定义站点规范" {
		t.Fatalf("updated guidelines = %q", guidelinesResp.SiteArticleGuidelines)
	}

	// Admin REST update can replace and clear the field.
	rec = doRequest(h, http.MethodPut, "/api/v1/admin/site-config", `{"site_article_guidelines":"REST 规范"}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin update site config status = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodGet, "/api/v1/site/article-guidelines", "", "")
	if err := json.Unmarshal(rec.Body.Bytes(), &guidelinesResp); err != nil || guidelinesResp.SiteArticleGuidelines != "REST 规范" {
		t.Fatalf("REST updated guidelines = %+v err=%v", guidelinesResp, err)
	}
	rec = doRequest(h, http.MethodPut, "/api/v1/admin/site-config", `{"site_article_guidelines":""}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin clear site config status = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodGet, "/api/v1/site/article-guidelines", "", "")
	if err := json.Unmarshal(rec.Body.Bytes(), &guidelinesResp); err != nil || guidelinesResp.SiteArticleGuidelines != "" {
		t.Fatalf("cleared guidelines = %+v err=%v", guidelinesResp, err)
	}
}
