package server_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Hopetree/izone/internal/store"
)

func TestOpenAPISpecCoversAllEndpoints(t *testing.T) {
	_, _, h := setupTestServer(t)
	rec := doRequest(h, http.MethodGet, "/openapi.json", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("openapi status = %d body=%s", rec.Code, rec.Body.String())
	}
	var spec struct {
		OpenAPI    string                               `json:"openapi"`
		Paths      map[string]map[string]map[string]any `json:"paths"`
		Components struct {
			Schemas         map[string]map[string]any `json:"schemas"`
			SecuritySchemes map[string]any            `json:"securitySchemes"`
		} `json:"components"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		t.Fatalf("decode openapi: %v", err)
	}
	if !strings.HasPrefix(spec.OpenAPI, "3.0") {
		t.Fatalf("openapi version = %q", spec.OpenAPI)
	}
	if spec.Components.SecuritySchemes["BearerToken"] == nil || spec.Components.SecuritySchemes["AdminCookie"] != nil {
		t.Fatalf("security schemes should contain only BearerToken, got %#v", spec.Components.SecuritySchemes)
	}

	operations := 0
	operationIDs := map[string]bool{}
	for path, methods := range spec.Paths {
		for method, op := range methods {
			operations++
			if method != "get" && method != "post" && method != "put" && method != "delete" && method != "patch" {
				t.Fatalf("unexpected method %s %s", method, path)
			}
			for _, key := range []string{"summary", "description", "operationId", "responses", "tags"} {
				if _, ok := op[key]; !ok {
					t.Errorf("%s %s missing %s", method, path, key)
				}
			}
			id, _ := op["operationId"].(string)
			if id == "" || operationIDs[id] {
				t.Errorf("invalid or duplicate operationId %q for %s %s", id, method, path)
			}
			operationIDs[id] = true
			responses, ok := op["responses"].(map[string]any)
			if !ok {
				t.Errorf("%s %s missing responses", method, path)
				continue
			}
			okResp, ok := responses["200"].(map[string]any)
			if !ok {
				t.Errorf("%s %s missing 200 response", method, path)
				continue
			}
			if desc, _ := okResp["description"].(string); strings.TrimSpace(desc) == "" {
				t.Errorf("%s %s 200 response missing description", method, path)
			}
		}
	}
	if operations != 113 {
		t.Fatalf("openapi operations = %d, want 113", operations)
	}

	// Public example: GET /api/v1/articles has query params and response schema.
	articlesOp := spec.Paths["/api/v1/articles"]["get"]
	params, _ := articlesOp["parameters"].([]any)
	paramNames := map[string]bool{}
	for _, raw := range params {
		p, _ := raw.(map[string]any)
		name, _ := p["name"].(string)
		paramNames[name] = true
	}
	for _, want := range []string{"page", "page_size", "sort", "exclude_ids", "hero", "category_id", "tag_id", "subject_id", "topic_id"} {
		if !paramNames[want] {
			t.Errorf("GET /articles missing query param %s", want)
		}
	}
	if sec, ok := articlesOp["security"].([]any); !ok || len(sec) != 0 {
		t.Errorf("public articles endpoint should have empty security, got %#v", articlesOp["security"])
	}

	// Article detail supports raw=1 to return original Markdown for export.
	detailOp := spec.Paths["/api/v1/articles/{slug}"]["get"]
	detailParams, _ := detailOp["parameters"].([]any)
	hasRawParam := false
	for _, raw := range detailParams {
		param, _ := raw.(map[string]any)
		if param["name"] == "raw" {
			hasRawParam = true
		}
	}
	if !hasRawParam {
		t.Errorf("GET /articles/{slug} missing query param raw")
	}
	detailAllOf, _ := spec.Components.Schemas["ArticleDetail"]["allOf"].([]any)
	hasBodyField := false
	for _, raw := range detailAllOf {
		part, _ := raw.(map[string]any)
		props, _ := part["properties"].(map[string]any)
		if props["body"] != nil {
			hasBodyField = true
		}
	}
	if !hasBodyField {
		t.Errorf("ArticleDetail schema missing body field")
	}

	// Admin write example: POST /api/v1/admin/articles has request body schema, security and ID response.
	createArticle := spec.Paths["/api/v1/admin/articles"]["post"]
	if createArticle["x-min-role"] != "管理" || createArticle["x-permission"] != "写入" {
		t.Errorf("unexpected permission metadata: %v %v", createArticle["x-min-role"], createArticle["x-permission"])
	}
	reqBody, _ := createArticle["requestBody"].(map[string]any)
	content, _ := reqBody["content"].(map[string]any)
	appJSON, _ := content["application/json"].(map[string]any)
	schema, _ := appJSON["schema"].(map[string]any)
	if schema["$ref"] != "#/components/schemas/ArticleInput" {
		t.Errorf("POST /admin/articles request schema = %#v", schema)
	}
	sec, _ := createArticle["security"].([]any)
	if len(sec) != 1 {
		t.Errorf("POST /admin/articles security = %#v", createArticle["security"])
	}
	resp200, _ := createArticle["responses"].(map[string]any)["200"].(map[string]any)
	respContent, _ := resp200["content"].(map[string]any)
	respSchema, _ := respContent["application/json"].(map[string]any)["schema"].(map[string]any)
	if respSchema["$ref"] != "#/components/schemas/IDResponse" {
		t.Errorf("POST /admin/articles response schema = %#v", respSchema)
	}

	// Login/logout cookie endpoints are not part of the token-only API docs.
	if spec.Paths["/api/v1/admin/login"] != nil || spec.Paths["/api/v1/admin/logout"] != nil {
		t.Errorf("cookie login/logout endpoints should not be documented")
	}
	// New uploaded evolution works (with cover_image) and image host endpoints are documented.
	evoInputProps, _ := spec.Components.Schemas["EvolutionWorkInput"]["properties"].(map[string]any)
	if evoInputProps["cover_image"] == nil {
		t.Errorf("EvolutionWorkInput schema missing cover_image")
	}
	evoWorkProps, _ := spec.Components.Schemas["EvolutionWork"]["properties"].(map[string]any)
	if evoWorkProps["cover_image"] == nil {
		t.Errorf("EvolutionWork schema missing cover_image")
	}
	evoCreate := spec.Paths["/api/v1/admin/evolution-works"]["post"]
	if evoCreate == nil {
		t.Fatalf("missing POST /api/v1/admin/evolution-works")
	}
	evoBody, _ := evoCreate["requestBody"].(map[string]any)
	evoContent, _ := evoBody["content"].(map[string]any)
	if evoContent["multipart/form-data"] == nil || evoContent["application/json"] == nil {
		t.Errorf("evolution work create should support multipart and json: %#v", evoContent)
	}
	if evoWorkProps["slug"] == nil || evoInputProps["slug"] == nil {
		t.Errorf("EvolutionWork schemas missing slug")
	}
	if spec.Paths["/api/v1/evolution-works/{slug}"]["get"] == nil {
		t.Errorf("missing slug-based public evolution detail operation")
	}
	if spec.Paths["/api/v1/admin/image-host"]["put"] == nil || spec.Paths["/evolution/{slug}/"]["get"] == nil {
		t.Errorf("missing image host or evolution artifact operation")
	}
	if spec.Paths["/api/v1/admin/feedback"]["get"] == nil || spec.Paths["/api/v1/admin/feedback/{id}"]["put"] == nil || spec.Paths["/api/v1/admin/feedback/batch-delete"]["post"] == nil {
		t.Errorf("missing feedback admin operations")
	}
	if spec.Components.Schemas["Feedback"] == nil || spec.Components.Schemas["FeedbackAgent"] == nil || spec.Components.Schemas["FeedbackUpdateRequest"] == nil {
		t.Errorf("missing feedback schemas")
	}
	if spec.Paths["/api/v1/admin/article-prompts"]["get"] == nil || spec.Paths["/api/v1/admin/article-prompts/{id}"]["put"] == nil || spec.Paths["/api/v1/admin/audit-logs"]["get"] == nil || spec.Paths["/api/v1/admin/audit-logs/cleanup"]["post"] == nil {
		t.Errorf("missing article prompt or audit log admin operations")
	}
	if spec.Components.Schemas["ArticlePrompt"] == nil || spec.Components.Schemas["AuditLog"] == nil || spec.Components.Schemas["AuditCleanupRequest"] == nil {
		t.Errorf("missing article prompt or audit log schemas")
	}
	auditProps, _ := spec.Components.Schemas["AuditLog"]["properties"].(map[string]any)
	resourceEnum, _ := auditProps["resource_type"].(map[string]any)["enum"].([]any)
	actionEnum, _ := auditProps["action"].(map[string]any)["enum"].([]any)
	if len(resourceEnum) != 20 || len(actionEnum) != 8 {
		t.Errorf("AuditLog enums = resources %d actions %d, want 20/8", len(resourceEnum), len(actionEnum))
	}
	for _, want := range []string{"article", "nav_link", "evolution_work", "token", "auth"} {
		found := false
		for _, raw := range resourceEnum {
			if raw == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("AuditLog resource_type enum missing %s", want)
		}
	}
	for _, want := range []string{"rotate", "revoke", "upload", "change_password"} {
		found := false
		for _, raw := range actionEnum {
			if raw == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("AuditLog action enum missing %s", want)
		}
	}
	if spec.Paths["/api/v1/admin/upload"]["post"] == nil {
		t.Errorf("missing upload operation")
	}
	if spec.Paths["/api/v1/admin/password"]["put"] == nil {
		t.Errorf("missing change password operation")
	}
	if spec.Components.Schemas["ChangePasswordRequest"] == nil {
		t.Errorf("missing ChangePasswordRequest schema")
	}
	// Token list requires admin role even for GET and documents 403.
	tokenList := spec.Paths["/api/v1/admin/tokens"]["get"]
	if tokenList["x-min-role"] != "管理" {
		t.Errorf("GET /admin/tokens x-min-role = %v", tokenList["x-min-role"])
	}
	if _, ok := tokenList["responses"].(map[string]any)["403"]; !ok {
		t.Errorf("GET /admin/tokens missing 403 response")
	}

	// Request schema fields must carry descriptions for agent use.
	articleInput := spec.Components.Schemas["ArticleInput"]
	props, _ := articleInput["properties"].(map[string]any)
	for _, field := range []string{"title", "body", "category_id", "tag_ids", "topic_id"} {
		prop, ok := props[field].(map[string]any)
		if !ok {
			t.Errorf("ArticleInput missing property %s", field)
			continue
		}
		if desc, _ := prop["description"].(string); strings.TrimSpace(desc) == "" {
			t.Errorf("ArticleInput.%s missing description", field)
		}
	}
	required, _ := articleInput["required"].([]any)
	if len(required) < 3 {
		t.Errorf("ArticleInput required fields = %#v", required)
	}

	// Every $ref must resolve to a defined component schema.
	var checkRefs func(v any)
	checkRefs = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if ref, ok := x["$ref"].(string); ok {
				const prefix = "#/components/schemas/"
				if !strings.HasPrefix(ref, prefix) {
					t.Errorf("unsupported ref %q", ref)
				} else if _, exists := spec.Components.Schemas[strings.TrimPrefix(ref, prefix)]; !exists {
					t.Errorf("unresolved schema ref %q", ref)
				}
			}
			for _, child := range x {
				checkRefs(child)
			}
		case []any:
			for _, child := range x {
				checkRefs(child)
			}
		}
	}
	var rawSpec any
	_ = json.Unmarshal(rec.Body.Bytes(), &rawSpec)
	checkRefs(rawSpec)
}

func TestDocsAdvertiseTokenOnlyAuth(t *testing.T) {
	st, _, h := setupTestServer(t)
	token, _, err := st.CreateAPIToken("docs-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	rec := doRequest(h, http.MethodGet, "/api/v1/admin/docs/api", "", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("api docs status = %d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if strings.Contains(strings.ToLower(body), "cookie") || strings.Contains(body, "admin/login") || strings.Contains(body, "login_endpoint") {
		t.Fatalf("API docs should be token-only without cookie/login references: %s", body)
	}
	var apiDocs struct {
		Auth           string `json:"auth"`
		TotalEndpoints int    `json:"total_endpoints"`
		Categories     []struct {
			Key       string `json:"key"`
			Endpoints []struct {
				Path       string `json:"path"`
				Auth       string `json:"auth"`
				MinRole    string `json:"min_role"`
				Permission string `json:"permission"`
			} `json:"endpoints"`
		} `json:"categories"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &apiDocs); err != nil {
		t.Fatalf("decode api docs: %v", err)
	}
	if !strings.Contains(apiDocs.Auth, "Authorization: Bearer") || apiDocs.TotalEndpoints != 113 || len(apiDocs.Categories) != 20 {
		t.Fatalf("unexpected API docs summary: auth=%q total=%d categories=%d", apiDocs.Auth, apiDocs.TotalEndpoints, len(apiDocs.Categories))
	}
	foundEvolution, foundImageHost := false, false
	for _, cat := range apiDocs.Categories {
		if cat.Key == "evolution_works" && len(cat.Endpoints) == 8 {
			foundEvolution = true
		}
		if cat.Key == "image_host" && len(cat.Endpoints) == 3 {
			foundImageHost = true
			for _, ep := range cat.Endpoints {
				if ep.Path == "/admin/upload" && ep.MinRole != "管理" {
					t.Errorf("upload min role = %q, want 管理", ep.MinRole)
				}
				if ep.Path == "/admin/image-host" && ep.MinRole != "管理" {
					t.Errorf("image-host min role = %q, want 管理", ep.MinRole)
				}
			}
		}
	}
	if !foundEvolution || !foundImageHost {
		t.Fatalf("missing new docs categories: evolution=%v imageHost=%v", foundEvolution, foundImageHost)
	}

	rec = doRequest(h, http.MethodGet, "/api/v1/admin/docs/mcp", "", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("mcp docs status = %d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(strings.ToLower(rec.Body.String()), "cookie") {
		t.Fatalf("MCP docs should not mention cookie auth: %s", rec.Body.String())
	}
	var mcpDocs struct {
		AuthMethods   []string `json:"auth_methods"`
		TotalTools    int      `json:"total_tools"`
		ReadOnlyTools int      `json:"read_only_tools"`
		WriteTools    int      `json:"write_tools"`
		Categories    []struct {
			Key   string `json:"key"`
			Tools []struct {
				Name    string `json:"name"`
				MinRole string `json:"min_role"`
			} `json:"tools"`
		} `json:"categories"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &mcpDocs); err != nil {
		t.Fatalf("decode mcp docs: %v", err)
	}
	if len(mcpDocs.AuthMethods) != 1 || !strings.Contains(mcpDocs.AuthMethods[0], "Bearer") ||
		mcpDocs.TotalTools != 76 || mcpDocs.ReadOnlyTools != 33 || mcpDocs.WriteTools != 43 || len(mcpDocs.Categories) != 16 {
		t.Fatalf("unexpected MCP docs summary: auth=%v total=%d read=%d write=%d categories=%d",
			mcpDocs.AuthMethods, mcpDocs.TotalTools, mcpDocs.ReadOnlyTools, mcpDocs.WriteTools, len(mcpDocs.Categories))
	}
	foundMCPImageHost, foundMCPEvolution := false, false
	for _, cat := range mcpDocs.Categories {
		if cat.Key == "image_host" {
			foundMCPImageHost = true
			for _, tool := range cat.Tools {
				if tool.Name == "upload_image" && tool.MinRole != "管理" {
					t.Errorf("upload_image min role = %q, want 管理", tool.MinRole)
				}
			}
		}
		if cat.Key == "evolution_works" && len(cat.Tools) == 5 {
			foundMCPEvolution = true
		}
	}
	if !foundMCPImageHost || !foundMCPEvolution {
		t.Fatalf("missing new MCP categories: imageHost=%v evolution=%v", foundMCPImageHost, foundMCPEvolution)
	}

	// OpenAPI must not mention cookie auth at all.
	rec = doRequest(h, http.MethodGet, "/openapi.json", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("openapi status = %d", rec.Code)
	}
	if strings.Contains(strings.ToLower(rec.Body.String()), "cookie") {
		t.Fatalf("OpenAPI should not mention cookie auth")
	}
	rec = doRequest(h, http.MethodPost, "/mcp", `{"jsonrpc":"2.0","id":1,"method":"ping"}`, "")
	if rec.Code != http.StatusUnauthorized || strings.Contains(strings.ToLower(rec.Body.String()), "cookie") {
		t.Fatalf("MCP unauthorized response should be token-only: status=%d body=%s", rec.Code, rec.Body.String())
	}
}
