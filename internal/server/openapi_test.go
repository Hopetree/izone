package server_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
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
	if spec.Components.SecuritySchemes["AdminCookie"] == nil || spec.Components.SecuritySchemes["BearerToken"] == nil {
		t.Fatalf("missing security schemes")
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
	if operations != 81 {
		t.Fatalf("openapi operations = %d, want 81", operations)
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
	for _, want := range []string{"page", "page_size", "sort", "category_id", "tag_id", "subject_id", "topic_id"} {
		if !paramNames[want] {
			t.Errorf("GET /articles missing query param %s", want)
		}
	}
	if sec, ok := articlesOp["security"].([]any); !ok || len(sec) != 0 {
		t.Errorf("public articles endpoint should have empty security, got %#v", articlesOp["security"])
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
	if len(sec) != 2 {
		t.Errorf("POST /admin/articles security = %#v", createArticle["security"])
	}
	resp200, _ := createArticle["responses"].(map[string]any)["200"].(map[string]any)
	respContent, _ := resp200["content"].(map[string]any)
	respSchema, _ := respContent["application/json"].(map[string]any)["schema"].(map[string]any)
	if respSchema["$ref"] != "#/components/schemas/IDResponse" {
		t.Errorf("POST /admin/articles response schema = %#v", respSchema)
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
