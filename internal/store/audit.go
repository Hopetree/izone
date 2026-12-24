package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	AuditResourceType  = "audit"
	AuditActionCleanup = "cleanup"
)

type AuditFilter struct {
	Page         int
	PageSize     int
	ResourceType string
	Action       string
	Query        string
	From         string
	To           string
}

func parseAuditTime(v string, endOfDay bool) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", nil
	}
	layouts := []string{"2006-01-02 15:04:05", "2006-01-02"}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, v, shanghai); err == nil {
			if layout == "2006-01-02" && endOfDay {
				t = t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			}
			return t.Format("2006-01-02 15:04:05"), nil
		}
	}
	return "", errors.New("时间格式错误，应为 YYYY-MM-DD 或 YYYY-MM-DD HH:mm:ss")
}

func (s *Store) ListAuditLogs(filter AuditFilter) (PageResult[AuditLog], error) {
	page, pageSize := NormalizePage(filter.Page, filter.PageSize)
	if filter.Page < 1 || filter.PageSize <= 0 {
		return PageResult[AuditLog]{Items: []AuditLog{}, Page: page, PageSize: pageSize}, nil
	}
	if filter.PageSize > 200 {
		pageSize = 200
	}
	if filter.ResourceType != "" && !IsValidAuditResourceType(filter.ResourceType) {
		return PageResult[AuditLog]{}, errors.New("资源类型无效")
	}
	if filter.Action != "" && !IsValidAuditAction(filter.Action) {
		return PageResult[AuditLog]{}, errors.New("动作无效")
	}
	where := []string{"1 = 1"}
	args := []any{}
	if v := strings.TrimSpace(filter.ResourceType); v != "" {
		where = append(where, "resource_type = ?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(filter.Action); v != "" {
		where = append(where, "action = ?")
		args = append(args, v)
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		like := "%" + escapeLike(q) + "%"
		where = append(where, `(summary LIKE ? ESCAPE '\' OR actor_username LIKE ? ESCAPE '\' OR token_name LIKE ? ESCAPE '\')`)
		args = append(args, like, like, like)
	}
	from, err := parseAuditTime(filter.From, false)
	if err != nil {
		return PageResult[AuditLog]{}, fmt.Errorf("开始%v", err)
	}
	to, err := parseAuditTime(filter.To, true)
	if err != nil {
		return PageResult[AuditLog]{}, fmt.Errorf("结束%v", err)
	}
	if from != "" && to != "" && from > to {
		return PageResult[AuditLog]{}, errors.New("开始时间不能晚于结束时间")
	}
	if from != "" {
		where = append(where, "created_at >= ?")
		args = append(args, from)
	}
	if to != "" {
		where = append(where, "created_at <= ?")
		args = append(args, to)
	}
	whereSQL := " WHERE " + strings.Join(where, " AND ")
	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM audit_logs`+whereSQL, args...).Scan(&total); err != nil {
		return PageResult[AuditLog]{}, err
	}
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	rows, err := s.DB.Query(`SELECT id, resource_type, resource_id, action, summary, actor_user_id, actor_username,
		actor_role, token_id, token_name, token_prefix, created_at FROM audit_logs`+whereSQL+` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return PageResult[AuditLog]{}, err
	}
	defer rows.Close()
	items := []AuditLog{}
	for rows.Next() {
		var a AuditLog
		if err := rows.Scan(&a.ID, &a.ResourceType, &a.ResourceID, &a.Action, &a.Summary, &a.ActorUserID,
			&a.ActorUsername, &a.ActorRole, &a.TokenID, &a.TokenName, &a.TokenPrefix, &a.CreatedAt); err != nil {
			return PageResult[AuditLog]{}, err
		}
		items = append(items, a)
	}
	if err := rows.Err(); err != nil {
		return PageResult[AuditLog]{}, err
	}
	return PageResult[AuditLog]{Items: items, Total: total, Page: page, PageSize: pageSize, Pages: TotalPages(total, pageSize)}, nil
}

