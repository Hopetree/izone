package server

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Hopetree/izone/internal/store"
)

func articlePromptActor(call *mcpCallContext) store.AuditActor {
	return feedbackActorFromCall(call)
}

func friendlyArticlePromptError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if strings.Contains(msg, "UNIQUE constraint failed: article_prompts.slug") {
		return errors.New("slug 已存在，请更换")
	}
	return err
}

func articlePromptMCPError(err error) error {
	if err == nil {
		return nil
	}
	var te *mcpToolError
	if errors.As(err, &te) {
		return err
	}
	msg := err.Error()
	if strings.Contains(msg, "slug 已存在") {
		return newMCPToolError("conflict", msg, "请先调用 list_article_prompts 查看已有 slug，或更换唯一 slug")
	}
	return newMCPToolError("invalid_arguments", msg, "请检查 name、slug、description、content、is_enabled、sort_order 的取值与长度")
}

// ---------- MCP article prompt tools ----------

func mcpToolListArticlePrompts(s *Server, args map[string]any, _ *mcpCallContext) (any, error) {
	if err := mcpRejectUnknownArgs(args, "page", "page_size", "query", "is_enabled"); err != nil {
		return nil, err
	}
	page, err := mcpPositiveInt(args, "page", 1, 1000000)
	if err != nil {
		return nil, err
	}
	pageSize, err := mcpPositiveInt(args, "page_size", 20, 200)
	if err != nil {
		return nil, err
	}
	query, _, err := mcpStringArg(args, "query")
	if err != nil {
		return nil, err
	}
	var enabled *bool
	if v, ok, err := mcpGetBool(args, "is_enabled"); err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "参数 is_enabled 必须为布尔值")
	} else if ok {
		enabled = &v
	}
	res, err := s.store.ListArticlePrompts(store.ArticlePromptFilter{
		Page: page, PageSize: pageSize, Query: query, Enabled: enabled,
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func mcpToolGetArticlePrompt(s *Server, args map[string]any, _ *mcpCallContext) (any, error) {
	if err := mcpRejectUnknownArgs(args, "id", "slug"); err != nil {
		return nil, err
	}
	id, idOK, err := mcpGetInt64(args, "id")
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "参数 id 必须为正整数")
	}
	slug, slugOK, err := mcpGetString(args, "slug")
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "参数 slug 必须为字符串")
	}
	hasID := idOK && id > 0
	hasSlug := slugOK && strings.TrimSpace(slug) != ""
	if hasID == hasSlug {
		return nil, newMCPToolError("invalid_arguments", "请且仅提供 id 或 slug 之一", "普通创作 Agent 推荐使用 slug 精确读取指定提示词；可先用 list_article_prompts 获取 slug")
	}
	var p *store.ArticlePrompt
	if hasID {
		p, err = s.store.GetArticlePrompt(id)
	} else {
		p, err = s.store.GetArticlePromptBySlug(slug)
	}
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, newMCPToolError("not_found", "写作提示词不存在", "请先调用 list_article_prompts 查询可用的 id 与 slug")
	}
	return p, nil
}

func mcpToolCreateArticlePrompt(s *Server, args map[string]any, call *mcpCallContext) (any, error) {
	if err := mcpRejectUnknownArgs(args, "name", "slug", "description", "content", "is_enabled", "sort_order"); err != nil {
		return nil, err
	}
	name, _, err := mcpStringArg(args, "name")
	if err != nil {
		return nil, err
	}
	slug, _, err := mcpStringArg(args, "slug")
	if err != nil {
		return nil, err
	}
	desc, _, err := mcpStringArg(args, "description")
	if err != nil {
		return nil, err
	}
	content, _, err := mcpStringArg(args, "content")
	if err != nil {
		return nil, err
	}
	enabled, err := mcpBoolOr(args, "is_enabled", true)
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "参数 is_enabled 必须为布尔值")
	}
	sortOrder, err := mcpIntOr(args, "sort_order", 99)
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "参数 sort_order 必须为整数")
	}
	p := &store.ArticlePrompt{
		Name: name, Slug: slug, Description: desc, Content: content,
		IsEnabled: enabled, SortOrder: sortOrder,
	}
	if err := store.ValidateArticlePrompt(p); err != nil {
		return nil, articlePromptMCPError(err)
	}
	id, err := s.store.CreateArticlePrompt(p, articlePromptActor(call))
	if err != nil {
		return nil, articlePromptMCPError(friendlyArticlePromptError(err))
	}
	saved, err := s.store.GetArticlePrompt(id)
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func mcpToolUpdateArticlePrompt(s *Server, args map[string]any, call *mcpCallContext) (any, error) {
	if err := mcpRejectUnknownArgs(args, "id", "name", "slug", "description", "content", "is_enabled", "sort_order"); err != nil {
		return nil, err
	}
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "请传入正整数提示词 ID（可先调用 list_article_prompts 查询）")
	}
	nameV, hasName, err := mcpGetString(args, "name")
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "参数 name 必须为字符串")
	}
	slugV, hasSlug, err := mcpGetString(args, "slug")
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "参数 slug 必须为字符串")
	}
	descV, hasDesc, err := mcpGetString(args, "description")
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "参数 description 必须为字符串")
	}
	contentV, hasContent, err := mcpGetString(args, "content")
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "参数 content 必须为字符串")
	}
	enabledV, hasEnabled, err := mcpGetBool(args, "is_enabled")
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "参数 is_enabled 必须为布尔值")
	}
	sortV, hasSort, err := mcpGetInt(args, "sort_order")
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "参数 sort_order 必须为整数")
	}
	updated, err := s.store.UpdateArticlePrompt(id, func(p *store.ArticlePrompt) error {
		if hasName {
			p.Name = nameV
		}
		if hasSlug {
			p.Slug = slugV
		}
		if hasDesc {
			p.Description = descV
		}
		if hasContent {
			p.Content = contentV
		}
		if hasEnabled {
			p.IsEnabled = enabledV
		}
		if hasSort {
			p.SortOrder = sortV
		}
		return nil
	}, articlePromptActor(call))
	if errors.Is(err, store.ErrArticlePromptNotFound) {
		return nil, newMCPToolError("not_found", "写作提示词不存在", "请先调用 list_article_prompts 查询可用的提示词 ID")
	}
	if err != nil {
		return nil, articlePromptMCPError(friendlyArticlePromptError(err))
	}
	return updated, nil
}

