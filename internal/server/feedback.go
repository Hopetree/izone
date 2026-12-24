package server

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/Hopetree/izone/internal/store"
)

// mcpToolError is an Agent-friendly tool error with a stable code and actionable hint.
type mcpToolError struct {
	Code    string
	Message string
	Hint    string
}

func (e *mcpToolError) Error() string { return e.Message }

func newMCPToolError(code, message, hint string) error {
	return &mcpToolError{Code: code, Message: message, Hint: hint}
}

func mcpRejectUnknownArgs(args map[string]any, allowed ...string) error {
	set := make(map[string]bool, len(allowed))
	for _, key := range allowed {
		set[key] = true
	}
	unknown := make([]string, 0)
	for key := range args {
		if !set[key] {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) > 0 {
		return newMCPToolError("invalid_arguments", "包含未知参数："+strings.Join(unknown, "、"), "请仅使用工具 InputSchema 中列出的参数")
	}
	return nil
}

func mcpPositiveInt(args map[string]any, key string, def, max int) (int, error) {
	v, ok, err := mcpGetInt(args, key)
	if err != nil {
		return 0, newMCPToolError("invalid_arguments", err.Error(), "参数 "+key+" 必须为整数")
	}
	if !ok {
		return def, nil
	}
	if v < 1 || (max > 0 && v > max) {
		if max > 0 {
			return 0, newMCPToolError("invalid_arguments", fmt.Sprintf("参数 %s 必须在 1-%d 之间", key, max), "请修正范围后重试")
		}
		return 0, newMCPToolError("invalid_arguments", "参数 "+key+" 必须为正整数", "请修正参数后重试")
	}
	return v, nil
}

func mcpStringArg(args map[string]any, key string) (string, bool, error) {
	v, ok, err := mcpGetString(args, key)
	if err != nil {
		return "", true, newMCPToolError("invalid_arguments", err.Error(), "参数 "+key+" 必须为字符串")
	}
	return v, ok, nil
}

func feedbackActorFromPrincipal(p *AuthPrincipal) store.FeedbackActor {
	actor := store.FeedbackActor{}
	if p == nil {
		return actor
	}
	actor.Role = p.Role
	if p.User != nil {
		actor.UserID = p.User.ID
		actor.Username = p.User.Username
	}
	if p.Token != nil {
		actor.TokenID = p.Token.ID
		actor.TokenName = p.Token.Name
		actor.TokenPrefix = p.Token.TokenPrefix
		actor.TokenRole = p.Token.Role
	}
	return actor
}

func requestClientIP(r *http.Request) string {
	if r == nil {
		return ""
	}
	if v := strings.TrimSpace(r.Header.Get("X-Real-IP")); v != "" {
		return v
	}
	if v := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); v != "" {
		if idx := strings.IndexByte(v, ','); idx >= 0 {
			v = v[:idx]
		}
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func callContextFromRequest(p *AuthPrincipal, r *http.Request) *mcpCallContext {
	ctx := &mcpCallContext{Principal: p, PlatformVersion: appVersion}
	if r == nil {
		return ctx
	}
	ctx.UserAgent = r.UserAgent()
	ctx.ClientIP = requestClientIP(r)
	ctx.ClientName = strings.TrimSpace(r.Header.Get("X-MCP-Client-Name"))
	ctx.ClientVersion = strings.TrimSpace(r.Header.Get("X-MCP-Client-Version"))
	if ctx.ClientName == "" {
		ctx.ClientName = strings.TrimSpace(r.Header.Get("X-Client-Name"))
	}
	if ctx.ClientVersion == "" {
		ctx.ClientVersion = strings.TrimSpace(r.Header.Get("X-Client-Version"))
	}
	if ctx.ClientName == "" && ctx.UserAgent != "" {
		first := strings.Fields(ctx.UserAgent)
		if len(first) > 0 {
			name := first[0]
			if i := strings.IndexByte(name, '/'); i >= 0 {
				if ctx.ClientVersion == "" && i+1 < len(name) {
					ctx.ClientVersion = name[i+1:]
				}
				name = name[:i]
			}
			ctx.ClientName = name
		}
	}
	return ctx
}

func feedbackActorFromCall(call *mcpCallContext) store.FeedbackActor {
	if call == nil {
		return store.FeedbackActor{}
	}
	actor := feedbackActorFromPrincipal(call.Principal)
	actor.ClientName = call.ClientName
	actor.ClientVersion = call.ClientVersion
	actor.ClientUserAgent = call.UserAgent
	actor.ClientIP = call.ClientIP
	actor.PlatformVersion = call.PlatformVersion
	if actor.PlatformVersion == "" {
		actor.PlatformVersion = appVersion
	}
	return actor
}

func feedbackTokenID(call *mcpCallContext) int64 {
	if call != nil && call.Principal != nil && call.Principal.Token != nil {
		return call.Principal.Token.ID
	}
	return 0
}

func mcpFeedbackValidationError(err error) error {
	if err == nil {
		return nil
	}
	return newMCPToolError("invalid_arguments", err.Error(), "请检查分类、优先级、字符长度及内容中是否包含访问令牌、密码、私钥等敏感值")
}

// ---------- MCP feedback tools ----------

func mcpToolListFeedback(s *Server, args map[string]any, call *mcpCallContext) (any, error) {
	if err := mcpRejectUnknownArgs(args, "page", "page_size", "query", "tool_name", "category", "priority", "status", "only_mine"); err != nil {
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
	toolName, _, err := mcpStringArg(args, "tool_name")
	if err != nil {
		return nil, err
	}
	category, _, err := mcpStringArg(args, "category")
	if err != nil {
		return nil, err
	}
	priority, _, err := mcpStringArg(args, "priority")
	if err != nil {
		return nil, err
	}
	status, _, err := mcpStringArg(args, "status")
	if err != nil {
		return nil, err
	}
	onlyMine, err := mcpBoolOr(args, "only_mine", false)
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "参数 only_mine 必须为布尔值")
	}
	if category != "" && !store.IsValidFeedbackCategory(category) {
		return nil, newMCPToolError("invalid_arguments", "参数 category 无效，仅支持："+strings.Join(store.FeedbackCategories, "、"), "请使用合法的分类枚举值")
	}
	if priority != "" && !store.IsValidFeedbackPriority(priority) {
		return nil, newMCPToolError("invalid_arguments", "参数 priority 无效，仅支持："+strings.Join(store.FeedbackPriorities, "、"), "请使用 low / medium / high")
	}
	if status != "" && !store.IsValidFeedbackStatus(status) {
		return nil, newMCPToolError("invalid_arguments", "参数 status 无效，仅支持："+strings.Join(store.FeedbackStatuses, "、"), "请使用合法的状态枚举值")
	}
	res, err := s.store.ListFeedback(store.FeedbackFilter{
		Page: page, PageSize: pageSize, Query: query, ToolName: toolName,
		Category: category, Priority: priority, Status: status,
		OnlyMine: onlyMine, TokenID: feedbackTokenID(call),
	})
	if err != nil {
		return nil, err
	}
	tokenID := feedbackTokenID(call)
	items := make([]store.AgentFeedback, 0, len(res.Items))
	for i := range res.Items {
		items = append(items, res.Items[i].AgentView(tokenID))
	}
	return map[string]any{
		"items": items, "total": res.Total, "page": res.Page, "page_size": res.PageSize, "pages": res.Pages,
	}, nil
}

func mcpToolGetFeedback(s *Server, args map[string]any, call *mcpCallContext) (any, error) {
	if err := mcpRejectUnknownArgs(args, "id"); err != nil {
		return nil, err
	}
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "请传入正整数反馈 ID（可从 list_feedback 返回的 items[].id 获取）")
	}
	f, err := s.store.GetFeedback(id)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, newMCPToolError("not_found", "问题反馈不存在", "请先调用 list_feedback 查询可用反馈 ID")
	}
	return f.AgentView(feedbackTokenID(call)), nil
}

