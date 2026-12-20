package server_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/Hopetree/izone/internal/store"
)

func TestNavigationPublicAndAdminCRUD(t *testing.T) {
	st, _, h := setupTestServer(t)

	// Empty public page initially.
	rec := doRequest(h, http.MethodGet, "/api/v1/navigation", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("public navigation status = %d body=%s", rec.Code, rec.Body.String())
	}
	var empty struct {
		Categories []store.NavCategoryWithLinks `json:"categories"`
		Total      int                          `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &empty); err != nil || empty.Total != 0 || len(empty.Categories) != 0 {
		t.Fatalf("empty navigation = %+v err=%v", empty, err)
	}

	adminToken, _, err := st.CreateAPIToken("nav-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	readonlyToken, _, err := st.CreateAPIToken("nav-reader", store.TokenRoleReadonly, nil)
	if err != nil {
		t.Fatalf("create readonly token: %v", err)
	}

	// Category validation.
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/nav-categories", `{"name":"","color":"red"}`, adminToken)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid category status = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/nav-categories", `{"name":"开发","color":"#38bdf8","description":"开发资源","sort_order":2,"is_show":true}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("create category status = %d body=%s", rec.Code, rec.Body.String())
	}
	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	devID := created.ID

	rec = doRequest(h, http.MethodPost, "/api/v1/admin/nav-categories", `{"name":"隐藏分类","color":"#f59e0b","sort_order":1,"is_show":false}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("create hidden category status = %d body=%s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	hiddenID := created.ID

	// Link validation and creation.
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/nav-links", `{"category_id":`+itoa(devID)+`,"name":"GitHub","url":"ftp://github.com"}`, adminToken)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid URL status = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/nav-links", `{"category_id":99999,"name":"坏分类","url":"https://example.com"}`, adminToken)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing category status = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/nav-links", `{"category_id":`+itoa(devID)+`,"name":"GitHub","url":"https://github.com","icon":"","description":"代码托管","is_pinned":true,"is_show":true,"sort_order":1}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("create link status = %d body=%s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	githubID := created.ID

	rec = doRequest(h, http.MethodPost, "/api/v1/admin/nav-links", `{"category_id":`+itoa(devID)+`,"name":"隐藏站点","url":"https://example.com","is_show":false,"sort_order":2}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("create hidden link status = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/nav-links", `{"category_id":`+itoa(hiddenID)+`,"name":"隐藏分类站点","url":"https://example.org","is_show":true,"sort_order":1}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("create link in hidden category status = %d body=%s", rec.Code, rec.Body.String())
	}

	// Public page only includes shown category+links; category/link order respected.
	rec = doRequest(h, http.MethodGet, "/api/v1/navigation", "", "")
	var page store.Navigation
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("decode public navigation: %v", err)
	}
	if page.Total != 1 || len(page.Categories) != 1 {
		t.Fatalf("public navigation should hide hidden category/links: %+v", page)
	}
	cat := page.Categories[0]
	if cat.ID != devID || cat.Name != "开发" || cat.LinkCount != 1 || len(cat.Links) != 1 {
		t.Fatalf("unexpected public category: %+v", cat)
	}
	link := cat.Links[0]
	if link.ID != githubID || link.Name != "GitHub" || !link.IsPinned || link.CategoryName != "开发" {
		t.Fatalf("unexpected public link: %+v", link)
	}

	// Category with links cannot be deleted.
	rec = doRequest(h, http.MethodDelete, "/api/v1/admin/nav-categories/"+itoa(devID), "", adminToken)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "无法删除") {
		t.Fatalf("delete non-empty category status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Update link: unpin / hide -> public empty.
	rec = doRequest(h, http.MethodPut, "/api/v1/admin/nav-links/"+itoa(githubID), `{"category_id":`+itoa(devID)+`,"name":"GitHub","url":"https://github.com/features","icon":"/static/favicon.ico","description":"更新简介","is_pinned":false,"is_show":true,"sort_order":5}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("update link status = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodGet, "/api/v1/navigation", "", "")
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil || page.Total != 1 || page.Categories[0].Links[0].IsPinned ||
		page.Categories[0].Links[0].URL != "https://github.com/features" || page.Categories[0].Links[0].Icon != "/static/favicon.ico" {
		t.Fatalf("updated public navigation = %+v err=%v", page, err)
	}

	// Readonly token cannot write; can read admin list and use MCP navigation tools.
	rec = doRequest(h, http.MethodPost, "/api/v1/admin/nav-categories", `{"name":"no"}`, readonlyToken)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("readonly create status = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodGet, "/api/v1/admin/nav-links", "", readonlyToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("readonly admin list status = %d body=%s", rec.Code, rec.Body.String())
	}

	// MCP CRUD: create category/link, update & delete, list.
	mcpCall := func(id int, name string, args map[string]any) map[string]any {
		t.Helper()
		body, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0", "id": id, "method": "tools/call",
			"params": map[string]any{"name": name, "arguments": args},
		})
		rec := doRequest(h, http.MethodPost, "/mcp", string(body), adminToken)
		if rec.Code != http.StatusOK {
			t.Fatalf("MCP %s status = %d body=%s", name, rec.Code, rec.Body.String())
		}
		var resp struct {
			Result struct {
				IsError bool `json:"isError"`
				Content []struct {
					Text string `json:"text"`
				} `json:"content"`
			} `json:"result"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || resp.Result.IsError || len(resp.Result.Content) == 0 {
			t.Fatalf("MCP %s failed: %s err=%v", name, rec.Body.String(), err)
		}
		var out map[string]any
		if err := json.Unmarshal([]byte(resp.Result.Content[0].Text), &out); err != nil {
			t.Fatalf("MCP %s decode: %v text=%s", name, err, resp.Result.Content[0].Text)
		}
		return out
	}
	// Use readonly token to read via MCP.
	readList := doRequest(h, http.MethodPost, "/mcp", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_nav_categories","arguments":{}}}`, readonlyToken)
	if readList.Code != http.StatusOK || !strings.Contains(readList.Body.String(), "开发") {
		t.Fatalf("MCP readonly list_nav_categories failed: %s", readList.Body.String())
	}
	createdCat := mcpCall(2, "create_nav_category", map[string]any{"name": "AI", "color": "#6366f1", "is_show": true})
	aiID := int64(createdCat["id"].(float64))
	if createdCat["name"] != "AI" || createdCat["is_show"] != true {
		t.Fatalf("MCP create_nav_category = %#v", createdCat)
	}
	createdLink := mcpCall(3, "create_nav_link", map[string]any{"category_id": aiID, "name": "DeepSeek", "url": "https://deepseek.com", "is_pinned": true})
	linkID := int64(createdLink["id"].(float64))
	if createdLink["name"] != "DeepSeek" || createdLink["is_pinned"] != true || createdLink["category_name"] != "AI" {
		t.Fatalf("MCP create_nav_link = %#v", createdLink)
	}
	updatedLink := mcpCall(4, "update_nav_link", map[string]any{"id": linkID, "description": "推理模型", "is_show": false})
	if updatedLink["description"] != "推理模型" || updatedLink["is_show"] != false {
		t.Fatalf("MCP update_nav_link = %#v", updatedLink)
	}
	_ = mcpCall(5, "delete_nav_link", map[string]any{"id": linkID})
	_ = mcpCall(6, "delete_nav_category", map[string]any{"id": aiID})

	// Delete remaining hidden category links then categories via REST.
	allLinks := []store.NavLink{}
	rec = doRequest(h, http.MethodGet, "/api/v1/admin/nav-links", "", adminToken)
	_ = json.Unmarshal(rec.Body.Bytes(), &allLinks)
	for _, l := range allLinks {
		rec = doRequest(h, http.MethodDelete, "/api/v1/admin/nav-links/"+itoa(l.ID), "", adminToken)
		if rec.Code != http.StatusOK {
			t.Fatalf("delete link %d status=%d body=%s", l.ID, rec.Code, rec.Body.String())
		}
	}
	for _, id := range []int64{devID, hiddenID} {
		rec = doRequest(h, http.MethodDelete, "/api/v1/admin/nav-categories/"+itoa(id), "", adminToken)
		if rec.Code != http.StatusOK {
			t.Fatalf("delete category %d status=%d body=%s", id, rec.Code, rec.Body.String())
		}
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
