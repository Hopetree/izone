package store

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	FeedbackCategoryDescriptionMismatch = "description_mismatch"
	FeedbackCategoryParamAmbiguity      = "param_ambiguity"
	FeedbackCategoryErrorUnclear        = "error_unclear"
	FeedbackCategoryCapabilityMissing   = "capability_missing"
	FeedbackCategoryRuntimeError        = "runtime_error"
	FeedbackCategoryOther               = "other"

	FeedbackPriorityLow    = "low"
	FeedbackPriorityMedium = "medium"
	FeedbackPriorityHigh   = "high"

	FeedbackStatusOpen       = "open"
	FeedbackStatusInProgress = "in_progress"
	FeedbackStatusResolved   = "resolved"
	FeedbackStatusIgnored    = "ignored"

	FeedbackTitleMaxRunes       = 80
	FeedbackDetailMaxRunes      = 2000
	FeedbackSuggestionMaxRunes  = 1000
	FeedbackToolNameMaxRunes    = 64
	FeedbackResolutionMaxRunes  = 2000
	FeedbackIdempotencyMaxRunes = 128
	FeedbackMaxBatchDelete      = 100
	FeedbackResourceType        = "feedback"
)

var (
	FeedbackCategories = []string{
		FeedbackCategoryDescriptionMismatch,
		FeedbackCategoryParamAmbiguity,
		FeedbackCategoryErrorUnclear,
		FeedbackCategoryCapabilityMissing,
		FeedbackCategoryRuntimeError,
		FeedbackCategoryOther,
	}
	FeedbackPriorities = []string{FeedbackPriorityLow, FeedbackPriorityMedium, FeedbackPriorityHigh}
	FeedbackStatuses   = []string{FeedbackStatusOpen, FeedbackStatusInProgress, FeedbackStatusResolved, FeedbackStatusIgnored}

	ErrFeedbackNotFound = errors.New("问题反馈不存在")
	feedbackTokenRe     = regexp.MustCompile(`izt_[A-Za-z0-9_-]{16,}`)
	feedbackSecretRe    = regexp.MustCompile(`(?i)(-----BEGIN [A-Z ]*PRIVATE KEY-----|AKIA[0-9A-Z]{16})`)
)

func FeedbackCategoryLabel(v string) string {
	switch v {
	case FeedbackCategoryDescriptionMismatch:
		return "描述不符"
	case FeedbackCategoryParamAmbiguity:
		return "参数歧义"
	case FeedbackCategoryErrorUnclear:
		return "错误信息不清"
	case FeedbackCategoryCapabilityMissing:
		return "能力缺失"
	case FeedbackCategoryRuntimeError:
		return "运行时报错"
	case FeedbackCategoryOther:
		return "其他"
	default:
		return v
	}
}

func FeedbackPriorityLabel(v string) string {
	switch v {
	case FeedbackPriorityLow:
		return "低"
	case FeedbackPriorityMedium:
		return "中"
	case FeedbackPriorityHigh:
		return "高"
	default:
		return v
	}
}

func FeedbackStatusLabel(v string) string {
	switch v {
	case FeedbackStatusOpen:
		return "待处理"
	case FeedbackStatusInProgress:
		return "处理中"
	case FeedbackStatusResolved:
		return "已解决"
	case FeedbackStatusIgnored:
		return "已忽略"
	default:
		return v
	}
}

func IsValidFeedbackCategory(v string) bool {
	for _, x := range FeedbackCategories {
		if v == x {
			return true
		}
	}
	return false
}

func IsValidFeedbackPriority(v string) bool {
	for _, x := range FeedbackPriorities {
		if v == x {
			return true
		}
	}
	return false
}

func IsValidFeedbackStatus(v string) bool {
	for _, x := range FeedbackStatuses {
		if v == x {
			return true
		}
	}
	return false
}