func mcpToolSubmitFeedback(s *Server, args map[string]any, call *mcpCallContext) (any, error) {
	if err := mcpRejectUnknownArgs(args, "category", "priority", "tool_name", "title", "detail", "suggestion", "idempotency_key"); err != nil {
		return nil, err
	}
	readStr := func(key string) (string, error) {
		v, _, err := mcpStringArg(args, key)
		if err != nil {
			return "", err
		}
		return v, nil
	}
	category, err := readStr("category")
	if err != nil {
		return nil, err
	}
	priority, err := readStr("priority")
	if err != nil {
		return nil, err
	}
	toolName, err := readStr("tool_name")
	if err != nil {
		return nil, err
	}
	title, err := readStr("title")
	if err != nil {
		return nil, err
	}
	detail, err := readStr("detail")
	if err != nil {
		return nil, err
	}
	suggestion, err := readStr("suggestion")
	if err != nil {
		return nil, err
	}
	idempotencyKey, err := readStr("idempotency_key")
	if err != nil {
		return nil, err
	}
	f := &store.Feedback{
		Category: category, Priority: priority, ToolName: toolName,
		Title: title, Detail: detail, Suggestion: suggestion,
	}
	actor := feedbackActorFromCall(call)
	saved, replayed, err := s.store.CreateFeedback(f, actor, idempotencyKey)
	if err != nil {
		if strings.Contains(err.Error(), "唯一") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, newMCPToolError("conflict", "提交冲突，请重试", "可先调用 list_feedback 查重")
		}
		return nil, mcpFeedbackValidationError(err)
	}
	view := saved.AgentView(actor.TokenID)
	return map[string]any{
		"id": saved.ID, "status": saved.Status, "idempotent_replay": replayed,
		"feedback": view,
		"next":     "请调用 get_feedback 或 list_feedback 查询处理进度；处理完成后可查看 resolution_note。",
	}, nil
}

