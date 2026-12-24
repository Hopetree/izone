package server_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hopetree/izone/internal/store"
)

func requireAuditEntry(t *testing.T, st *store.Store, resourceType, action string, resourceID int64, actorUsername, tokenName string, summaryParts ...string) store.AuditLog {
	t.Helper()
	page, err := st.ListAuditLogs(store.AuditFilter{
		Page: 1, PageSize: 200, ResourceType: resourceType, Action: action,
	})
	if err != nil {
		t.Fatalf("list audit logs %s/%s: %v", resourceType, action, err)
	}
	for _, item := range page.Items {
		if item.ResourceID != resourceID || item.ActorUsername != actorUsername || item.TokenName != tokenName {
			continue
		}
		ok := true
		for _, part := range summaryParts {
			if !strings.Contains(item.Summary, part) {
				ok = false
				break
			}
		}
		if ok {
			if item.CreatedAt == "" || item.ActorRole == "" {
				t.Errorf("audit entry missing metadata: %+v", item)
			}
			return item
		}
	}
	t.Fatalf("audit entry not found: %s/%s id=%d actor=%q token=%q parts=%v items=%+v",
		resourceType, action, resourceID, actorUsername, tokenName, summaryParts, page.Items)
	return store.AuditLog{}
}

func mustResponseID(t *testing.T, rec *httptest.ResponseRecorder, label string) int64 {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("%s status = %d body=%s", label, rec.Code, rec.Body.String())
	}
	var body struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.ID <= 0 {
		t.Fatalf("%s response id invalid: %s err=%v", label, rec.Body.String(), err)
	}
	return body.ID
}