type Feedback struct {
	ID                int64  `json:"id"`
	Category          string `json:"category"`
	Priority          string `json:"priority"`
	ToolName          string `json:"tool_name"`
	Title             string `json:"title"`
	Detail            string `json:"detail"`
	Suggestion        string `json:"suggestion"`
	Status            string `json:"status"`
	ResolutionNote    string `json:"resolution_note"`
	SubmitterUserID   int64  `json:"submitter_user_id"`
	SubmitterUsername string `json:"submitter_username"`
	SubmitterRole     string `json:"submitter_role"`
	TokenID           int64  `json:"token_id"`
	TokenName         string `json:"token_name"`
	TokenPrefix       string `json:"token_prefix"`
	TokenRole         string `json:"token_role"`
	ClientName        string `json:"client_name"`
	ClientVersion     string `json:"client_version"`
	ClientUserAgent   string `json:"client_user_agent"`
	ClientIP          string `json:"client_ip"`
	PlatformVersion   string `json:"platform_version"`
	IdempotencyKey    string `json:"idempotency_key,omitempty"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
}

type AgentFeedback struct {
	ID             int64  `json:"id"`
	Category       string `json:"category"`
	Priority       string `json:"priority"`
	ToolName       string `json:"tool_name"`
	Title          string `json:"title"`
	Detail         string `json:"detail"`
	Suggestion     string `json:"suggestion"`
	Status         string `json:"status"`
	ResolutionNote string `json:"resolution_note"`
	IsMine         bool   `json:"is_mine"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

func (f *Feedback) AgentView(tokenID int64) AgentFeedback {
	return AgentFeedback{
		ID:             f.ID,
		Category:       f.Category,
		Priority:       f.Priority,
		ToolName:       f.ToolName,
		Title:          f.Title,
		Detail:         f.Detail,
		Suggestion:     f.Suggestion,
		Status:         f.Status,
		ResolutionNote: f.ResolutionNote,
		IsMine:         tokenID > 0 && f.TokenID == tokenID,
		CreatedAt:      f.CreatedAt,
		UpdatedAt:      f.UpdatedAt,
	}
}

type FeedbackActor struct {
	UserID          int64
	Username        string
	Role            string
	TokenID         int64
	TokenName       string
	TokenPrefix     string
	TokenRole       string
	ClientName      string
	ClientVersion   string
	ClientUserAgent string
	ClientIP        string
	PlatformVersion string
}

type FeedbackFilter struct {
	Page     int
	PageSize int
	Query    string
	ToolName string
	Category string
	Priority string
	Status   string
	OnlyMine bool
	TokenID  int64
}

type AuditLog struct {
	ID            int64  `json:"id"`
	ResourceType  string `json:"resource_type"`
	ResourceID    int64  `json:"resource_id"`
	Action        string `json:"action"`
	Summary       string `json:"summary"`
	ActorUserID   int64  `json:"actor_user_id"`
	ActorUsername string `json:"actor_username"`
	ActorRole     string `json:"actor_role"`
	TokenID       int64  `json:"token_id"`
	TokenName     string `json:"token_name"`
	TokenPrefix   string `json:"token_prefix"`
	CreatedAt     string `json:"created_at"`
}

const feedbackSelect = `SELECT id, category, priority, tool_name, title, detail, suggestion, status, resolution_note,
	submitter_user_id, submitter_username, submitter_role, token_id, token_name, token_prefix, token_role,
	client_name, client_version, client_user_agent, client_ip, platform_version, idempotency_key, created_at, updated_at
	FROM agent_feedback`

func scanFeedback(scan func(dest ...any) error) (Feedback, error) {
	var f Feedback
	err := scan(&f.ID, &f.Category, &f.Priority, &f.ToolName, &f.Title, &f.Detail, &f.Suggestion,
		&f.Status, &f.ResolutionNote, &f.SubmitterUserID, &f.SubmitterUsername, &f.SubmitterRole,
		&f.TokenID, &f.TokenName, &f.TokenPrefix, &f.TokenRole, &f.ClientName, &f.ClientVersion,
		&f.ClientUserAgent, &f.ClientIP, &f.PlatformVersion, &f.IdempotencyKey, &f.CreatedAt, &f.UpdatedAt)
	return f, err
}

func runeLen(v string) int { return utf8.RuneCountInString(v) }

func validateFeedbackContent(f *Feedback) error {
	f.Category = strings.TrimSpace(f.Category)
	f.Priority = strings.TrimSpace(f.Priority)
	f.ToolName = strings.TrimSpace(f.ToolName)
	f.Title = strings.TrimSpace(f.Title)
	f.Detail = strings.TrimSpace(f.Detail)
	f.Suggestion = strings.TrimSpace(f.Suggestion)
	if !IsValidFeedbackCategory(f.Category) {
		return fmt.Errorf("分类无效，仅支持：%s", strings.Join(FeedbackCategories, "、"))
	}
	if f.Priority == "" {
		f.Priority = FeedbackPriorityMedium
	}
	if !IsValidFeedbackPriority(f.Priority) {
		return fmt.Errorf("优先级无效，仅支持：%s", strings.Join(FeedbackPriorities, "、"))
	}
	if runeLen(f.ToolName) > FeedbackToolNameMaxRunes {
		return fmt.Errorf("工具名不能超过 %d 个字符", FeedbackToolNameMaxRunes)
	}
	if f.Title == "" {
		return errors.New("标题不能为空")
	}
	if runeLen(f.Title) > FeedbackTitleMaxRunes {
		return fmt.Errorf("标题不能超过 %d 个字符", FeedbackTitleMaxRunes)
	}
	if f.Detail == "" {
		return errors.New("详情不能为空")
	}
	if runeLen(f.Detail) > FeedbackDetailMaxRunes {
		return fmt.Errorf("详情不能超过 %d 个字符", FeedbackDetailMaxRunes)
	}
	if runeLen(f.Suggestion) > FeedbackSuggestionMaxRunes {
		return fmt.Errorf("建议不能超过 %d 个字符", FeedbackSuggestionMaxRunes)
	}
	if f.Category == FeedbackCategoryOther && strings.TrimSpace(f.Detail) == "" {
		return errors.New("分类为「其他」时必须填写详情说明")
	}
	text := f.ToolName + "\n" + f.Title + "\n" + f.Detail + "\n" + f.Suggestion
	if feedbackTokenRe.MatchString(text) || feedbackSecretRe.MatchString(text) {
		return errors.New("反馈内容不能包含访问令牌、私钥等敏感值")
	}
	return nil
}

func validateResolutionNote(note string) error {
	if runeLen(note) > FeedbackResolutionMaxRunes {
		return fmt.Errorf("处理备注不能超过 %d 个字符", FeedbackResolutionMaxRunes)
	}
	return nil
}

func escapeLike(v string) string {
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, `%`, `\%`)
	v = strings.ReplaceAll(v, `_`, `\_`)
	return v
}