func mcpToolUpdateFeedback(s *Server, args map[string]any, call *mcpCallContext) (any, error) {
	if err := mcpRejectUnknownArgs(args, "id", "status", "resolution_note"); err != nil {
		return nil, err
	}
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "请传入正整数反馈 ID")
	}
	var statusPtr, notePtr *string
	if v, ok, err := mcpGetString(args, "status"); err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "参数 status 必须为字符串")
	} else if ok {
		if !store.IsValidFeedbackStatus(strings.TrimSpace(v)) {
			return nil, newMCPToolError("invalid_arguments", "参数 status 无效，仅支持："+strings.Join(store.FeedbackStatuses, "、"), "请使用 open / in_progress / resolved / ignored")
		}
		statusPtr = &v
	}
	if v, ok, err := mcpGetString(args, "resolution_note"); err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "参数 resolution_note 必须为字符串")
	} else if ok {
		notePtr = &v
	}
	if statusPtr == nil && notePtr == nil {
		f, err := s.store.GetFeedback(id)
		if err != nil {
			return nil, err
		}
		if f == nil {
			return nil, newMCPToolError("not_found", "问题反馈不存在", "请先调用 list_feedback 查询可用反馈 ID")
		}
		return f.AgentView(feedbackTokenID(call)), nil
	}
	actor := feedbackActorFromCall(call)
	updated, err := s.store.UpdateFeedback(id, statusPtr, notePtr, actor)
	if errors.Is(err, store.ErrFeedbackNotFound) {
		return nil, newMCPToolError("not_found", "问题反馈不存在", "请先调用 list_feedback 查询可用反馈 ID")
	}
	if err != nil {
		return nil, mcpFeedbackValidationError(err)
	}
	return updated.AgentView(feedbackTokenID(call)), nil
}