var AuditResourceTypes = []string{
	"article", "category", "tag", "subject", "topic", "note", "friend_link", "menu_link",
	"nav_category", "nav_link", "evolution_work", "article_prompt", "feedback", "about",
	"site_config", "image_host", "image", "token", "auth", "audit",
}

var AuditActions = []string{"create", "update", "delete", "rotate", "revoke", "upload", "change_password", "cleanup"}

func IsValidAuditResourceType(v string) bool {
	for _, x := range AuditResourceTypes {
		if v == x {
			return true
		}
	}
	return false
}

func AuditResourceLabel(v string) string {
	switch v {
	case "article":
		return "文章"
	case "category":
		return "分类"
	case "tag":
		return "标签"
	case "subject":
		return "专题"
	case "topic":
		return "主题"
	case "note":
		return "便签"
	case "friend_link":
		return "友链"
	case "menu_link":
		return "个人外链"
	case "nav_category":
		return "导航分类"
	case "nav_link":
		return "导航站点"
	case "evolution_work":
		return "模型进化史"
	case ArticlePromptResourceType:
		return "写作提示词"
	case FeedbackResourceType:
		return "问题反馈"
	case "about":
		return "关于页面"
	case "site_config":
		return "站点配置"
	case "image_host":
		return "图床配置"
	case "image":
		return "图片上传"
	case "token":
		return "访问令牌"
	case "auth":
		return "管理员密码"
	case AuditResourceType:
		return "审计清理"
	default:
		return v
	}
}

func IsValidAuditAction(v string) bool {
	for _, x := range AuditActions {
		if v == x {
			return true
		}
	}
	return false
}

func AuditActionLabel(v string) string {
	switch v {
	case "create":
		return "创建"
	case "update":
		return "更新"
	case "delete":
		return "删除"
	case "rotate":
		return "轮换"
	case "revoke":
		return "吊销"
	case "upload":
		return "上传"
	case "change_password":
		return "修改密码"
	case "cleanup":
		return "清理"
	default:
		return v
	}
}