func (s *Store) CreateFeedback(f *Feedback, actor FeedbackActor, idempotencyKey string) (*Feedback, bool, error) {
	if err := validateFeedbackContent(f); err != nil {
		return nil, false, err
	}
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if runeLen(idempotencyKey) > FeedbackIdempotencyMaxRunes {
		return nil, false, fmt.Errorf("idempotency_key 不能超过 %d 个字符", FeedbackIdempotencyMaxRunes)
	}
	now := Now()
	var existing *Feedback
	var replay bool
	err := s.withTx(func(tx *sql.Tx) error {
		if idempotencyKey != "" && actor.TokenID > 0 {
			row := tx.QueryRow(feedbackSelect+` WHERE token_id = ? AND idempotency_key = ?`, actor.TokenID, idempotencyKey)
			got, err := scanFeedback(row.Scan)
			if err == nil {
				existing = &got
				replay = true
				return nil
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		res, err := tx.Exec(`INSERT INTO agent_feedback(
			category, priority, tool_name, title, detail, suggestion, status, resolution_note,
			submitter_user_id, submitter_username, submitter_role, token_id, token_name, token_prefix, token_role,
			client_name, client_version, client_user_agent, client_ip, platform_version, idempotency_key, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, '', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			f.Category, f.Priority, f.ToolName, f.Title, f.Detail, f.Suggestion, FeedbackStatusOpen,
			actor.UserID, actor.Username, actor.Role, actor.TokenID, actor.TokenName, actor.TokenPrefix, actor.TokenRole,
			actor.ClientName, actor.ClientVersion, actor.ClientUserAgent, actor.ClientIP, actor.PlatformVersion,
			idempotencyKey, now, now)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		row := tx.QueryRow(feedbackSelect+` WHERE id = ?`, id)
		got, err := scanFeedback(row.Scan)
		if err != nil {
			return err
		}
		existing = &got
		return nil
	})
	if err != nil {
		// A concurrent retry may have inserted the same idempotency key.
		if idempotencyKey != "" && actor.TokenID > 0 && strings.Contains(strings.ToLower(err.Error()), "unique") {
			row := s.DB.QueryRow(feedbackSelect+` WHERE token_id = ? AND idempotency_key = ?`, actor.TokenID, idempotencyKey)
			got, scanErr := scanFeedback(row.Scan)
			if scanErr == nil {
				return &got, true, nil
			}
		}
		return nil, false, err
	}
	return existing, replay, nil
}

func (s *Store) GetFeedback(id int64) (*Feedback, error) {
	row := s.DB.QueryRow(feedbackSelect+` WHERE id = ?`, id)
	f, err := scanFeedback(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (s *Store) ListFeedback(filter FeedbackFilter) (PageResult[Feedback], error) {
	page, pageSize := NormalizePage(filter.Page, filter.PageSize)
	if filter.Page < 1 || filter.PageSize <= 0 {
		return PageResult[Feedback]{Items: []Feedback{}, Page: page, PageSize: pageSize}, nil
	}
	if filter.PageSize > 200 {
		pageSize = 200
	}
	where := []string{"1 = 1"}
	args := []any{}
	if q := strings.TrimSpace(filter.Query); q != "" {
		like := "%" + escapeLike(q) + "%"
		where = append(where, `(title LIKE ? ESCAPE '\' OR detail LIKE ? ESCAPE '\' OR suggestion LIKE ? ESCAPE '\' OR tool_name LIKE ? ESCAPE '\')`)
		args = append(args, like, like, like, like)
	}
	if v := strings.TrimSpace(filter.ToolName); v != "" {
		where = append(where, "tool_name = ?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(filter.Category); v != "" {
		where = append(where, "category = ?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(filter.Priority); v != "" {
		where = append(where, "priority = ?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(filter.Status); v != "" {
		where = append(where, "status = ?")
		args = append(args, v)
	}
	if filter.OnlyMine {
		if filter.TokenID <= 0 {
			return PageResult[Feedback]{Items: []Feedback{}, Page: page, PageSize: pageSize}, nil
		}
		where = append(where, "token_id = ?")
		args = append(args, filter.TokenID)
	}
	whereSQL := " WHERE " + strings.Join(where, " AND ")
	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM agent_feedback`+whereSQL, args...).Scan(&total); err != nil {
		return PageResult[Feedback]{}, err
	}
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	rows, err := s.DB.Query(feedbackSelect+whereSQL+` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return PageResult[Feedback]{}, err
	}
	defer rows.Close()
	items := []Feedback{}
	for rows.Next() {
		f, err := scanFeedback(rows.Scan)
		if err != nil {
			return PageResult[Feedback]{}, err
		}
		items = append(items, f)
	}
	if err := rows.Err(); err != nil {
		return PageResult[Feedback]{}, err
	}
	return PageResult[Feedback]{Items: items, Total: total, Page: page, PageSize: pageSize, Pages: TotalPages(total, pageSize)}, nil
}

func (s *Store) CountFeedback() (int, error) {
	var n int
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM agent_feedback`).Scan(&n)
	return n, err
}

func (s *Store) UpdateFeedback(id int64, status *string, resolutionNote *string, actor FeedbackActor) (*Feedback, error) {
	if status != nil {
		v := strings.TrimSpace(*status)
		if !IsValidFeedbackStatus(v) {
			return nil, fmt.Errorf("状态无效，仅支持：%s", strings.Join(FeedbackStatuses, "、"))
		}
		status = &v
	}
	if resolutionNote != nil {
		v := strings.TrimSpace(*resolutionNote)
		if err := validateResolutionNote(v); err != nil {
			return nil, err
		}
		resolutionNote = &v
	}
	now := Now()
	var updated *Feedback
	err := s.withTx(func(tx *sql.Tx) error {
		row := tx.QueryRow(feedbackSelect+` WHERE id = ?`, id)
		cur, err := scanFeedback(row.Scan)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrFeedbackNotFound
		}
		if err != nil {
			return err
		}
		newStatus := cur.Status
		newNote := cur.ResolutionNote
		if status != nil {
			newStatus = *status
		}
		if resolutionNote != nil {
			newNote = *resolutionNote
		}
		if newStatus == cur.Status && newNote == cur.ResolutionNote {
			updated = &cur
			return nil
		}
		if _, err := tx.Exec(`UPDATE agent_feedback SET status = ?, resolution_note = ?, updated_at = ? WHERE id = ?`, newStatus, newNote, now, id); err != nil {
			return err
		}
		changes := []string{}
		if newStatus != cur.Status {
			changes = append(changes, fmt.Sprintf("状态 %s → %s", FeedbackStatusLabel(cur.Status), FeedbackStatusLabel(newStatus)))
		}
		if newNote != cur.ResolutionNote {
			changes = append(changes, "处理备注已更新")
		}
		summary := fmt.Sprintf("更新问题反馈 #%d（分类：%s）：%s", cur.ID, FeedbackCategoryLabel(cur.Category), strings.Join(changes, "；"))
		if err := insertAuditLog(tx, FeedbackResourceType, cur.ID, "update", summary, actor, now); err != nil {
			return err
		}
		row = tx.QueryRow(feedbackSelect+` WHERE id = ?`, id)
		got, err := scanFeedback(row.Scan)
		if err != nil {
			return err
		}
		updated = &got
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func insertAuditLog(tx *sql.Tx, resourceType string, resourceID int64, action, summary string, actor FeedbackActor, createdAt string) error {
	_, err := tx.Exec(`INSERT INTO audit_logs(
		resource_type, resource_id, action, summary, actor_user_id, actor_username, actor_role,
		token_id, token_name, token_prefix, created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		resourceType, resourceID, action, summary, actor.UserID, actor.Username, actor.Role,
		actor.TokenID, actor.TokenName, actor.TokenPrefix, createdAt)
	return err
}

func auditDeleteSummary(cur *Feedback) string {
	tool := cur.ToolName
	if tool == "" {
		tool = "-"
	}
	return fmt.Sprintf("删除问题反馈 #%d（分类：%s，原状态：%s，优先级：%s，涉及工具：%s）",
		cur.ID, FeedbackCategoryLabel(cur.Category), FeedbackStatusLabel(cur.Status), FeedbackPriorityLabel(cur.Priority), tool)
}

func (s *Store) DeleteFeedback(id int64, actor FeedbackActor) (bool, error) {
	deleted := false
	now := Now()
	err := s.withTx(func(tx *sql.Tx) error {
		row := tx.QueryRow(feedbackSelect+` WHERE id = ?`, id)
		cur, err := scanFeedback(row.Scan)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM agent_feedback WHERE id = ?`, id); err != nil {
			return err
		}
		if err := insertAuditLog(tx, FeedbackResourceType, id, "delete", auditDeleteSummary(&cur), actor, now); err != nil {
			return err
		}
		deleted = true
		return nil
	})
	return deleted, err
}

func (s *Store) BatchDeleteFeedback(ids []int64, actor FeedbackActor) ([]int64, []int64, error) {
	if len(ids) == 0 {
		return nil, nil, errors.New("请选择要删除的问题反馈")
	}
	if len(ids) > FeedbackMaxBatchDelete {
		return nil, nil, fmt.Errorf("单次最多删除 %d 条问题反馈", FeedbackMaxBatchDelete)
	}
	seen := map[int64]bool{}
	unique := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return nil, nil, errors.New("请选择要删除的问题反馈")
	}
	deleted := make([]int64, 0, len(unique))
	missing := make([]int64, 0)
	now := Now()
	err := s.withTx(func(tx *sql.Tx) error {
		for _, id := range unique {
			row := tx.QueryRow(feedbackSelect+` WHERE id = ?`, id)
			cur, err := scanFeedback(row.Scan)
			if errors.Is(err, sql.ErrNoRows) {
				missing = append(missing, id)
				continue
			}
			if err != nil {
				return err
			}
			if _, err := tx.Exec(`DELETE FROM agent_feedback WHERE id = ?`, id); err != nil {
				return err
			}
			if err := insertAuditLog(tx, FeedbackResourceType, id, "delete", auditDeleteSummary(&cur), actor, now); err != nil {
				return err
			}
			deleted = append(deleted, id)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return deleted, missing, nil
}

func (s *Store) ListFeedbackAuditLogs(feedbackID int64) ([]AuditLog, error) {
	rows, err := s.DB.Query(`SELECT id, resource_type, resource_id, action, summary, actor_user_id, actor_username,
		actor_role, token_id, token_name, token_prefix, created_at FROM audit_logs
		WHERE resource_type = ? AND resource_id = ? ORDER BY id ASC`, FeedbackResourceType, feedbackID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AuditLog{}
	for rows.Next() {
		var a AuditLog
		if err := rows.Scan(&a.ID, &a.ResourceType, &a.ResourceID, &a.Action, &a.Summary, &a.ActorUserID,
			&a.ActorUsername, &a.ActorRole, &a.TokenID, &a.TokenName, &a.TokenPrefix, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
