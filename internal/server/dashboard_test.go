package server_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Hopetree/izone/internal/store"
)

func TestAdminDashboardCountsIncludePromptsAndFeedback(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("dashboard-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	if _, err := st.CreateArticlePrompt(&store.ArticlePrompt{
		Name: "统计测试提示词", Slug: "stats-test-prompt", Content: "正文", IsEnabled: true, SortOrder: 1,
	}, store.AuditActor{Username: "admin", Role: "admin"}); err != nil {
		t.Fatalf("create prompt: %v", err)
	}
	if _, _, err := st.CreateFeedback(&store.Feedback{
		Category: store.FeedbackCategoryOther, Title: "统计测试反馈", Detail: "用于校验总览统计",
	}, store.FeedbackActor{Username: "admin", Role: "admin"}, ""); err != nil {
		t.Fatalf("create feedback: %v", err)
	}

	rec := doRequest(h, http.MethodGet, "/api/v1/admin/dashboard", "", adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("dashboard status=%d body=%s", rec.Code, rec.Body.String())
	}
	var counts map[string]int
	if err := json.Unmarshal(rec.Body.Bytes(), &counts); err != nil {
		t.Fatalf("decode dashboard: %v", err)
	}
	if counts["article_prompts"] != 1 || counts["feedback"] != 1 {
		t.Fatalf("dashboard prompt/feedback counts = %#v", counts)
	}
	for _, key := range []string{"articles", "drafts", "categories", "tags", "subjects", "notes", "friends"} {
		if _, ok := counts[key]; !ok {
			t.Errorf("dashboard missing key %s: %#v", key, counts)
		}
	}

	overview := decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, "get_overview", map[string]any{}, nil))
	resources, _ := overview["resources"].(map[string]any)
	if resources["article_prompts"] != float64(1) || resources["feedback"] != float64(1) {
		t.Errorf("overview resources = %#v", resources)
	}
}