// RecordAuditLog persists one generic admin/MCP mutation audit entry. Callers
// must keep summaries readable and free of secrets or full sensitive content.
func (s *Store) RecordAuditLog(actor AuditActor, resourceType string, resourceID int64, action, summary string) error {
	if !IsValidAuditResourceType(resourceType) {
		return fmt.Errorf("无效的审计资源类型：%s", resourceType)
	}
	if !IsValidAuditAction(action) {
		return fmt.Errorf("无效的审计动作：%s", action)
	}
	summary = strings.TrimSpace(summary)
	if summary == "" {
		summary = AuditActionLabel(action) + AuditResourceLabel(resourceType)
	}
	_, err := s.DB.Exec(`INSERT INTO audit_logs(
		resource_type, resource_id, action, summary, actor_user_id, actor_username, actor_role,
		token_id, token_name, token_prefix, created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		resourceType, resourceID, action, summary, actor.UserID, actor.Username, actor.Role,
		actor.TokenID, actor.TokenName, actor.TokenPrefix, Now())
	return err
}

// LookupAuditResourceName returns a small human-readable label (name/title)
// for audit summaries. It never returns content fields or secrets and returns
// an empty string when the record does not exist or the resource has no label.
func (s *Store) LookupAuditResourceName(resourceType string, id int64) string {
	if id <= 0 {
		return ""
	}
	var query string
	switch resourceType {
	case "article":
		query = `SELECT title FROM articles WHERE id = ?`
	case "category":
		query = `SELECT name FROM categories WHERE id = ?`
	case "tag":
		query = `SELECT name FROM tags WHERE id = ?`
	case "subject":
		query = `SELECT name FROM subjects WHERE id = ?`
	case "topic":
		query = `SELECT name FROM topics WHERE id = ?`
	case "note":
		query = `SELECT title FROM notes WHERE id = ?`
	case "friend_link":
		query = `SELECT name FROM friend_links WHERE id = ?`
	case "menu_link":
		query = `SELECT name FROM menu_links WHERE id = ?`
	case "nav_category":
		query = `SELECT name FROM nav_categories WHERE id = ?`
	case "nav_link":
		query = `SELECT name FROM nav_links WHERE id = ?`
	case "evolution_work":
		query = `SELECT title FROM evolution_works WHERE id = ?`
	case "token":
		query = `SELECT name FROM api_tokens WHERE id = ?`
	case "article_prompt":
		query = `SELECT name FROM article_prompts WHERE id = ?`
	case "feedback":
		query = `SELECT title FROM agent_feedback WHERE id = ?`
	default:
		return ""
	}
	var label string
	if err := s.DB.QueryRow(query, id).Scan(&label); err != nil {
		return ""
	}
	return strings.TrimSpace(label)
}

func ParseAuditCutoff(keepDays *int, before string) (string, error) {
	if keepDays != nil && strings.TrimSpace(before) != "" {
		return "", errors.New("keep_days 与 before 不能同时传入")
	}
	now := NowDateTime()
	if keepDays != nil {
		if *keepDays < 1 || *keepDays > 3650 {
			return "", errors.New("保留天数必须在 1-3650 之间")
		}
		return now.AddDate(0, 0, -(*keepDays)).Format("2006-01-02 15:04:05"), nil
	}
	before = strings.TrimSpace(before)
	if before == "" {
		return "", errors.New("请提供保留天数或截止时间")
	}
	var parsed time.Time
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, before, shanghai); err == nil {
			parsed = t
			break
		}
	}
	if parsed.IsZero() {
		return "", errors.New("截止时间格式错误，应为 YYYY-MM-DD 或 YYYY-MM-DD HH:mm:ss")
	}
	if parsed.After(now) {
		return "", errors.New("截止时间不能晚于当前时间")
	}
	return parsed.Format("2006-01-02 15:04:05"), nil
}

func (s *Store) CountAuditLogsBefore(cutoff string) (int64, error) {
	if _, err := time.ParseInLocation("2006-01-02 15:04:05", cutoff, shanghai); err != nil {
		return 0, errors.New("清理截止时间格式错误")
	}
	var n int64
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE created_at < ?`, cutoff).Scan(&n)
	return n, err
}

// CleanupAuditLogs removes audit logs created strictly before cutoff. When logs
// are deleted a cleanup audit record is inserted after deletion. trigger is
// "manual" or "auto".
func (s *Store) CleanupAuditLogs(cutoff string, actor AuditActor, trigger string) (matched int64, deleted int64, err error) {
	if _, parseErr := time.ParseInLocation("2006-01-02 15:04:05", cutoff, shanghai); parseErr != nil {
		return 0, 0, errors.New("清理截止时间格式错误")
	}
	if trigger != "manual" && trigger != "auto" {
		trigger = "manual"
	}
	now := Now()
	err = s.withTx(func(tx *sql.Tx) error {
		if err := tx.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE created_at < ?`, cutoff).Scan(&matched); err != nil {
			return err
		}
		if matched == 0 {
			return nil
		}
		res, err := tx.Exec(`DELETE FROM audit_logs WHERE created_at < ?`, cutoff)
		if err != nil {
			return err
		}
		deleted, _ = res.RowsAffected()
		if deleted == 0 {
			return nil
		}
		triggerLabel := "手动清理"
		if trigger == "auto" {
			triggerLabel = "自动清理"
		}
		summary := fmt.Sprintf("清理审计日志（%s）：截止 %s，删除 %d 条", triggerLabel, cutoff, deleted)
		return insertAuditLog(tx, AuditResourceType, 0, AuditActionCleanup, summary, actor, now)
	})
	if err != nil {
		return 0, 0, err
	}
	return matched, deleted, nil
}
