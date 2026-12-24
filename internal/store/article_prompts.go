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
	ArticlePromptResourceType    = "article_prompt"
	ArticlePromptNameMaxRunes    = 80
	ArticlePromptSlugMaxRunes    = 120
	ArticlePromptDescMaxRunes    = 500
	ArticlePromptContentMaxRunes = 100000
)

var ArticlePromptSlugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type ArticlePrompt struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Content     string `json:"content"`
	IsEnabled   bool   `json:"is_enabled"`
	SortOrder   int    `json:"sort_order"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type ArticlePromptSummary struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	IsEnabled   bool   `json:"is_enabled"`
	SortOrder   int    `json:"sort_order"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type ArticlePromptFilter struct {
	Page     int
	PageSize int
	Query    string
	Enabled  *bool
}

type AuditActor = FeedbackActor

func ValidateArticlePrompt(p *ArticlePrompt) error {
	p.Name = strings.TrimSpace(p.Name)
	p.Slug = strings.TrimSpace(p.Slug)
	p.Description = strings.TrimSpace(p.Description)
	if p.Name == "" {
		return errors.New("提示词名称不能为空")
	}
	if utf8.RuneCountInString(p.Name) > ArticlePromptNameMaxRunes {
		return fmt.Errorf("提示词名称不能超过 %d 个字符", ArticlePromptNameMaxRunes)
	}
	if p.Slug == "" {
		return errors.New("提示词 slug 不能为空")
	}
	if len(p.Slug) > ArticlePromptSlugMaxRunes || !ArticlePromptSlugRe.MatchString(p.Slug) {
		return fmt.Errorf("提示词 slug 仅支持小写字母、数字和连字符，最长 %d 个字符", ArticlePromptSlugMaxRunes)
	}
	if utf8.RuneCountInString(p.Description) > ArticlePromptDescMaxRunes {
		return fmt.Errorf("提示词描述不能超过 %d 个字符", ArticlePromptDescMaxRunes)
	}
	if strings.TrimSpace(p.Content) == "" {
		return errors.New("提示词内容不能为空")
	}
	if utf8.RuneCountInString(p.Content) > ArticlePromptContentMaxRunes {
		return fmt.Errorf("提示词内容不能超过 %d 个字符", ArticlePromptContentMaxRunes)
	}
	if p.SortOrder < 0 {
		return errors.New("排序值不能为负数")
	}
	return nil
}

const articlePromptSelect = `SELECT id, name, slug, description, content, is_enabled, sort_order, created_at, updated_at FROM article_prompts`

func scanArticlePrompt(scan func(dest ...any) error) (ArticlePrompt, error) {
	var p ArticlePrompt
	var enabled int
	err := scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.Content, &enabled, &p.SortOrder, &p.CreatedAt, &p.UpdatedAt)
	p.IsEnabled = enabled != 0
	return p, err
}