func TestAdminRESTAuditCoversAllResourcesAndActions(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("audit-rest-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	readonlyToken, _, err := st.CreateAPIToken("audit-rest-readonly", store.TokenRoleReadonly, nil)
	if err != nil {
		t.Fatalf("create readonly token: %v", err)
	}
	const adminTokenName = "audit-rest-admin"
	actor := "admin"
	secrets := []string{}

	// ---------- categories + articles ----------
	catID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/categories", `{"name":"REST 审计分类","slug":"rest-audit-cat","description":"分类说明"}`, adminToken), "create category")
	requireAuditEntry(t, st, "category", "create", catID, actor, adminTokenName, fmt.Sprintf("创建分类 #%d", catID), "REST 审计分类")
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/categories/"+itoa(catID), `{"name":"REST 审计分类更新","slug":"rest-audit-cat","description":"分类说明"}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update category status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "category", "update", catID, actor, adminTokenName, fmt.Sprintf("更新分类 #%d", catID), "REST 审计分类更新")

	articleSecret1 := "rest-article-secret-body-1"
	articleSecret2 := "rest-article-secret-body-2"
	secrets = append(secrets, articleSecret1, articleSecret2)
	articleID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/articles",
		`{"title":"REST 审计文章","body":"`+articleSecret1+`","slug":"rest-audit-article","category_id":`+itoa(catID)+`,"is_publish":true}`, adminToken), "create article")
	requireAuditEntry(t, st, "article", "create", articleID, actor, adminTokenName, fmt.Sprintf("创建文章 #%d", articleID), "REST 审计文章")
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/articles/"+itoa(articleID),
		`{"title":"REST 审计文章更新","body":"`+articleSecret2+`","slug":"rest-audit-article","category_id":`+itoa(catID)+`,"is_publish":true}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update article status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "article", "update", articleID, actor, adminTokenName, fmt.Sprintf("更新文章 #%d", articleID), "REST 审计文章更新")
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/articles/"+itoa(articleID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("delete article status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "article", "delete", articleID, actor, adminTokenName, fmt.Sprintf("删除文章 #%d", articleID), "REST 审计文章更新")
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/categories/"+itoa(catID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("delete category status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "category", "delete", catID, actor, adminTokenName, fmt.Sprintf("删除分类 #%d", catID), "REST 审计分类更新")

	// ---------- tags ----------
	tagID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/tags", `{"name":"REST 审计标签","slug":"rest-audit-tag","description":"标签说明"}`, adminToken), "create tag")
	requireAuditEntry(t, st, "tag", "create", tagID, actor, adminTokenName, "REST 审计标签")
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/tags/"+itoa(tagID), `{"name":"REST 审计标签更新","slug":"rest-audit-tag","description":"标签说明"}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update tag status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "tag", "update", tagID, actor, adminTokenName, "REST 审计标签更新")
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/tags/"+itoa(tagID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("delete tag status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "tag", "delete", tagID, actor, adminTokenName, "REST 审计标签更新")

	// ---------- subjects + topics ----------
	subjectID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/subjects", `{"name":"REST 审计专题","description":"专题说明","sort_order":1,"cover_image":"/x.png"}`, adminToken), "create subject")
	requireAuditEntry(t, st, "subject", "create", subjectID, actor, adminTokenName, "REST 审计专题")
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/subjects/"+itoa(subjectID), `{"name":"REST 审计专题更新","description":"专题说明","sort_order":2,"cover_image":"/x.png"}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update subject status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "subject", "update", subjectID, actor, adminTokenName, "REST 审计专题更新")
	topicID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/topics", `{"name":"REST 审计主题","subject_id":`+itoa(subjectID)+`,"sort_order":1}`, adminToken), "create topic")
	requireAuditEntry(t, st, "topic", "create", topicID, actor, adminTokenName, "REST 审计主题")
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/topics/"+itoa(topicID), `{"name":"REST 审计主题更新","subject_id":`+itoa(subjectID)+`,"sort_order":2}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update topic status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "topic", "update", topicID, actor, adminTokenName, "REST 审计主题更新")
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/topics/"+itoa(topicID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("delete topic status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "topic", "delete", topicID, actor, adminTokenName, "REST 审计主题更新")
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/subjects/"+itoa(subjectID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("delete subject status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "subject", "delete", subjectID, actor, adminTokenName, "REST 审计专题更新")

	// ---------- notes (create via admin cookie session, update/delete via token) ----------
	loginRec := doRequest(h, http.MethodPost, "/api/v1/admin/login", `{"username":"admin","password":"pass"}`, "")
	if loginRec.Code != http.StatusOK || len(loginRec.Result().Cookies()) == 0 {
		t.Fatalf("admin login failed: %d %s", loginRec.Code, loginRec.Body.String())
	}
	noteSecret1 := "rest-note-secret-1"
	noteSecret2 := "rest-note-secret-2"
	secrets = append(secrets, noteSecret1, noteSecret2)
	noteReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/notes",
		strings.NewReader(`{"title":"REST 审计便签","content":"`+noteSecret1+`","tags":"audit","is_publish":true}`))
	noteReq.Header.Set("Content-Type", "application/json")
	noteReq.AddCookie(loginRec.Result().Cookies()[0])
	noteRec := httptest.NewRecorder()
	h.ServeHTTP(noteRec, noteReq)
	noteID := mustResponseID(t, noteRec, "cookie create note")
	cookieAudit := requireAuditEntry(t, st, "note", "create", noteID, actor, "", "REST 审计便签")
	if cookieAudit.TokenID != 0 || cookieAudit.ActorRole != "admin" {
		t.Errorf("cookie audit credential snapshot = %+v", cookieAudit)
	}
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/notes/"+itoa(noteID), `{"title":"REST 审计便签更新","content":"`+noteSecret2+`","tags":"audit","is_publish":true}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update note status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "note", "update", noteID, actor, adminTokenName, "REST 审计便签更新")
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/notes/"+itoa(noteID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("delete note status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "note", "delete", noteID, actor, adminTokenName, "REST 审计便签更新")

	// ---------- friend links ----------
	friendID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/friend-links", `{"name":"REST 审计友链","link":"https://example.com/friend","description":"友链说明","is_active":true,"is_show":true}`, adminToken), "create friend link")
	requireAuditEntry(t, st, "friend_link", "create", friendID, actor, adminTokenName, "REST 审计友链")
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/friend-links/"+itoa(friendID), `{"name":"REST 审计友链更新","link":"https://example.com/friend2","description":"友链说明","is_active":true,"is_show":true}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update friend link status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "friend_link", "update", friendID, actor, adminTokenName, "REST 审计友链更新")
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/friend-links/"+itoa(friendID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("delete friend link status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "friend_link", "delete", friendID, actor, adminTokenName, "REST 审计友链更新")

	// ---------- menu links ----------
	menuID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/menu-links", `{"name":"REST 审计外链","link":"https://example.com/menu","icon":"link","title":"审计","active":true,"sort_order":1}`, adminToken), "create menu link")
	requireAuditEntry(t, st, "menu_link", "create", menuID, actor, adminTokenName, "REST 审计外链")
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/menu-links/"+itoa(menuID), `{"name":"REST 审计外链更新","link":"https://example.com/menu2","icon":"link","title":"审计","active":true,"sort_order":2}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update menu link status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "menu_link", "update", menuID, actor, adminTokenName, "REST 审计外链更新")
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/menu-links/"+itoa(menuID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("delete menu link status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "menu_link", "delete", menuID, actor, adminTokenName, "REST 审计外链更新")

	// ---------- nav categories + nav links ----------
	navCatID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/nav-categories", `{"name":"REST 审计导航分类","color":"#38bdf8","description":"导航说明","sort_order":1,"is_show":true}`, adminToken), "create nav category")
	requireAuditEntry(t, st, "nav_category", "create", navCatID, actor, adminTokenName, "REST 审计导航分类")
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/nav-categories/"+itoa(navCatID), `{"name":"REST 审计导航分类更新","color":"#38bdf8","description":"导航说明","sort_order":2,"is_show":true}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update nav category status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "nav_category", "update", navCatID, actor, adminTokenName, "REST 审计导航分类更新")
	navLinkID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/nav-links", `{"category_id":`+itoa(navCatID)+`,"name":"REST 审计导航站点","url":"https://example.com/nav","description":"站点说明","is_show":true,"sort_order":1}`, adminToken), "create nav link")
	requireAuditEntry(t, st, "nav_link", "create", navLinkID, actor, adminTokenName, "REST 审计导航站点")
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/nav-links/"+itoa(navLinkID), `{"category_id":`+itoa(navCatID)+`,"name":"REST 审计导航站点更新","url":"https://example.com/nav2","description":"站点说明","is_show":true,"sort_order":2}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update nav link status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "nav_link", "update", navLinkID, actor, adminTokenName, "REST 审计导航站点更新")
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/nav-links/"+itoa(navLinkID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("delete nav link status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "nav_link", "delete", navLinkID, actor, adminTokenName, "REST 审计导航站点更新")
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/nav-categories/"+itoa(navCatID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("delete nav category status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "nav_category", "delete", navCatID, actor, adminTokenName, "REST 审计导航分类更新")

	// ---------- evolution works ----------
	evoSecret := "rest-evolution-artifact-secret"
	secrets = append(secrets, evoSecret)
	evoID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/evolution-works",
		`{"slug":"rest-audit-evolution","title":"REST 审计作品","work_date":"2026-12-20","platform":"OpenCode","model":"deepseek-v4.1-flash","description":"用于验证审计","cover_image":"/static/evolution/covers/rest-audit.jpg","artifact_filename":"rest-audit.html","artifact_html":"<html><body>`+evoSecret+`</body></html>"}`, adminToken), "create evolution work")
	requireAuditEntry(t, st, "evolution_work", "create", evoID, actor, adminTokenName, "REST 审计作品")
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/evolution-works/"+itoa(evoID),
		`{"title":"REST 审计作品更新","work_date":"2026-12-20","platform":"OpenCode","model":"deepseek-v4.1-flash","description":"用于验证审计","event_title":"","event_date":""}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update evolution work status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "evolution_work", "update", evoID, actor, adminTokenName, "REST 审计作品更新")
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/evolution-works/"+itoa(evoID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("delete evolution work status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "evolution_work", "delete", evoID, actor, adminTokenName, "REST 审计作品更新")

	// ---------- about / site config / image host / upload ----------
	aboutSecret := "rest-about-secret-body"
	secrets = append(secrets, aboutSecret)
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/about", `{"body":"# 审计关于\n`+aboutSecret+`"}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update about status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "about", "update", 0, actor, adminTokenName, "更新关于页面")
	siteSecret := "rest-site-config-secret-description"
	secrets = append(secrets, siteSecret)
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/site-config", `{"site_description":"`+siteSecret+`","audit_log_retention_days":90}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update site-config status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "site_config", "update", 0, actor, adminTokenName, "更新站点配置")
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/image-host", `{"provider":"local","config":{}}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("update image-host status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "image_host", "update", 0, actor, adminTokenName, "更新图床配置")
	uploadSecret := "rest-upload-secret-bytes"
	secrets = append(secrets, uploadSecret)
	if rec := doMultipart(h, http.MethodPost, "/api/v1/admin/upload", adminToken, map[string]string{"alt": "审计封面"}, "file", "rest-audit-cover.png", []byte("\x89PNG\r\n\x1a\n"+uploadSecret)); rec.Code != http.StatusOK {
		t.Fatalf("upload status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "image", "upload", 0, actor, adminTokenName, "上传图片 rest-audit-cover.png", "local")

	// ---------- access tokens: create / rotate / revoke / delete ----------
	tokenRec := doRequest(h, http.MethodPost, "/api/v1/admin/tokens", `{"name":"REST 审计令牌","role":"readonly","expires_in_days":7}`, adminToken)
	if tokenRec.Code != http.StatusOK {
		t.Fatalf("create token status=%d body=%s", tokenRec.Code, tokenRec.Body.String())
	}
	var tokenResp struct {
		Token string `json:"token"`
		Item  struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"item"`
	}
	if err := json.Unmarshal(tokenRec.Body.Bytes(), &tokenResp); err != nil || tokenResp.Item.ID <= 0 || tokenResp.Token == "" {
		t.Fatalf("decode create token: %+v err=%v", tokenResp, err)
	}
	secrets = append(secrets, tokenResp.Token)
	tokenID := tokenResp.Item.ID
	requireAuditEntry(t, st, "token", "create", tokenID, actor, adminTokenName, "创建访问令牌「REST 审计令牌」")
	rotateRec := doRequest(h, http.MethodPost, "/api/v1/admin/tokens/"+itoa(tokenID)+"/rotate", "", adminToken)
	if rotateRec.Code != http.StatusOK {
		t.Fatalf("rotate token status=%d body=%s", rotateRec.Code, rotateRec.Body.String())
	}
	if err := json.Unmarshal(rotateRec.Body.Bytes(), &tokenResp); err != nil || tokenResp.Token == "" {
		t.Fatalf("decode rotate token: %+v err=%v", tokenResp, err)
	}
	secrets = append(secrets, tokenResp.Token)
	requireAuditEntry(t, st, "token", "rotate", tokenID, actor, adminTokenName, fmt.Sprintf("轮换访问令牌 #%d", tokenID), "REST 审计令牌")
	if rec := doRequest(h, http.MethodPost, "/api/v1/admin/tokens/"+itoa(tokenID)+"/revoke", "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("revoke token status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "token", "revoke", tokenID, actor, adminTokenName, fmt.Sprintf("吊销访问令牌 #%d", tokenID), "REST 审计令牌")
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/tokens/"+itoa(tokenID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("delete token status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "token", "delete", tokenID, actor, adminTokenName, fmt.Sprintf("删除访问令牌 #%d", tokenID), "REST 审计令牌")

	// ---------- admin password ----------
	newPassword := "rest-audit-pass-123456"
	secrets = append(secrets, newPassword)
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/password", `{"current_password":"pass","new_password":"`+newPassword+`"}`, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("change password status=%d body=%s", rec.Code, rec.Body.String())
	}
	requireAuditEntry(t, st, "auth", "change_password", 0, actor, adminTokenName, "修改管理员密码")

	// ---------- failed / unauthorized requests do not write audit ----------
	before, err := st.ListAuditLogs(store.AuditFilter{Page: 1, PageSize: 200, ResourceType: "category", Action: "create"})
	if err != nil {
		t.Fatalf("list category create audits: %v", err)
	}
	if rec := doRequest(h, http.MethodPost, "/api/v1/admin/categories", `{"name":"只读越权不应审计","slug":"readonly-no-audit"}`, readonlyToken); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly create category status=%d want 403", rec.Code)
	}
	if rec := doRequest(h, http.MethodPost, "/api/v1/admin/categories", `{"name":"","slug":"invalid-no-audit"}`, adminToken); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid create category status=%d want 400", rec.Code)
	}
	after, err := st.ListAuditLogs(store.AuditFilter{Page: 1, PageSize: 200, ResourceType: "category", Action: "create"})
	if err != nil {
		t.Fatalf("list category create audits after: %v", err)
	}
	if before.Total != after.Total {
		t.Errorf("failed/forbidden requests wrote audit: before=%d after=%d", before.Total, after.Total)
	}

	// No secrets or full content may appear in any summary or audit record.
	all, err := st.ListAuditLogs(store.AuditFilter{Page: 1, PageSize: 200})
	if err != nil {
		t.Fatalf("list all audits: %v", err)
	}
	if all.Total > 200 {
		t.Fatalf("unexpected audit count %d", all.Total)
	}
	seen := map[string]bool{}
	for _, item := range all.Items {
		seen[item.ResourceType+"/"+item.Action] = true
		for _, secret := range secrets {
			if secret != "" && (strings.Contains(item.Summary, secret) || strings.Contains(item.TokenName, secret)) {
				t.Errorf("audit leaked sensitive content %q: %+v", secret, item)
			}
		}
	}
	for _, pair := range []string{
		"article/create", "article/update", "article/delete",
		"category/create", "category/update", "category/delete",
		"tag/create", "tag/update", "tag/delete",
		"subject/create", "subject/update", "subject/delete",
		"topic/create", "topic/update", "topic/delete",
		"note/create", "note/update", "note/delete",
		"friend_link/create", "friend_link/update", "friend_link/delete",
		"menu_link/create", "menu_link/update", "menu_link/delete",
		"nav_category/create", "nav_category/update", "nav_category/delete",
		"nav_link/create", "nav_link/update", "nav_link/delete",
		"evolution_work/create", "evolution_work/update", "evolution_work/delete",
		"about/update", "site_config/update", "image_host/update", "image/upload",
		"token/create", "token/rotate", "token/revoke", "token/delete",
		"auth/change_password",
	} {
		if !seen[pair] {
			t.Errorf("missing audit resource/action %s", pair)
		}
	}
}

func TestMCPWriteToolsAuditAllResources(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("audit-mcp-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	const actor = "admin"
	const tokenName = "audit-mcp-admin"
	secrets := []string{}
	call := func(name string, args map[string]any) map[string]any {
		return decodeMCPMap(t, mcpFeedbackTool(t, h, adminToken, name, args, nil))
	}
	callID := func(name string, args map[string]any, label string) int64 {
		t.Helper()
		out := call(name, args)
		id := int64(out["id"].(float64))
		if id <= 0 {
			t.Fatalf("%s returned invalid id: %#v", label, out)
		}
		return id
	}

	// categories + article
	catID := callID("create_category", map[string]any{"name": "MCP 审计分类", "slug": "mcp-audit-cat", "description": "分类说明"}, "create_category")
	requireAuditEntry(t, st, "category", "create", catID, actor, tokenName, "MCP 审计分类")
	call("update_category", map[string]any{"id": catID, "name": "MCP 审计分类更新"})
	requireAuditEntry(t, st, "category", "update", catID, actor, tokenName, "MCP 审计分类更新")
	articleSecret := "mcp-article-secret-body"
	secrets = append(secrets, articleSecret)
	articleID := callID("create_article", map[string]any{
		"title": "MCP 审计文章", "body": articleSecret, "category_id": catID, "slug": "mcp-audit-article", "is_publish": true,
	}, "create_article")
	requireAuditEntry(t, st, "article", "create", articleID, actor, tokenName, "MCP 审计文章")
	call("update_article", map[string]any{"id": articleID, "title": "MCP 审计文章更新", "body": articleSecret})
	requireAuditEntry(t, st, "article", "update", articleID, actor, tokenName, "MCP 审计文章更新")
	call("delete_article", map[string]any{"id": articleID})
	requireAuditEntry(t, st, "article", "delete", articleID, actor, tokenName, "MCP 审计文章更新")
	call("delete_category", map[string]any{"id": catID})
	requireAuditEntry(t, st, "category", "delete", catID, actor, tokenName, "MCP 审计分类更新")

	// tags
	tagID := callID("create_tag", map[string]any{"name": "MCP 审计标签", "slug": "mcp-audit-tag"}, "create_tag")
	requireAuditEntry(t, st, "tag", "create", tagID, actor, tokenName, "MCP 审计标签")
	call("update_tag", map[string]any{"id": tagID, "name": "MCP 审计标签更新"})
	requireAuditEntry(t, st, "tag", "update", tagID, actor, tokenName, "MCP 审计标签更新")
	call("delete_tag", map[string]any{"id": tagID})
	requireAuditEntry(t, st, "tag", "delete", tagID, actor, tokenName, "MCP 审计标签更新")

	// subjects + topics
	subID := callID("create_subject", map[string]any{"name": "MCP 审计专题"}, "create_subject")
	requireAuditEntry(t, st, "subject", "create", subID, actor, tokenName, "MCP 审计专题")
	call("update_subject", map[string]any{"id": subID, "name": "MCP 审计专题更新"})
	requireAuditEntry(t, st, "subject", "update", subID, actor, tokenName, "MCP 审计专题更新")
	topicID := callID("create_topic", map[string]any{"name": "MCP 审计主题", "subject_id": subID}, "create_topic")
	requireAuditEntry(t, st, "topic", "create", topicID, actor, tokenName, "MCP 审计主题")
	call("update_topic", map[string]any{"id": topicID, "name": "MCP 审计主题更新"})
	requireAuditEntry(t, st, "topic", "update", topicID, actor, tokenName, "MCP 审计主题更新")
	call("delete_topic", map[string]any{"id": topicID})
	requireAuditEntry(t, st, "topic", "delete", topicID, actor, tokenName, "MCP 审计主题更新")
	call("delete_subject", map[string]any{"id": subID})
	requireAuditEntry(t, st, "subject", "delete", subID, actor, tokenName, "MCP 审计专题更新")

	// notes
	noteSecret := "mcp-note-secret-body"
	secrets = append(secrets, noteSecret)
	noteID := callID("create_note", map[string]any{"title": "MCP 审计便签", "content": noteSecret}, "create_note")
	requireAuditEntry(t, st, "note", "create", noteID, actor, tokenName, "MCP 审计便签")
	call("update_note", map[string]any{"id": noteID, "title": "MCP 审计便签更新", "content": noteSecret})
	requireAuditEntry(t, st, "note", "update", noteID, actor, tokenName, "MCP 审计便签更新")
	call("delete_note", map[string]any{"id": noteID})
	requireAuditEntry(t, st, "note", "delete", noteID, actor, tokenName, "MCP 审计便签更新")

	// friend links
	friendID := callID("create_friend_link", map[string]any{"name": "MCP 审计友链", "link": "https://example.com/mcp-friend"}, "create_friend_link")
	requireAuditEntry(t, st, "friend_link", "create", friendID, actor, tokenName, "MCP 审计友链")
	call("update_friend_link", map[string]any{"id": friendID, "name": "MCP 审计友链更新"})
	requireAuditEntry(t, st, "friend_link", "update", friendID, actor, tokenName, "MCP 审计友链更新")
	call("delete_friend_link", map[string]any{"id": friendID})
	requireAuditEntry(t, st, "friend_link", "delete", friendID, actor, tokenName, "MCP 审计友链更新")

	// menu links
	menuID := callID("create_menu_link", map[string]any{"name": "MCP 审计外链", "link": "https://example.com/mcp-menu"}, "create_menu_link")
	requireAuditEntry(t, st, "menu_link", "create", menuID, actor, tokenName, "MCP 审计外链")
	call("update_menu_link", map[string]any{"id": menuID, "name": "MCP 审计外链更新"})
	requireAuditEntry(t, st, "menu_link", "update", menuID, actor, tokenName, "MCP 审计外链更新")
	call("delete_menu_link", map[string]any{"id": menuID})
	requireAuditEntry(t, st, "menu_link", "delete", menuID, actor, tokenName, "MCP 审计外链更新")

	// navigation
	navCatID := callID("create_nav_category", map[string]any{"name": "MCP 审计导航分类"}, "create_nav_category")
	requireAuditEntry(t, st, "nav_category", "create", navCatID, actor, tokenName, "MCP 审计导航分类")
	call("update_nav_category", map[string]any{"id": navCatID, "name": "MCP 审计导航分类更新"})
	requireAuditEntry(t, st, "nav_category", "update", navCatID, actor, tokenName, "MCP 审计导航分类更新")
	navLinkID := callID("create_nav_link", map[string]any{"category_id": navCatID, "name": "MCP 审计导航站点", "url": "https://example.com/mcp-nav"}, "create_nav_link")
	requireAuditEntry(t, st, "nav_link", "create", navLinkID, actor, tokenName, "MCP 审计导航站点")
	call("update_nav_link", map[string]any{"id": navLinkID, "name": "MCP 审计导航站点更新"})
	requireAuditEntry(t, st, "nav_link", "update", navLinkID, actor, tokenName, "MCP 审计导航站点更新")
	call("delete_nav_link", map[string]any{"id": navLinkID})
	requireAuditEntry(t, st, "nav_link", "delete", navLinkID, actor, tokenName, "MCP 审计导航站点更新")
	call("delete_nav_category", map[string]any{"id": navCatID})
	requireAuditEntry(t, st, "nav_category", "delete", navCatID, actor, tokenName, "MCP 审计导航分类更新")

	// evolution works
	evoSecret := "mcp-evolution-artifact-secret"
	secrets = append(secrets, evoSecret)
	evoID := callID("create_evolution_work", map[string]any{
		"slug": "mcp-audit-evolution", "title": "MCP 审计作品", "work_date": "2026-12-20", "platform": "OpenCode",
		"model": "deepseek-v4.1-flash", "description": "用于验证 MCP 审计", "cover_image": "/static/evolution/covers/audit.jpg",
		"artifact_filename": "mcp-audit.html", "artifact_html": "<html><body>" + evoSecret + "</body></html>",
	}, "create_evolution_work")
	requireAuditEntry(t, st, "evolution_work", "create", evoID, actor, tokenName, "MCP 审计作品")
	call("update_evolution_work", map[string]any{"id": evoID, "title": "MCP 审计作品更新"})
	requireAuditEntry(t, st, "evolution_work", "update", evoID, actor, tokenName, "MCP 审计作品更新")
	call("delete_evolution_work", map[string]any{"id": evoID})
	requireAuditEntry(t, st, "evolution_work", "delete", evoID, actor, tokenName, "MCP 审计作品更新")

	// about / site config / upload / password
	aboutSecret := "mcp-about-secret-body"
	secrets = append(secrets, aboutSecret)
	call("update_about", map[string]any{"body": "# MCP 关于\n" + aboutSecret})
	requireAuditEntry(t, st, "about", "update", 0, actor, tokenName, "更新关于页面")
	siteSecret := "mcp-site-config-secret"
	secrets = append(secrets, siteSecret)
	call("update_site_config", map[string]any{"site_description": siteSecret})
	requireAuditEntry(t, st, "site_config", "update", 0, actor, tokenName, "更新站点配置")
	uploadSecret := "mcp-upload-secret-bytes"
	secrets = append(secrets, uploadSecret)
	upload := call("upload_image", map[string]any{
		"filename": "mcp-audit-cover.png", "alt": "MCP 审计封面",
		"content_base64": base64.StdEncoding.EncodeToString([]byte("\x89PNG\r\n\x1a\n" + uploadSecret)),
	})
	if upload["provider"] != "local" || upload["filename"] != "mcp-audit-cover.png" {
		t.Fatalf("unexpected mcp upload result: %#v", upload)
	}
	requireAuditEntry(t, st, "image", "upload", 0, actor, tokenName, "上传图片 mcp-audit-cover.png", "local")
	newPassword := "mcp-audit-pass-123456"
	secrets = append(secrets, newPassword)
	call("change_password", map[string]any{"current_password": "pass", "new_password": newPassword})
	requireAuditEntry(t, st, "auth", "change_password", 0, actor, tokenName, "修改管理员密码")

	all, err := st.ListAuditLogs(store.AuditFilter{Page: 1, PageSize: 200})
	if err != nil {
		t.Fatalf("list all audits: %v", err)
	}
	for _, item := range all.Items {
		for _, secret := range secrets {
			if secret != "" && strings.Contains(item.Summary, secret) {
				t.Errorf("MCP audit leaked sensitive content %q: %+v", secret, item)
			}
		}
	}
}
