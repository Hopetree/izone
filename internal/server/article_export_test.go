package server_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Hopetree/izone/internal/store"
)

func TestArticleDetailRawMarkdown(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("raw-export-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}

	catRec := doRequest(h, http.MethodPost, "/api/v1/admin/categories", `{"name":"导出测试分类","slug":"raw-export-cat","description":"分类"}`, adminToken)
	catID := mustResponseID(t, catRec, "create category")

	markdown := "# 原文标题\n\n第一段 **加粗**。\n\n```go\nfmt.Println(\"hi\")\n```\n"
	payload, _ := json.Marshal(map[string]any{
		"title":       "Markdown 导出测试",
		"body":        markdown,
		"slug":        "raw-export-test",
		"category_id": catID,
		"is_publish":  true,
	})
	articleRec := doRequest(h, http.MethodPost, "/api/v1/admin/articles", string(payload), adminToken)
	mustResponseID(t, articleRec, "create article")

	// 普通详情请求不返回 Markdown 原文，避免增加页面加载体积。
	rec := doRequest(h, http.MethodGet, "/api/v1/articles/raw-export-test", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("article detail status = %d body=%s", rec.Code, rec.Body.String())
	}
	var normal map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &normal); err != nil {
		t.Fatalf("decode article detail: %v", err)
	}
	if _, exists := normal["body"]; exists {
		t.Fatalf("default article detail should omit body: %s", rec.Body.String())
	}
	bodyHTML, _ := normal["body_html"].(string)
	if !strings.Contains(bodyHTML, "原文标题") || !strings.Contains(bodyHTML, "<h1") {
		t.Fatalf("body_html missing rendered markdown: %s", bodyHTML)
	}

	// raw=1 返回原始 Markdown，供文章页导出 .md 文件。
	rec = doRequest(h, http.MethodGet, "/api/v1/articles/raw-export-test?raw=1", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("article raw status = %d body=%s", rec.Code, rec.Body.String())
	}
	var raw struct {
		Body     string `json:"body"`
		BodyHTML string `json:"body_html"`
		TOC      string `json:"toc"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode raw article detail: %v", err)
	}
	if raw.Body != markdown {
		t.Fatalf("raw body = %q, want %q", raw.Body, markdown)
	}
	if raw.BodyHTML == "" || raw.TOC == "" {
		t.Fatalf("raw article detail missing rendered fields: %+v", raw)
	}

	// 草稿文章不能通过公开原文接口读取。
	draftPayload, _ := json.Marshal(map[string]any{
		"title":       "Markdown 导出草稿",
		"body":        "# 草稿",
		"slug":        "raw-export-draft",
		"category_id": catID,
		"is_publish":  false,
	})
	draftRec := doRequest(h, http.MethodPost, "/api/v1/admin/articles", string(draftPayload), adminToken)
	mustResponseID(t, draftRec, "create draft article")
	if rec := doRequest(h, http.MethodGet, "/api/v1/articles/raw-export-draft?raw=1", "", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("draft raw status = %d, want 404", rec.Code)
	}
}
