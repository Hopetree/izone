package server_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Hopetree/izone/internal/store"
)

func doMultipart(h http.Handler, method, path, token string, fields map[string]string, fileField, fileName string, fileData []byte) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	if fileField != "" {
		part, _ := mw.CreateFormFile(fileField, fileName)
		_, _ = part.Write(fileData)
	}
	_ = mw.Close()
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestEvolutionWorksCRUDAndArtifact(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("evo-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	readonlyToken, _, err := st.CreateAPIToken("evo-readonly", store.TokenRoleReadonly, nil)
	if err != nil {
		t.Fatalf("create readonly token: %v", err)
	}

	// Seeded works are public and metadata-only.
	rec := doRequest(h, http.MethodGet, "/api/v1/evolution-works", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("public list status = %d body=%s", rec.Code, rec.Body.String())
	}
	var listResp struct {
		Items []store.EvolutionWork `json:"items"`
		Total int                   `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if listResp.Total < 2 || len(listResp.Items) != listResp.Total {
		t.Fatalf("expected seeded evolution works, got total=%d items=%d", listResp.Total, len(listResp.Items))
	}
	if strings.Contains(rec.Body.String(), "artifact_html") || strings.Contains(rec.Body.String(), "<!DOCTYPE html>") {
		t.Fatalf("public list should not expose artifact HTML")
	}

	// Weighted length rules: ASCII letters count as 0.5 units.
	htmlArtifact := "<!doctype html><html><body><h1>ok-evolution-artifact</h1></body></html>"
	fields := map[string]string{
		"slug":        "demo-evolution-test",
		"title":       "abcdefghijklmnopqrst", // 20 ASCII = 10 units
		"work_date":   "2026-12-19",
		"platform":    "OpenCode",
		"model":       "deepseek-v4.1-flash",
		"description": strings.Repeat("测", 80),
		"event_title": strings.Repeat("a", 40), // 40 ASCII = 20 units
		"event_date":  "2026-12-18",
		"cover_image": "/static/evolution/covers/pelican-bike-2026-12-15-deepseek-v4-1-flash.jpg",
	}
	bad := map[string]string{}
	for k, v := range fields {
		bad[k] = v
	}
	bad["title"] = "abcdefghijklmnopqrstu" // 21 ASCII = 10.5 units
	if rec := doMultipart(h, http.MethodPost, "/api/v1/admin/evolution-works", adminToken, bad, "file", "demo.html", []byte(htmlArtifact)); rec.Code != http.StatusBadRequest {
		t.Fatalf("overlong title status = %d, want 400 body=%s", rec.Code, rec.Body.String())
	}
	bad = map[string]string{}
	for k, v := range fields {
		bad[k] = v
	}
	bad["description"] = strings.Repeat("测", 81)
	if rec := doMultipart(h, http.MethodPost, "/api/v1/admin/evolution-works", adminToken, bad, "file", "demo.html", []byte(htmlArtifact)); rec.Code != http.StatusBadRequest {
		t.Fatalf("overlong description status = %d, want 400 body=%s", rec.Code, rec.Body.String())
	}
	bad = map[string]string{}
	for k, v := range fields {
		bad[k] = v
	}
	bad["cover_image"] = ""
	if rec := doMultipart(h, http.MethodPost, "/api/v1/admin/evolution-works", adminToken, bad, "file", "demo.html", []byte(htmlArtifact)); rec.Code != http.StatusBadRequest {
		t.Fatalf("missing cover status = %d, want 400 body=%s", rec.Code, rec.Body.String())
	}
	bad = map[string]string{}
	for k, v := range fields {
		bad[k] = v
	}
	bad["slug"] = "Invalid Slug!"
	if rec := doMultipart(h, http.MethodPost, "/api/v1/admin/evolution-works", adminToken, bad, "file", "demo.html", []byte(htmlArtifact)); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid slug status = %d, want 400 body=%s", rec.Code, rec.Body.String())
	}
	bad = map[string]string{}
	for k, v := range fields {
		bad[k] = v
	}
	bad["event_date"] = ""
	if rec := doMultipart(h, http.MethodPost, "/api/v1/admin/evolution-works", adminToken, bad, "file", "demo.html", []byte(htmlArtifact)); rec.Code != http.StatusBadRequest {
		t.Fatalf("unpaired event status = %d, want 400 body=%s", rec.Code, rec.Body.String())
	}
	if rec := doMultipart(h, http.MethodPost, "/api/v1/admin/evolution-works", readonlyToken, fields, "file", "demo.html", []byte(htmlArtifact)); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly create evolution work status = %d, want 403", rec.Code)
	}
	if rec := doMultipart(h, http.MethodPost, "/api/v1/admin/evolution-works", adminToken, fields, "file", "demo.txt", []byte(htmlArtifact)); rec.Code != http.StatusBadRequest {
		t.Fatalf("non-html file status = %d, want 400 body=%s", rec.Code, rec.Body.String())
	}
	if rec := doMultipart(h, http.MethodPost, "/api/v1/admin/evolution-works", adminToken, fields, "file", "demo.htm", []byte(htmlArtifact)); rec.Code != http.StatusOK {
		t.Fatalf("create evolution work status = %d body=%s", rec.Code, rec.Body.String())
	}
	if rec := doMultipart(h, http.MethodPost, "/api/v1/admin/evolution-works", adminToken, fields, "file", "demo2.htm", []byte(htmlArtifact)); rec.Code != http.StatusBadRequest {
		t.Fatalf("duplicate slug status = %d, want 400 body=%s", rec.Code, rec.Body.String())
	}

	// Locate the created work via admin list.
	rec = doRequest(h, http.MethodGet, "/api/v1/admin/evolution-works", "", adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin list status = %d body=%s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode admin list: %v", err)
	}
	var created *store.EvolutionWork
	for i := range listResp.Items {
		if listResp.Items[i].WorkDate == "2026-12-19" && listResp.Items[i].Platform == "OpenCode" {
			created = &listResp.Items[i]
			break
		}
	}
	if created == nil {
		t.Fatalf("created evolution work not found in admin list")
	}
	if created.Slug != fields["slug"] || created.Title != "abcdefghijklmnopqrst" || created.EventTitle != strings.Repeat("a", 40) || created.ArtifactFilename != "demo.htm" || created.CoverImage != fields["cover_image"] {
		t.Fatalf("unexpected created work: %+v", created)
	}
	createdID := created.ID
	createdSlug := created.Slug

	// Public detail returns metadata only; artifact endpoint serves HTML in sandbox.
	rec = doRequest(h, http.MethodGet, "/api/v1/evolution-works/"+createdSlug, "", "")
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "artifact_html") {
		t.Fatalf("public detail status = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodGet, "/evolution/"+createdSlug+"/", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("artifact status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "ok-evolution-artifact") {
		t.Fatalf("artifact body missing content: %s", rec.Body.String())
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "sandbox allow-scripts") {
		t.Fatalf("artifact CSP = %q", csp)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("artifact security headers = %v", rec.Header())
	}

	// JSON update without artifact_html keeps the stored HTML.
	updateBody := `{"title":"更新后的作品","work_date":"2026-12-19","platform":"OpenCode","model":"deepseek-v4.1-flash","description":"更新说明","event_title":"","event_date":""}`
	rec = doRequest(h, http.MethodPut, "/api/v1/admin/evolution-works/"+jsonInt(createdID), updateBody, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("update evolution work status = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodGet, "/evolution/"+createdSlug+"/", "", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ok-evolution-artifact") {
		t.Fatalf("artifact should be preserved after metadata update: status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodGet, "/api/v1/evolution-works/"+createdSlug, "", "")
	var updated store.EvolutionWork
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil || updated.Slug != createdSlug || updated.Title != "更新后的作品" || updated.EventTitle != "" || updated.ArtifactFilename != "demo.htm" || updated.CoverImage != fields["cover_image"] {
		t.Fatalf("updated detail = %s err=%v", rec.Body.String(), err)
	}

	// Delete removes metadata and artifact.
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/evolution-works/"+jsonInt(createdID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("delete evolution work status = %d body=%s", rec.Code, rec.Body.String())
	}
	if rec := doRequest(h, http.MethodGet, "/evolution/"+createdSlug+"/", "", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("artifact after delete status = %d, want 404", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/api/v1/evolution-works/"+createdSlug, "", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("detail after delete status = %d, want 404", rec.Code)
	}
}

func TestImageHostConfigAndUploads(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("img-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	readonlyToken, _, err := st.CreateAPIToken("img-readonly", store.TokenRoleReadonly, nil)
	if err != nil {
		t.Fatalf("create readonly token: %v", err)
	}
	pngData := []byte("\x89PNG\r\n\x1a\nfake-png-bytes")

	// Readonly token cannot read or write image-host configuration.
	if rec := doRequest(h, http.MethodGet, "/api/v1/admin/image-host", "", readonlyToken); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly image-host status = %d, want 403", rec.Code)
	}
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/image-host", `{"provider":"local","config":{}}`, readonlyToken); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly image-host PUT status = %d, want 403", rec.Code)
	}

	// Default configuration is local storage.
	rec := doRequest(h, http.MethodGet, "/api/v1/admin/image-host", "", adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("get image-host status = %d body=%s", rec.Code, rec.Body.String())
	}
	var hostView struct {
		Provider  string         `json:"provider"`
		Config    map[string]any `json:"config"`
		HasSecret bool           `json:"has_secret"`
		UpdatedAt string         `json:"updated_at"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &hostView); err != nil || hostView.Provider != "local" || hostView.HasSecret {
		t.Fatalf("default image-host = %s err=%v", rec.Body.String(), err)
	}

	// Default local upload returns direct URL and Markdown link.
	rec = doMultipart(h, http.MethodPost, "/api/v1/admin/upload", adminToken, map[string]string{"alt": "封面"}, "file", "cover.png", pngData)
	if rec.Code != http.StatusOK {
		t.Fatalf("local upload status = %d body=%s", rec.Code, rec.Body.String())
	}
	var uploadResp struct {
		URL      string `json:"url"`
		Markdown string `json:"markdown"`
		Provider string `json:"provider"`
		Path     string `json:"path"`
		Filename string `json:"filename"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &uploadResp); err != nil {
		t.Fatalf("decode upload response: %v body=%s", err, rec.Body.String())
	}
	if uploadResp.Provider != "local" || !strings.HasPrefix(uploadResp.URL, "http://example.test/media/upload/") || uploadResp.Path == "" || uploadResp.Filename != "cover.png" {
		t.Fatalf("unexpected local upload response: %+v", uploadResp)
	}
	if uploadResp.Markdown != "![封面]("+uploadResp.URL+")" {
		t.Fatalf("markdown link = %q", uploadResp.Markdown)
	}
	if rec := doMultipart(h, http.MethodPost, "/api/v1/admin/upload", adminToken, nil, "file", "bad.txt", pngData); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid image upload status = %d, want 400", rec.Code)
	}

	// S3 config masks secret_key and preserves it when later updates omit it.
	rec = doRequest(h, http.MethodPut, "/api/v1/admin/image-host", `{"provider":"s3","config":{"endpoint":"https://s3.example.test","region":"auto","bucket":"b1","access_key":"ak","secret_key":"s3-super-secret","path_prefix":"images"}}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("save s3 config status = %d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "s3-super-secret") || strings.Contains(rec.Body.String(), `"secret_key"`) {
		t.Fatalf("s3 PUT response leaked secret: %s", rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &hostView); err != nil || hostView.Provider != "s3" || !hostView.HasSecret {
		t.Fatalf("s3 response = %s err=%v", rec.Body.String(), err)
	}
	rec = doRequest(h, http.MethodGet, "/api/v1/admin/image-host", "", adminToken)
	if strings.Contains(rec.Body.String(), "s3-super-secret") || !strings.Contains(rec.Body.String(), `"has_secret":true`) {
		t.Fatalf("s3 GET should mask secret: %s", rec.Body.String())
	}
	rec = doRequest(h, http.MethodPut, "/api/v1/admin/image-host", `{"provider":"s3","config":{"endpoint":"https://s3.example.test","region":"us-east-1","bucket":"b2","access_key":"ak","path_prefix":"assets"}}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("update s3 config status = %d body=%s", rec.Code, rec.Body.String())
	}
	savedCfg, err := st.GetImageHostConfig()
	if err != nil {
		t.Fatalf("get stored config: %v", err)
	}
	if savedCfg.Provider != "s3" || savedCfg.Config["secret_key"] != "s3-super-secret" || savedCfg.Config["bucket"] != "b2" {
		t.Fatalf("s3 secret not preserved: %+v", savedCfg)
	}
	if rec := doRequest(h, http.MethodPut, "/api/v1/admin/image-host", `{"provider":"unknown","config":{}}`, adminToken); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid provider status = %d, want 400", rec.Code)
	}

	// Custom HTTP image host receives configured headers and maps nested URL.
	var received atomic.Int32
	var gotAuth, gotFile string
	customServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Add(1)
		gotAuth = r.Header.Get("Authorization")
		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "missing file", http.StatusBadRequest)
			return
		}
		defer file.Close()
		data, _ := io.ReadAll(file)
		gotFile = header.Filename + ":" + string(data)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"url":"/uploaded/custom.png"}}`))
	}))
	defer customServer.Close()

	rec = doRequest(h, http.MethodPut, "/api/v1/admin/image-host", `{"provider":"custom","config":{"upload_url":"`+customServer.URL+`/upload","file_field":"file","response_url_path":"data.url","public_url_prefix":"https://cdn.example.test","headers":{"Authorization":"Bearer custom-secret-token"}}}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("save custom config status = %d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "custom-secret-token") || !strings.Contains(rec.Body.String(), `"has_secret":true`) {
		t.Fatalf("custom PUT response should mask headers: %s", rec.Body.String())
	}
	rec = doRequest(h, http.MethodGet, "/api/v1/admin/image-host", "", adminToken)
	if strings.Contains(rec.Body.String(), "custom-secret-token") || strings.Contains(rec.Body.String(), "Authorization") || !strings.Contains(rec.Body.String(), `"has_secret":true`) {
		t.Fatalf("custom GET response should not leak headers: %s", rec.Body.String())
	}

	// REST upload uses the custom image host.
	rec = doMultipart(h, http.MethodPost, "/api/v1/admin/upload", adminToken, map[string]string{"alt": "custom cover"}, "file", "picture.png", pngData)
	if rec.Code != http.StatusOK {
		t.Fatalf("custom upload status = %d body=%s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &uploadResp); err != nil {
		t.Fatalf("decode custom upload: %v", err)
	}
	if uploadResp.Provider != "custom" || uploadResp.URL != "https://cdn.example.test/uploaded/custom.png" || uploadResp.Markdown != "![custom cover](https://cdn.example.test/uploaded/custom.png)" {
		t.Fatalf("unexpected custom upload response: %+v", uploadResp)
	}
	if received.Load() != 1 || gotAuth != "Bearer custom-secret-token" || gotFile != "picture.png:"+string(pngData) {
		t.Fatalf("custom server got count=%d auth=%q file=%q", received.Load(), gotAuth, gotFile)
	}

	// MCP upload_image uses the same configured provider and returns URL + Markdown.
	encoded := base64.StdEncoding.EncodeToString(pngData)
	body, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 11, "method": "tools/call",
		"params": map[string]any{"name": "upload_image", "arguments": map[string]any{"filename": "mcp.png", "content_base64": encoded, "alt": "MCP 图片"}},
	})
	rec = doRequest(h, http.MethodPost, "/mcp", string(body), adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("mcp upload status = %d body=%s", rec.Code, rec.Body.String())
	}
	var mcpResp struct {
		Result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &mcpResp); err != nil {
		t.Fatalf("decode mcp response: %v body=%s", err, rec.Body.String())
	}
	if mcpResp.Error != nil || mcpResp.Result.IsError || len(mcpResp.Result.Content) == 0 {
		t.Fatalf("mcp upload failed: %s", rec.Body.String())
	}
	var mcpUpload struct {
		URL      string `json:"url"`
		Markdown string `json:"markdown"`
		Provider string `json:"provider"`
	}
	if err := json.Unmarshal([]byte(mcpResp.Result.Content[0].Text), &mcpUpload); err != nil {
		t.Fatalf("decode mcp upload result: %v text=%s", err, mcpResp.Result.Content[0].Text)
	}
	if mcpUpload.Provider != "custom" || mcpUpload.URL != "https://cdn.example.test/uploaded/custom.png" || mcpUpload.Markdown != "![MCP 图片](https://cdn.example.test/uploaded/custom.png)" {
		t.Fatalf("unexpected mcp upload result: %+v", mcpUpload)
	}
	if received.Load() != 2 || gotAuth != "Bearer custom-secret-token" {
		t.Fatalf("custom server count=%d auth=%q", received.Load(), gotAuth)
	}

	// Updating custom config without headers preserves the stored headers.
	rec = doRequest(h, http.MethodPut, "/api/v1/admin/image-host", `{"provider":"custom","config":{"upload_url":"`+customServer.URL+`/upload2","file_field":"file","response_url_path":"data.url","public_url_prefix":"https://cdn.example.test"}}`, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("update custom config status = %d body=%s", rec.Code, rec.Body.String())
	}
	savedCfg, err = st.GetImageHostConfig()
	if err != nil {
		t.Fatalf("get stored custom config: %v", err)
	}
	headers, ok := savedCfg.Config["headers"].(map[string]any)
	if !ok || headers["Authorization"] != "Bearer custom-secret-token" {
		t.Fatalf("custom headers not preserved: %#v", savedCfg.Config["headers"])
	}
	if savedCfg.Config["upload_url"] != customServer.URL+"/upload2" {
		t.Fatalf("custom upload_url not updated: %#v", savedCfg.Config)
	}
}

func TestMCPEvolutionWorkCoverFlow(t *testing.T) {
	st, _, h := setupTestServer(t)
	adminToken, _, err := st.CreateAPIToken("evo-mcp-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	type mcpCallResult struct {
		Result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	callTool := func(id int, name string, args map[string]any) (mcpCallResult, string) {
		payload, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0", "id": id, "method": "tools/call",
			"params": map[string]any{"name": name, "arguments": args},
		})
		rec := doRequest(h, http.MethodPost, "/mcp", string(payload), adminToken)
		if rec.Code != http.StatusOK {
			t.Fatalf("mcp call HTTP status = %d body=%s", rec.Code, rec.Body.String())
		}
		var resp mcpCallResult
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode mcp response: %v", err)
		}
		text := ""
		if len(resp.Result.Content) > 0 {
			text = resp.Result.Content[0].Text
		}
		return resp, text
	}
	baseArgs := map[string]any{
		"slug": "mcp-evolution-cover-flow", "title": "MCP 作品", "work_date": "2026-12-19", "platform": "OpenCode", "model": "demo-model",
		"description": "为了验证本次模型能力而通过 MCP 创建的同题作品", "artifact_html": "<html><body>mcp-evo</body></html>",
	}
	// Missing cover_image must be rejected by validation.
	resp, _ := callTool(21, "create_evolution_work", baseArgs)
	if resp.Error == nil && !resp.Result.IsError {
		t.Fatalf("create_evolution_work without cover_image should fail")
	}
	// Use image upload result as cover_image (Mock custom/local host is covered by image host tests; here use local default).
	uploadRec := doMultipart(h, http.MethodPost, "/api/v1/admin/upload", adminToken, map[string]string{"alt": "作品封面"}, "file", "cover.png", []byte("\x89PNG\r\n\x1a\nfake-png-bytes"))
	if uploadRec.Code != http.StatusOK {
		t.Fatalf("upload cover status = %d body=%s", uploadRec.Code, uploadRec.Body.String())
	}
	var upload struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(uploadRec.Body.Bytes(), &upload); err != nil || upload.URL == "" {
		t.Fatalf("decode upload result: %v body=%s", err, uploadRec.Body.String())
	}
	baseArgs["cover_image"] = upload.URL
	resp, text := callTool(22, "create_evolution_work", baseArgs)
	if resp.Error != nil || resp.Result.IsError {
		t.Fatalf("create_evolution_work with cover_image failed: %+v text=%s", resp, text)
	}
	var created store.EvolutionWork
	if err := json.Unmarshal([]byte(text), &created); err != nil || created.ID <= 0 || created.Slug != "mcp-evolution-cover-flow" || created.CoverImage != upload.URL {
		t.Fatalf("unexpected mcp evolution create result: %s err=%v", text, err)
	}
	// get_evolution_work resolves by public slug instead of ID.
	getResp, getText := callTool(23, "get_evolution_work", map[string]any{"slug": created.Slug})
	if getResp.Error != nil || getResp.Result.IsError {
		t.Fatalf("get_evolution_work by slug failed: %+v text=%s", getResp, getText)
	}
	var detail store.EvolutionWork
	if err := json.Unmarshal([]byte(getText), &detail); err != nil || detail.ID != created.ID || detail.CoverImage != upload.URL || detail.Description != baseArgs["description"] {
		t.Fatalf("stored work mismatch: %s err=%v", getText, err)
	}
	if rec := doRequest(h, http.MethodDelete, "/api/v1/admin/evolution-works/"+jsonInt(created.ID), "", adminToken); rec.Code != http.StatusOK {
		t.Fatalf("cleanup evolution work status = %d", rec.Code)
	}
}