func mcpToolDeleteFeedback(s *Server, args map[string]any, call *mcpCallContext) (any, error) {
	if err := mcpRejectUnknownArgs(args, "id"); err != nil {
		return nil, err
	}
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, newMCPToolError("invalid_arguments", err.Error(), "请传入正整数反馈 ID")
	}
	deleted, err := s.store.DeleteFeedback(id, feedbackActorFromCall(call))
	if err != nil {
		return nil, err
	}
	if !deleted {
		return nil, newMCPToolError("not_found", "问题反馈不存在", "请先调用 list_feedback 查询可用反馈 ID")
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

func mcpToolGetOverview(s *Server, _ map[string]any, call *mcpCallContext) (any, error) {
	counts, err := s.store.DashboardCounts()
	if err != nil {
		return nil, err
	}
	feedbackCount, err := s.store.CountFeedback()
	if err != nil {
		return nil, err
	}
	resources := map[string]any{}
	for k, v := range counts {
		resources[k] = v
	}
	resources["feedback"] = feedbackCount
	principal := (*AuthPrincipal)(nil)
	if call != nil {
		principal = call.Principal
	}
	available := make([]map[string]any, 0, len(mcpTools))
	for _, tool := range mcpTools {
		if !mcpToolAllowed(principal, tool) {
			continue
		}
		available = append(available, map[string]any{
			"name": tool.Name, "title": tool.Title, "category": tool.Category,
			"category_label": tool.CategoryLabel, "read_only": tool.ReadOnly,
		})
	}
	user := map[string]any{}
	credential := map[string]any{}
	if principal != nil {
		if principal.User != nil {
			user["username"] = principal.User.Username
			user["is_superuser"] = principal.User.IsSuperuser
		}
		user["role"] = principal.Role
		user["via_token"] = principal.ViaToken
		if principal.Token != nil {
			credential["name"] = principal.Token.Name
			credential["role"] = principal.Token.Role
			credential["prefix"] = principal.Token.TokenPrefix
		}
	}
	return map[string]any{
		"platform":             "izone",
		"platform_version":     appVersion,
		"mcp_server":           map[string]any{"name": mcpServerName, "version": mcpServerVersion, "protocol_version": mcpLatestProtocolVersion},
		"current_user":         user,
		"credential":           credential,
		"resources":            resources,
		"available_tools":      available,
		"available_tool_count": len(available),
		"tool_catalog_refresh": "无状态 HTTP MCP 不建立会话、不发送 tools/list_changed 通知；服务端升级后请重新调用 tools/list 或重连 MCP 客户端。",
		"feedback": map[string]any{
			"list_tool":     "list_feedback",
			"get_tool":      "get_feedback",
			"submit_tool":   "submit_feedback",
			"update_tool":   "update_feedback",
			"delete_tool":   "delete_feedback",
			"before_submit": "提交前先用 list_feedback 按 tool_name 或关键词查重；已解决或已忽略的相似问题不要重复提交。",
		},
	}, nil
}

// ---------- Admin REST feedback handlers ----------

func parsePageParams(r *http.Request) (int, int, error) {
	page := 1
	pageSize := 20
	if raw := strings.TrimSpace(r.URL.Query().Get("page")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return 0, 0, errors.New("参数 page 必须为正整数")
		}
		page = n
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("page_size")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 200 {
			return 0, 0, errors.New("参数 page_size 必须在 1-200 之间")
		}
		pageSize = n
	}
	return page, pageSize, nil
}

func feedbackFilterFromRequest(r *http.Request) (store.FeedbackFilter, error) {
	page, pageSize, err := parsePageParams(r)
	if err != nil {
		return store.FeedbackFilter{}, err
	}
	q := r.URL.Query()
	filter := store.FeedbackFilter{
		Page: page, PageSize: pageSize,
		Query:    strings.TrimSpace(q.Get("q")),
		ToolName: strings.TrimSpace(q.Get("tool_name")),
		Category: strings.TrimSpace(q.Get("category")),
		Priority: strings.TrimSpace(q.Get("priority")),
		Status:   strings.TrimSpace(q.Get("status")),
	}
	if filter.Category != "" && !store.IsValidFeedbackCategory(filter.Category) {
		return filter, errors.New("参数 category 无效，仅支持：" + strings.Join(store.FeedbackCategories, "、"))
	}
	if filter.Priority != "" && !store.IsValidFeedbackPriority(filter.Priority) {
		return filter, errors.New("参数 priority 无效，仅支持：" + strings.Join(store.FeedbackPriorities, "、"))
	}
	if filter.Status != "" && !store.IsValidFeedbackStatus(filter.Status) {
		return filter, errors.New("参数 status 无效，仅支持：" + strings.Join(store.FeedbackStatuses, "、"))
	}
	return filter, nil
}