func (p ArticlePrompt) Summary() ArticlePromptSummary {
	return ArticlePromptSummary{
		ID: p.ID, Name: p.Name, Slug: p.Slug, Description: p.Description,
		IsEnabled: p.IsEnabled, SortOrder: p.SortOrder, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func (s *Store) ListArticlePrompts(filter ArticlePromptFilter) (PageResult[ArticlePromptSummary], error) {
	page, pageSize := NormalizePage(filter.Page, filter.PageSize)
	if filter.Page < 1 || filter.PageSize <= 0 {
		return PageResult[ArticlePromptSummary]{Items: []ArticlePromptSummary{}, Page: page, PageSize: pageSize}, nil
	}
	if filter.PageSize > 200 {
		pageSize = 200
	}
	where := []string{"1 = 1"}
	args := []any{}
	if q := strings.TrimSpace(filter.Query); q != "" {
		like := "%" + escapeLike(q) + "%"
		where = append(where, `(name LIKE ? ESCAPE '\' OR slug LIKE ? ESCAPE '\' OR description LIKE ? ESCAPE '\')`)
		args = append(args, like, like, like)
	}
	if filter.Enabled != nil {
		if *filter.Enabled {
			where = append(where, "is_enabled = 1")
		} else {
			where = append(where, "is_enabled = 0")
		}
	}
	whereSQL := " WHERE " + strings.Join(where, " AND ")
	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM article_prompts`+whereSQL, args...).Scan(&total); err != nil {
		return PageResult[ArticlePromptSummary]{}, err
	}
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	rows, err := s.DB.Query(`SELECT id, name, slug, description, is_enabled, sort_order, created_at, updated_at FROM article_prompts`+whereSQL+` ORDER BY sort_order ASC, id ASC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return PageResult[ArticlePromptSummary]{}, err
	}
	defer rows.Close()
	items := []ArticlePromptSummary{}
	for rows.Next() {
		var item ArticlePromptSummary
		var enabled int
		if err := rows.Scan(&item.ID, &item.Name, &item.Slug, &item.Description, &enabled, &item.SortOrder, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return PageResult[ArticlePromptSummary]{}, err
		}
		item.IsEnabled = enabled != 0
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return PageResult[ArticlePromptSummary]{}, err
	}
	return PageResult[ArticlePromptSummary]{Items: items, Total: total, Page: page, PageSize: pageSize, Pages: TotalPages(total, pageSize)}, nil
}

func (s *Store) GetArticlePrompt(id int64) (*ArticlePrompt, error) {
	row := s.DB.QueryRow(articlePromptSelect+` WHERE id = ?`, id)
	p, err := scanArticlePrompt(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) GetArticlePromptBySlug(slug string) (*ArticlePrompt, error) {
	row := s.DB.QueryRow(articlePromptSelect+` WHERE slug = ?`, strings.TrimSpace(slug))
	p, err := scanArticlePrompt(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) CreateArticlePrompt(p *ArticlePrompt, actor AuditActor) (int64, error) {
	if err := ValidateArticlePrompt(p); err != nil {
		return 0, err
	}
	now := Now()
	enabled := 0
	if p.IsEnabled {
		enabled = 1
	}
	var id int64
	err := s.withTx(func(tx *sql.Tx) error {
		res, err := tx.Exec(`INSERT INTO article_prompts(name, slug, description, content, is_enabled, sort_order, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, p.Name, p.Slug, p.Description, p.Content, enabled, p.SortOrder, now, now)
		if err != nil {
			return err
		}
		id, err = res.LastInsertId()
		if err != nil {
			return err
		}
		summary := fmt.Sprintf("创建写作提示词 #%d：%s（slug：%s）", id, p.Name, p.Slug)
		return insertAuditLog(tx, ArticlePromptResourceType, id, "create", summary, actor, now)
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *Store) UpdateArticlePrompt(id int64, mutate func(*ArticlePrompt) error, actor AuditActor) (*ArticlePrompt, error) {
	var updated *ArticlePrompt
	now := Now()
	err := s.withTx(func(tx *sql.Tx) error {
		row := tx.QueryRow(articlePromptSelect+` WHERE id = ?`, id)
		cur, err := scanArticlePrompt(row.Scan)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrArticlePromptNotFound
		}
		if err != nil {
			return err
		}
		before := cur
		if err := mutate(&cur); err != nil {
			return err
		}
		if err := ValidateArticlePrompt(&cur); err != nil {
			return err
		}
		changed := []string{}
		if cur.Name != before.Name {
			changed = append(changed, "名称")
		}
		if cur.Slug != before.Slug {
			changed = append(changed, "slug")
		}
		if cur.Description != before.Description {
			changed = append(changed, "描述")
		}
		if cur.Content != before.Content {
			changed = append(changed, "正文")
		}
		if cur.IsEnabled != before.IsEnabled {
			changed = append(changed, "启用状态")
		}
		if cur.SortOrder != before.SortOrder {
			changed = append(changed, "排序")
		}
		if len(changed) == 0 {
			updated = &cur
			return nil
		}
		enabled := 0
		if cur.IsEnabled {
			enabled = 1
		}
		if _, err := tx.Exec(`UPDATE article_prompts SET name=?, slug=?, description=?, content=?, is_enabled=?, sort_order=?, updated_at=? WHERE id=?`,
			cur.Name, cur.Slug, cur.Description, cur.Content, enabled, cur.SortOrder, now, id); err != nil {
			return err
		}
		summary := fmt.Sprintf("更新写作提示词 #%d：%s（slug：%s）；变更：%s", id, cur.Name, cur.Slug, strings.Join(changed, "、"))
		if err := insertAuditLog(tx, ArticlePromptResourceType, id, "update", summary, actor, now); err != nil {
			return err
		}
		cur.UpdatedAt = now
		updated = &cur
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

var ErrArticlePromptNotFound = errors.New("写作提示词不存在")

func (s *Store) DeleteArticlePrompt(id int64, actor AuditActor) (bool, error) {
	now := Now()
	deleted := false
	err := s.withTx(func(tx *sql.Tx) error {
		row := tx.QueryRow(articlePromptSelect+` WHERE id = ?`, id)
		cur, err := scanArticlePrompt(row.Scan)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM article_prompts WHERE id = ?`, id); err != nil {
			return err
		}
		summary := fmt.Sprintf("删除写作提示词 #%d：%s（slug：%s）", id, cur.Name, cur.Slug)
		if err := insertAuditLog(tx, ArticlePromptResourceType, id, "delete", summary, actor, now); err != nil {
			return err
		}
		deleted = true
		return nil
	})
	return deleted, err
}