func mcpToolDeleteArticlePrompt(s *Server, args map[string]any, call *mcpCallContext) (any, error) {
	if err := mcpRejectUnknownArgs(args, "id"); err != nil {
		return nil, err
	}
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "请传入正整数提示词 ID（可先调用 list_article_prompts 查询）")
	}
	deleted, err := s.store.DeleteArticlePrompt(id, articlePromptActor(call))
	if err != nil {
		return nil, err
	}
	if !deleted {
		return nil, newMCPToolError("not_found", "写作提示词不存在", "请先调用 list_article_prompts 查询可用的提示词 ID")
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

// ---------- Admin REST article prompt handlers ----------

func parseOptionalBoolQuery(r *http.Request, key string) (*bool, error) {
	raw := strings.ToLower(strings.TrimSpace(r.URL.Query().Get(key)))
	if raw == "" {
		return nil, nil
	}
	switch raw {
	case "1", "true", "yes":
		v := true
		return &v, nil
	case "0", "false", "no":
		v := false
		return &v, nil
	default:
		return nil, errors.New("参数 " + key + " 必须为 true/false 或 1/0")
	}
}

func (s *Server) handleAdminListArticlePrompts(w http.ResponseWriter, r *http.Request) {
	page, pageSize, err := parsePageParams(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	enabled, err := parseOptionalBoolQuery(r, "is_enabled")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.store.ListArticlePrompts(store.ArticlePromptFilter{
		Page: page, PageSize: pageSize, Query: r.URL.Query().Get("q"), Enabled: enabled,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleAdminGetArticlePrompt(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	p, err := s.store.GetArticlePrompt(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if p == nil {
		writeError(w, http.StatusNotFound, "写作提示词不存在")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handleAdminCreateArticlePrompt(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Slug        string `json:"slug"`
		Description string `json:"description"`
		Content     string `json:"content"`
		IsEnabled   *bool  `json:"is_enabled"`
		SortOrder   *int   `json:"sort_order"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	p := &store.ArticlePrompt{
		Name: req.Name, Slug: req.Slug, Description: req.Description, Content: req.Content,
		IsEnabled: true, SortOrder: 99,
	}
	if req.IsEnabled != nil {
		p.IsEnabled = *req.IsEnabled
	}
	if req.SortOrder != nil {
		p.SortOrder = *req.SortOrder
	}
	if err := store.ValidateArticlePrompt(p); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	actor := feedbackActorFromPrincipal(s.currentPrincipal(r))
	id, err := s.store.CreateArticlePrompt(p, actor)
	if err != nil {
		writeError(w, http.StatusBadRequest, friendlyArticlePromptError(err).Error())
		return
	}
	saved, err := s.store.GetArticlePrompt(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleAdminUpdateArticlePrompt(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	var req struct {
		Name        *string `json:"name"`
		Slug        *string `json:"slug"`
		Description *string `json:"description"`
		Content     *string `json:"content"`
		IsEnabled   *bool   `json:"is_enabled"`
		SortOrder   *int    `json:"sort_order"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	actor := feedbackActorFromPrincipal(s.currentPrincipal(r))
	updated, err := s.store.UpdateArticlePrompt(id, func(p *store.ArticlePrompt) error {
		if req.Name != nil {
			p.Name = *req.Name
		}
		if req.Slug != nil {
			p.Slug = *req.Slug
		}
		if req.Description != nil {
			p.Description = *req.Description
		}
		if req.Content != nil {
			p.Content = *req.Content
		}
		if req.IsEnabled != nil {
			p.IsEnabled = *req.IsEnabled
		}
		if req.SortOrder != nil {
			p.SortOrder = *req.SortOrder
		}
		return nil
	}, actor)
	if errors.Is(err, store.ErrArticlePromptNotFound) {
		writeError(w, http.StatusNotFound, "写作提示词不存在")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, friendlyArticlePromptError(err).Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleAdminDeleteArticlePrompt(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	actor := feedbackActorFromPrincipal(s.currentPrincipal(r))
	deleted, err := s.store.DeleteArticlePrompt(id, actor)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "写作提示词不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "deleted": true, "id": id})
}