func (s *Server) handleAdminListFeedback(w http.ResponseWriter, r *http.Request) {
	filter, err := feedbackFilterFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.store.ListFeedback(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleAdminGetFeedback(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	f, err := s.store.GetFeedback(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if f == nil {
		writeError(w, http.StatusNotFound, "问题反馈不存在")
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) handleAdminUpdateFeedback(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	var req struct {
		Status         *string `json:"status"`
		ResolutionNote *string `json:"resolution_note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	actor := feedbackActorFromPrincipal(s.currentPrincipal(r))
	updated, err := s.store.UpdateFeedback(id, req.Status, req.ResolutionNote, actor)
	if errors.Is(err, store.ErrFeedbackNotFound) {
		writeError(w, http.StatusNotFound, "问题反馈不存在")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleAdminDeleteFeedback(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	actor := feedbackActorFromPrincipal(s.currentPrincipal(r))
	deleted, err := s.store.DeleteFeedback(id, actor)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "问题反馈不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "deleted": true, "id": id})
}

func (s *Server) handleAdminBatchDeleteFeedback(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs []int64 `json:"ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	seen := map[int64]bool{}
	ids := make([]int64, 0, len(req.IDs))
	for _, id := range req.IDs {
		if id <= 0 {
			writeError(w, http.StatusBadRequest, "ids 必须为正整数数组")
			return
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		writeError(w, http.StatusBadRequest, "请选择要删除的问题反馈")
		return
	}
	if len(ids) > store.FeedbackMaxBatchDelete {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("单次最多删除 %d 条问题反馈（去重后 %d 条）", store.FeedbackMaxBatchDelete, len(ids)))
		return
	}
	actor := feedbackActorFromPrincipal(s.currentPrincipal(r))
	deletedIDs, missingIDs, err := s.store.BatchDeleteFeedback(ids, actor)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if deletedIDs == nil {
		deletedIDs = []int64{}
	}
	if missingIDs == nil {
		missingIDs = []int64{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"deleted": len(deletedIDs), "deleted_ids": deletedIDs, "missing_ids": missingIDs,
	})
}

type mcpErrorStructured struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Hint    string `json:"hint,omitempty"`
}

func buildMCPToolError(tool *mcpTool, err error) mcpErrorStructured {
	out := mcpErrorStructured{Code: "runtime_error", Message: err.Error()}
	var te *mcpToolError
	if errors.As(err, &te) {
		out.Code = te.Code
		out.Message = te.Message
		out.Hint = te.Hint
	} else {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "不存在"):
			out.Code = "not_found"
			out.Hint = "请检查 ID 是否正确，可先调用对应的 list 工具查询可用记录"
		case strings.Contains(msg, "参数") || strings.Contains(msg, "必须") || strings.Contains(msg, "不能为空") || strings.Contains(msg, "不能超过"):
			out.Code = "invalid_arguments"
			out.Hint = "请检查参数名称、类型、长度与取值范围"
		}
	}
	if tool != nil && tool.Category != "feedback" {
		hint := "如果问题出在工具描述、参数说明或错误信息不清，请先调用 list_feedback 查重，确认是新问题后用 submit_feedback 提交反馈（不要包含敏感值）。"
		if out.Hint == "" {
			out.Hint = hint
		} else {
			out.Hint += " " + hint
		}
	}
	return out
}
