package server_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Hopetree/izone/internal/store"
)

func decodeMCPAny(t *testing.T, resp feedbackMCPResponse) any {
	t.Helper()
	if resp.Error != nil {
		t.Fatalf("unexpected JSON-RPC error: %+v", resp.Error)
	}
	if resp.Result.IsError {
		t.Fatalf("unexpected tool error: %s", firstText(resp))
	}
	var out any
	if err := json.Unmarshal([]byte(firstText(resp)), &out); err != nil {
		t.Fatalf("decode tool result: %v text=%s", err, firstText(resp))
	}
	return out
}

func decodeMCPList(t *testing.T, resp feedbackMCPResponse) []map[string]any {
	t.Helper()
	raw := decodeMCPAny(t, resp)
	arr, ok := raw.([]any)
	if !ok {
		t.Fatalf("tool result is not array: %#v", raw)
	}
	out := make([]map[string]any, 0, len(arr))
	for _, item := range arr {
		m, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("tool result item is not object: %#v", item)
		}
		out = append(out, m)
	}
	return out
}

func findMCPItem(items []map[string]any, id int64) map[string]any {
	for _, item := range items {
		if v, ok := item["id"].(float64); ok && int64(v) == id {
			return item
		}
	}
	return nil
}

func TestFeedbackCreateArticleTopicRoundTrip(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("feedback-reg-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	catID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/categories",
		`{"name":"回归分类","slug":"regression-cat","description":"分类"}`, adminToken), "create category")
	tagID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/tags",
		`{"name":"回归标签","slug":"regression-tag","description":"标签"}`, adminToken), "create tag")
	subjectID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/subjects",
		`{"name":"回归专题","description":"专题","sort_order":1}`, adminToken), "create subject")
	topicID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/topics",
		`{"name":"回归主题","subject_id":`+itoa(subjectID)+`,"sort_order":1}`, adminToken), "create topic")

	created := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "create_article", map[string]any{
		"title":             "反馈回归专题文章",
		"body":              "# 正文\n\n内容",
		"category_id":       catID,
		"slug":              "feedback-topic-regression",
		"tag_ids":           []int64{tagID},
		"topic_id":          topicID,
		"topic_order":       -20261220,
		"topic_short_title": "2026.12.16–12.22",
		"is_publish":        true,
	}, nil))
	articleID := int64(created["id"].(float64))
	if got, ok := created["topic_id"].(float64); !ok || int64(got) != topicID {
		t.Fatalf("create_article response topic_id = %#v, want %d", created["topic_id"], topicID)
	}
	if got, ok := created["topic_order"].(float64); !ok || int(got) != -20261220 {
		t.Fatalf("create_article response topic_order = %#v", created["topic_order"])
	}
	if created["topic_short_title"] != "2026.12.16–12.22" {
		t.Fatalf("create_article response topic_short_title = %#v", created["topic_short_title"])
	}
	if created["url"] != "/subject/article/feedback-topic-regression/" {
		t.Fatalf("create_article url = %#v", created["url"])
	}

	got := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "get_article", map[string]any{"id": articleID}, nil))
	if v, ok := got["topic_id"].(float64); !ok || int64(v) != topicID {
		t.Fatalf("get_article topic_id = %#v, want %d", got["topic_id"], topicID)
	}
	if v, ok := got["topic_order"].(float64); !ok || int(v) != -20261220 {
		t.Fatalf("get_article topic_order = %#v", got["topic_order"])
	}
	if got["topic_short_title"] != "2026.12.16–12.22" {
		t.Fatalf("get_article topic_short_title = %#v", got["topic_short_title"])
	}
}

func TestFeedbackListArticlesMatchesAndFiltersSlug(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("feedback-slug-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	catID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/categories",
		`{"name":"Slug 分类","slug":"slug-cat"}`, adminToken), "create category")
	mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/articles",
		`{"title":"仅标题含正文","body":"正文里不包含目标标识","slug":"feedback-slug-only","category_id":`+itoa(catID)+`,"is_publish":true}`, adminToken), "create article")

	// query now matches slug.
	list := func(args map[string]any) ([]map[string]any, float64) {
		res := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "list_articles", args, nil))
		itemsAny, _ := res["items"].([]any)
		items := make([]map[string]any, 0, len(itemsAny))
		for _, raw := range itemsAny {
			if m, ok := raw.(map[string]any); ok {
				items = append(items, m)
			}
		}
		total, _ := res["total"].(float64)
		return items, total
	}
	items, total := list(map[string]any{"query": "feedback-slug-only"})
	if total != 1 || len(items) != 1 || items[0]["slug"] != "feedback-slug-only" {
		t.Fatalf("list_articles(query=slug) total=%v items=%#v, want match", total, items)
	}
	// slug exact filter matches, partial does not.
	items, total = list(map[string]any{"slug": "feedback-slug-only"})
	if total != 1 || len(items) != 1 || items[0]["slug"] != "feedback-slug-only" {
		t.Fatalf("list_articles(slug=exact) total=%v items=%#v, want match", total, items)
	}
	items, total = list(map[string]any{"slug": "feedback-slug"})
	if total != 0 || len(items) != 0 {
		t.Fatalf("list_articles(slug=partial) total=%v items=%#v, want none", total, items)
	}
}

func TestFeedbackListCategoriesAndTagsIncludeZeroArticleItems(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("feedback-list-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	usedCatID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/categories",
		`{"name":"有文章分类","slug":"used-cat"}`, adminToken), "create used category")
	emptyCatID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/categories",
		`{"name":"零文章分类","slug":"empty-cat"}`, adminToken), "create empty category")
	usedTagID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/tags",
		`{"name":"有文章标签","slug":"used-tag"}`, adminToken), "create used tag")
	emptyTag := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "create_tag", map[string]any{
		"name": "零文章标签", "slug": "empty-tag", "description": "",
	}, nil))
	emptyTagID := int64(emptyTag["id"].(float64))
	mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/articles",
		`{"title":"用于计数文章","body":"正文","slug":"count-article","category_id":`+itoa(usedCatID)+`,"tag_ids":[`+itoa(usedTagID)+`],"is_publish":true}`, adminToken), "create article")

	cats := decodeMCPList(t, mcpFeedbackTool(t, h, adminToken, "list_categories", map[string]any{}, nil))
	emptyCat := findMCPItem(cats, emptyCatID)
	if emptyCat == nil {
		t.Fatalf("default list_categories missing empty category: %#v", cats)
	}
	if v, ok := emptyCat["total_num"].(float64); !ok || v != 0 {
		t.Fatalf("empty category total_num = %#v, want explicit 0", emptyCat["total_num"])
	}
	usedCat := findMCPItem(cats, usedCatID)
	if usedCat == nil || usedCat["total_num"] != float64(1) {
		t.Fatalf("used category = %#v, want total_num=1", usedCat)
	}
	catsNoCounts := decodeMCPList(t, mcpFeedbackTool(t, h, adminToken, "list_categories", map[string]any{"with_counts": false}, nil))
	if findMCPItem(catsNoCounts, emptyCatID) == nil || findMCPItem(catsNoCounts, usedCatID) == nil {
		t.Fatalf("list_categories(with_counts=false) should include all categories: %#v", catsNoCounts)
	}
	if _, exists := findMCPItem(catsNoCounts, emptyCatID)["total_num"]; exists {
		t.Fatalf("list_categories(with_counts=false) should omit total_num")
	}

	tags := decodeMCPList(t, mcpFeedbackTool(t, h, adminToken, "list_tags", map[string]any{}, nil))
	emptyTagItem := findMCPItem(tags, emptyTagID)
	if emptyTagItem == nil {
		t.Fatalf("default list_tags missing empty tag: %#v", tags)
	}
	if v, ok := emptyTagItem["total_num"].(float64); !ok || v != 0 {
		t.Fatalf("empty tag total_num = %#v, want explicit 0", emptyTagItem["total_num"])
	}
	usedTag := findMCPItem(tags, usedTagID)
	if usedTag == nil || usedTag["total_num"] != float64(1) {
		t.Fatalf("used tag = %#v, want total_num=1", usedTag)
	}
	tagsNoCounts := decodeMCPList(t, mcpFeedbackTool(t, h, adminToken, "list_tags", map[string]any{"with_counts": false}, nil))
	if findMCPItem(tagsNoCounts, emptyTagID) == nil || findMCPItem(tagsNoCounts, usedTagID) == nil {
		t.Fatalf("list_tags(with_counts=false) should include all tags: %#v", tagsNoCounts)
	}
	if _, exists := findMCPItem(tagsNoCounts, emptyTagID)["total_num"]; exists {
		t.Fatalf("list_tags(with_counts=false) should omit total_num")
	}
}

func TestFeedbackCreateTagEmptyDescriptionAndNoOverwrite(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("feedback-tag-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	empty := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "create_tag", map[string]any{
		"name": "空描述标签", "slug": "empty-desc-tag", "description": "",
	}, nil))
	emptyID := int64(empty["id"].(float64))
	gotEmpty := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "get_tag", map[string]any{"id": emptyID}, nil))
	if gotEmpty["description"] != "" {
		t.Fatalf("empty description tag stored description = %#v", gotEmpty["description"])
	}

	// Admin REST create_tag with empty description must be 200, not 500.
	rec := doRequest(h, http.MethodPost, "/api/v1/admin/tags",
		`{"name":"REST空描述标签","slug":"rest-empty-desc-tag","description":""}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("REST create tag empty description status=%d body=%s", rec.Code, rec.Body.String())
	}

	existing := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "create_tag", map[string]any{
		"name": "原描述标签", "slug": "keep-desc-tag", "description": "原描述",
	}, nil))
	existingID := int64(existing["id"].(float64))
	dupResp := mcpFeedbackTool(t, h, adminToken, "create_tag", map[string]any{
		"name": "原描述标签", "slug": "keep-desc-tag", "description": "被覆盖描述",
	}, nil)
	if !dupResp.Result.IsError {
		t.Fatalf("duplicate create_tag should fail, got: %s", firstText(dupResp))
	}
	if strings.Contains(firstText(dupResp), "约束") && !strings.Contains(firstText(dupResp), "slug 已存在") {
		t.Fatalf("duplicate create_tag error unclear: %s", firstText(dupResp))
	}
	gotExisting := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "get_tag", map[string]any{"id": existingID}, nil))
	if gotExisting["description"] != "原描述" {
		t.Fatalf("duplicate create_tag overwrote existing description: %#v", gotExisting)
	}
	// Omitted description on update preserves original; explicit empty clears.
	updated := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "update_tag", map[string]any{
		"id": existingID, "name": "原描述标签改名",
	}, nil))
	if updated["description"] != "原描述" {
		t.Fatalf("update_tag without description changed description: %#v", updated["description"])
	}
	cleared := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "update_tag", map[string]any{
		"id": existingID, "description": "",
	}, nil))
	if cleared["description"] != "" {
		t.Fatalf("update_tag explicit empty description failed: %#v", cleared["description"])
	}
}

func TestFeedbackUploadImageLargePayloadAndErrors(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("feedback-upload-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	// Raw ~3.4MB -> Base64 ~4.5MB, exceeding the old 4MB MCP body limit.
	data := bytes.Repeat([]byte{0x89, 0x50, 0x4e, 0x47}, 850_000)
	encoded := base64.StdEncoding.EncodeToString(data)
	resp := mcpFeedbackTool(t, h, adminToken, "upload_image", map[string]any{
		"filename": "large.png", "content_base64": encoded, "alt": "大图测试",
	}, nil)
	result := decodeMCPMap(t, resp)
	if url, _ := result["url"].(string); !strings.HasPrefix(url, "http://example.test/media/upload/") {
		t.Fatalf("large upload_image url = %#v", result["url"])
	}

	badResp := mcpFeedbackTool(t, h, adminToken, "upload_image", map[string]any{
		"filename": "bad.png", "content_base64": encoded[:1001],
	}, nil)
	if !badResp.Result.IsError {
		t.Fatalf("truncated base64 should return tool error")
	}
	badMsg := firstText(badResp)
	if !strings.Contains(badMsg, "20MB") || !strings.Contains(badMsg, "截断") {
		t.Fatalf("truncated base64 error should mention 20MB/truncation: %s", badMsg)
	}
}
