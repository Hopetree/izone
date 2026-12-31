package store

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
)

type Category struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	TotalNum    int    `json:"total_num,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

type Tag struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	TotalNum    int    `json:"total_num,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

type CategoryRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func (c CategoryRef) URL() string { return "/category/" + c.Slug + "/" }

type ArticleCard struct {
	ID             int64        `json:"id"`
	Title          string       `json:"title"`
	Summary        string       `json:"summary"`
	Slug           string       `json:"slug"`
	ImgLink        string       `json:"img_link"`
	CreatedAt      string       `json:"created_at"`
	UpdatedAt      string       `json:"updated_at"`
	Views          int          `json:"views"`
	IsTop          bool         `json:"is_top"`
	IsPublish      bool         `json:"is_publish"`
	Category       *CategoryRef `json:"category"`
	Tags           []Tag        `json:"tags"`
	URL            string       `json:"url"`
	TopicID        *int64       `json:"topic_id,omitempty"`
	TopicName      string       `json:"topic_name,omitempty"`
	TopicShortName string       `json:"topic_short_title,omitempty"`
	SubjectID      *int64       `json:"subject_id,omitempty"`
	SubjectName    string       `json:"subject_name,omitempty"`
	AuthorName     string       `json:"author_name,omitempty"`
}

type ArticleDetail struct {
	ArticleCard
	Body        string      `json:"body,omitempty"`
	BodyHTML    string      `json:"body_html,omitempty"`
	TOC         string      `json:"toc,omitempty"`
	HasMermaid  bool        `json:"has_mermaid,omitempty"`
	Prev        *ArticleNav `json:"prev"`
	Next        *ArticleNav `json:"next"`
	SubjectTree []Topic     `json:"subject_tree,omitempty"`
}

type ArticleNav struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Slug  string `json:"slug"`
	URL   string `json:"url"`
}

type SortOption string

const (
	SortTime  SortOption = "time"
	SortTop   SortOption = "top"
	SortViews SortOption = "views"
	SortHot   SortOption = "hot"
)

type ListParams struct {
	Page         int
	PageSize     int
	Sort         SortOption
	CategoryID   int64
	TagID        int64
	SubjectID    int64
	TopicID      int64
	Query        string
	Slug         string
	OnlyTop      bool
	IncludeDraft bool
	ExcludeIDs   []int64
}

type PageResult[T any] struct {
	Items    []T `json:"items"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Pages    int `json:"pages"`
}

func NormalizePage(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return page, pageSize
}

func TotalPages(total, pageSize int) int {
	if total == 0 || pageSize <= 0 {
		return 0
	}
	return int(math.Ceil(float64(total) / float64(pageSize)))
}

const articleCardSelect = `
SELECT a.id, a.title, a.summary, a.slug, a.img_link, a.created_at, a.updated_at,
       a.views, a.is_top, a.is_publish,
       c.id, c.name, c.slug,
       a.topic_id, COALESCE(tp.name, ''), COALESCE(a.topic_short_title, ''),
       a.topic_id, COALESCE(s.id, 0), COALESCE(s.name, ''),
       COALESCE(u.username, '')
FROM articles a
JOIN categories c ON c.id = a.category_id
LEFT JOIN topics tp ON tp.id = a.topic_id
LEFT JOIN subjects s ON s.id = tp.subject_id
LEFT JOIN users u ON u.id = a.author_id
`

func scanArticleCard(rows *sql.Rows) (ArticleCard, error) {
	var card ArticleCard
	var cat CategoryRef
	var isTop, isPublish int
	var topicID sql.NullInt64
	var topicName, topicShort string
	var topicID2 sql.NullInt64
	var subjectID int64
	var subjectName, authorName string
	err := rows.Scan(
		&card.ID, &card.Title, &card.Summary, &card.Slug, &card.ImgLink, &card.CreatedAt, &card.UpdatedAt,
		&card.Views, &isTop, &isPublish,
		&cat.ID, &cat.Name, &cat.Slug,
		&topicID, &topicName, &topicShort,
		&topicID2, &subjectID, &subjectName,
		&authorName,
	)
	if err != nil {
		return card, err
	}
	card.IsTop = isTop != 0
	card.IsPublish = isPublish != 0
	card.Category = &cat
	if topicID.Valid {
		id := topicID.Int64
		card.TopicID = &id
		card.TopicName = topicName
		card.TopicShortName = topicShort
		if subjectID != 0 {
			sid := subjectID
			card.SubjectID = &sid
			card.SubjectName = subjectName
		}
	}
	card.AuthorName = authorName
	card.URL = articleURL(card.Slug, card.TopicID)
	card.Tags = []Tag{}
	return card, nil
}

func articleURL(slug string, topicID *int64) string {
	if topicID != nil && *topicID > 0 {
		return "/subject/article/" + slug + "/"
	}
	return "/article/" + slug + "/"
}

func (s *Store) attachTags(cards []ArticleCard) error {
	if len(cards) == 0 {
		return nil
	}
	ids := make([]int64, len(cards))
	idx := make(map[int64]int, len(cards))
	for i := range cards {
		ids[i] = cards[i].ID
		idx[cards[i].ID] = i
	}
	q := `SELECT at.article_id, t.id, t.name, t.slug, t.description
		FROM article_tags at JOIN tags t ON t.id = at.tag_id
		WHERE at.article_id IN (` + placeholders(len(ids)) + `)
		ORDER BY t.id`
	rows, err := s.DB.Query(q, int64sToArgs(ids)...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var aid int64
		var t Tag
		if err := rows.Scan(&aid, &t.ID, &t.Name, &t.Slug, &t.Description); err != nil {
			return err
		}
		if i, ok := idx[aid]; ok {
			cards[i].Tags = append(cards[i].Tags, t)
		}
	}
	return rows.Err()
}

func articleOrder(sort SortOption) string {
	switch sort {
	case SortTop:
		return "a.is_top DESC, a.created_at DESC, a.id DESC"
	case SortViews:
		return "a.views DESC, a.updated_at DESC, a.id DESC"
	case SortHot:
		return "a.views DESC, a.created_at DESC, a.id DESC"
	default:
		return "a.created_at DESC, a.id DESC"
	}
}

func (s *Store) queryArticleCards(q string, args ...any) ([]ArticleCard, error) {
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cards := make([]ArticleCard, 0)
	for rows.Next() {
		c, err := scanArticleCard(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}

// HeroArticles selects homepage hero cards using the priority:
// pinned articles -> yesterday's most-read articles -> fallback sort order.
func (s *Store) HeroArticles(limit int, sort SortOption) ([]ArticleCard, error) {
	if limit <= 0 {
		limit = 3
	}
	if limit > 10 {
		limit = 10
	}
	selected := make([]ArticleCard, 0, limit)
	seen := make(map[int64]bool, limit)
	add := func(cards []ArticleCard) {
		for _, card := range cards {
			if len(selected) >= limit {
				return
			}
			if seen[card.ID] {
				continue
			}
			seen[card.ID] = true
			selected = append(selected, card)
		}
	}

	pinned, err := s.queryArticleCards(articleCardSelect+`
		WHERE a.is_publish = 1 AND a.is_top = 1
		ORDER BY a.created_at DESC, a.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	add(pinned)

	if len(selected) < limit {
		remaining := limit - len(selected)
		ranked, err := s.queryArticleCards(articleCardSelect+`
			JOIN article_daily_views dv ON dv.article_id = a.id AND dv.date = ?
			WHERE a.is_publish = 1 AND a.is_top = 0 AND dv.views > 0
			ORDER BY dv.views DESC, a.id DESC LIMIT ?`, yesterday(), remaining)
		if err != nil {
			return nil, err
		}
		add(ranked)
	}

	if len(selected) < limit {
		remaining := limit - len(selected)
		where := ` WHERE a.is_publish = 1`
		args := []any{}
		if len(selected) > 0 {
			ids := make([]int64, len(selected))
			for i, card := range selected {
				ids[i] = card.ID
			}
			where += ` AND a.id NOT IN (` + placeholders(len(ids)) + `)`
			args = append(args, int64sToArgs(ids)...)
		}
		args = append(args, remaining)
		fill, err := s.queryArticleCards(articleCardSelect+where+` ORDER BY `+articleOrder(sort)+` LIMIT ?`, args...)
		if err != nil {
			return nil, err
		}
		add(fill)
	}

	if err := s.attachTags(selected); err != nil {
		return nil, err
	}
	return selected, nil
}

// ListArticles returns paginated published articles for public pages.
func (s *Store) ListArticles(p ListParams) (PageResult[ArticleCard], error) {
	page, pageSize := NormalizePage(p.Page, p.PageSize)
	where := []string{"1=1"}
	args := []any{}
	join := ""
	if p.SubjectID > 0 {
		join = ` LEFT JOIN topics st ON st.id = a.topic_id `
		where = append(where, "st.subject_id = ?", "a.is_publish = 1")
		args = append(args, p.SubjectID)
	}
	if p.CategoryID > 0 {
		where = append(where, "a.category_id = ?")
		args = append(args, p.CategoryID)
	}
	if p.TagID > 0 {
		join += ` JOIN article_tags fat ON fat.article_id = a.id `
		where = append(where, "fat.tag_id = ?")
		args = append(args, p.TagID)
	}
	if p.TopicID > 0 {
		where = append(where, "a.topic_id = ?")
		args = append(args, p.TopicID)
	}
	if !p.IncludeDraft {
		where = append(where, "a.is_publish = 1")
	}
	if p.OnlyTop {
		where = append(where, "a.is_top = 1")
	}
	if len(p.ExcludeIDs) > 0 {
		where = append(where, "a.id NOT IN ("+placeholders(len(p.ExcludeIDs))+")")
		args = append(args, int64sToArgs(p.ExcludeIDs)...)
	}
	if slug := strings.TrimSpace(p.Slug); slug != "" {
		where = append(where, "a.slug = ?")
		args = append(args, slug)
	}
	if q := strings.TrimSpace(p.Query); q != "" {
		where = append(where, "(a.title LIKE ? OR a.summary LIKE ? OR a.body LIKE ? OR a.slug LIKE ?)")
		like := "%" + q + "%"
		args = append(args, like, like, like, like)
	}
	whereSQL := strings.Join(where, " AND ")

	countQ := `SELECT COUNT(DISTINCT a.id) FROM articles a ` + join + ` WHERE ` + whereSQL
	var total int
	if err := s.DB.QueryRow(countQ, args...).Scan(&total); err != nil {
		return PageResult[ArticleCard]{}, err
	}

	order := articleOrder(p.Sort)
	offset := (page - 1) * pageSize
	listArgs := append(append([]any{}, args...), pageSize, offset)
	q := articleCardSelect + join + ` WHERE ` + whereSQL + ` ORDER BY ` + order + ` LIMIT ? OFFSET ?`
	rows, err := s.DB.Query(q, listArgs...)
	if err != nil {
		return PageResult[ArticleCard]{}, err
	}
	cards := make([]ArticleCard, 0, pageSize)
	for rows.Next() {
		c, err := scanArticleCard(rows)
		if err != nil {
			rows.Close()
			return PageResult[ArticleCard]{}, err
		}
		cards = append(cards, c)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return PageResult[ArticleCard]{}, err
	}
	rows.Close()
	if err := s.attachTags(cards); err != nil {
		return PageResult[ArticleCard]{}, err
	}
	return PageResult[ArticleCard]{Items: cards, Total: total, Page: page, PageSize: pageSize, Pages: TotalPages(total, pageSize)}, nil
}

// SearchArticles uses SQLite FTS5 trigram index with LIKE fallback for short terms.
func (s *Store) SearchArticles(query string, page, pageSize int) (PageResult[ArticleCard], error) {
	page, pageSize = NormalizePage(page, pageSize)
	query = strings.TrimSpace(query)
	if query == "" {
		return PageResult[ArticleCard]{Items: []ArticleCard{}, Page: page, PageSize: pageSize}, nil
	}
	words := strings.Fields(query)
	where := []string{"a.is_publish = 1"}
	args := []any{}
	// FTS prefilter only when every word is at least 3 runes (trigram limit).
	useFTS := true
	for _, w := range words {
		if len([]rune(w)) < 3 {
			useFTS = false
			break
		}
	}
	if useFTS {
		ftsQuery := ""
		for i, w := range words {
			if i > 0 {
				ftsQuery += " AND "
			}
			ftsQuery += `"` + strings.ReplaceAll(w, `"`, `""`) + `"`
		}
		where = append(where, "a.id IN (SELECT rowid FROM articles_fts WHERE articles_fts MATCH ?)")
		args = append(args, ftsQuery)
	}
	for _, w := range words {
		where = append(where, "(a.title LIKE ? OR a.summary LIKE ? OR a.body LIKE ?)")
		like := "%" + w + "%"
		args = append(args, like, like, like)
	}
	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM articles a WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return PageResult[ArticleCard]{}, err
	}
	offset := (page - 1) * pageSize
	q := articleCardSelect + ` WHERE ` + whereSQL + ` ORDER BY a.views DESC, a.id DESC LIMIT ? OFFSET ?`
	listArgs := append(append([]any{}, args...), pageSize, offset)
	rows, err := s.DB.Query(q, listArgs...)
	if err != nil {
		return PageResult[ArticleCard]{}, err
	}
	cards := make([]ArticleCard, 0, pageSize)
	for rows.Next() {
		c, err := scanArticleCard(rows)
		if err != nil {
			rows.Close()
			return PageResult[ArticleCard]{}, err
		}
		cards = append(cards, c)
	}
	rows.Close()
	if err := s.attachTags(cards); err != nil {
		return PageResult[ArticleCard]{}, err
	}
	return PageResult[ArticleCard]{Items: cards, Total: total, Page: page, PageSize: pageSize, Pages: TotalPages(total, pageSize)}, nil
}

// GetArticleBySlug loads a full article with category/topic/tags.
func (s *Store) GetArticleBySlug(slug string, includeDraft bool) (*ArticleDetail, error) {
	where := "a.slug = ?"
	if !includeDraft {
		where += " AND a.is_publish = 1"
	}
	rows, err := s.DB.Query(articleCardSelect+` WHERE `+where, slug)
	if err != nil {
		return nil, err
	}
	if !rows.Next() {
		rows.Close()
		return nil, nil
	}
	card, err := scanArticleCard(rows)
	if err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	detail := &ArticleDetail{ArticleCard: card}
	rows, err = s.DB.Query(`SELECT body FROM articles WHERE id = ?`, card.ID)
	if err != nil {
		return nil, err
	}
	if rows.Next() {
		if err := rows.Scan(&detail.Body); err != nil {
			rows.Close()
			return nil, err
		}
	}
	rows.Close()
	detail.Tags, err = s.articleTags(card.ID)
	if err != nil {
		return nil, err
	}
	if err := s.fillArticleNavigation(detail); err != nil {
		return nil, err
	}
	return detail, nil
}

func (s *Store) articleTags(articleID int64) ([]Tag, error) {
	rows, err := s.DB.Query(`SELECT t.id, t.name, t.slug, t.description FROM article_tags at JOIN tags t ON t.id = at.tag_id WHERE at.article_id = ? ORDER BY t.id`, articleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tags := []Tag{}
	for rows.Next() {
		var t Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.Description); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

func (s *Store) fillArticleNavigation(a *ArticleDetail) error {
	if a.TopicID != nil && a.SubjectID != nil {
		// Order inside the subject: topic sort_order asc, topic id desc,
		// article topic_order asc, article id desc.
		rows, err := s.DB.Query(`
			SELECT a.id, a.title, a.slug, a.topic_id
			FROM articles a JOIN topics tp ON tp.id = a.topic_id
			WHERE a.is_publish = 1 AND tp.subject_id = ?
			ORDER BY tp.sort_order ASC, tp.id DESC, COALESCE(a.topic_order, 99) ASC, a.id DESC`, *a.SubjectID)
		if err != nil {
			return err
		}
		var list []ArticleNav
		for rows.Next() {
			var n ArticleNav
			var tid int64
			if err := rows.Scan(&n.ID, &n.Title, &n.Slug, &tid); err != nil {
				rows.Close()
				return err
			}
			t := tid
			n.URL = articleURL(n.Slug, &t)
			list = append(list, n)
		}
		rows.Close()
		for i, n := range list {
			if n.ID == a.ID {
				if i > 0 {
					p := list[i-1]
					a.Prev = &p
				}
				if i < len(list)-1 {
					nx := list[i+1]
					a.Next = &nx
				}
				break
			}
		}
		// subject tree
		tree, err := s.SubjectTopics(*a.SubjectID, true)
		if err != nil {
			return err
		}
		a.SubjectTree = tree
		return nil
	}
	// Non-topic articles: prev/next among published articles without topic, ordered by id.
	var prev ArticleNav
	var ptid sql.NullInt64
	err := s.DB.QueryRow(`SELECT id, title, slug, topic_id FROM articles WHERE is_publish = 1 AND topic_id IS NULL AND id < ? ORDER BY id DESC LIMIT 1`, a.ID).
		Scan(&prev.ID, &prev.Title, &prev.Slug, &ptid)
	if err == nil {
		prev.URL = "/article/" + prev.Slug + "/"
		a.Prev = &prev
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	var next ArticleNav
	err = s.DB.QueryRow(`SELECT id, title, slug, topic_id FROM articles WHERE is_publish = 1 AND topic_id IS NULL AND id > ? ORDER BY id ASC LIMIT 1`, a.ID).
		Scan(&next.ID, &next.Title, &next.Slug, &ptid)
	if err == nil {
		next.URL = "/article/" + next.Slug + "/"
		a.Next = &next
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	return nil
}

// HotArticles returns yesterday's most read articles.
func (s *Store) HotArticles(limit int) ([]ArticleCard, error) {
	if limit <= 0 {
		limit = 10
	}
	date := yesterday()
	rows, err := s.DB.Query(articleCardSelect+`
		JOIN article_daily_views dv ON dv.article_id = a.id AND dv.date = ?
		WHERE a.is_publish = 1 AND dv.views > 0
		ORDER BY dv.views DESC LIMIT ?`, date, limit)
	if err != nil {
		return nil, err
	}
	cards := []ArticleCard{}
	for rows.Next() {
		c, err := scanArticleCard(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		cards = append(cards, c)
	}
	rows.Close()
	return cards, rows.Err()
}

func yesterday() string {
	now := NowDateTime()
	return now.AddDate(0, 0, -1).Format("2006-01-02")
}

// GetArticleForAdmin returns raw article fields for admin editing.
func (s *Store) GetArticleForAdmin(id int64) (*AdminArticle, error) {
	a := &AdminArticle{}
	var topicID, topicOrder sql.NullInt64
	var topicShort sql.NullString
	var isTop, isPublish int
	var tagIDs []int64
	err := s.DB.QueryRow(`SELECT id, title, summary, body, slug, img_link, is_top, is_publish,
		category_id, topic_id, topic_order, topic_short_title, views, created_at, updated_at
		FROM articles WHERE id = ?`, id).
		Scan(&a.ID, &a.Title, &a.Summary, &a.Body, &a.Slug, &a.ImgLink, &isTop, &isPublish,
			&a.CategoryID, &topicID, &topicOrder, &topicShort, &a.Views, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	a.IsTop = isTop != 0
	a.IsPublish = isPublish != 0
	if topicID.Valid {
		v := topicID.Int64
		a.TopicID = &v
	}
	if topicOrder.Valid {
		v := int(topicOrder.Int64)
		a.TopicOrder = &v
	}
	if topicShort.Valid {
		v := topicShort.String
		a.TopicShortTitle = &v
	}
	rows, err := s.DB.Query(`SELECT tag_id FROM article_tags WHERE article_id = ?`, id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var tid int64
		if err := rows.Scan(&tid); err != nil {
			rows.Close()
			return nil, err
		}
		tagIDs = append(tagIDs, tid)
	}
	rows.Close()
	a.TagIDs = tagIDs
	if a.TagIDs == nil {
		a.TagIDs = []int64{}
	}
	return a, nil
}

type AdminArticle struct {
	ID              int64   `json:"id"`
	Title           string  `json:"title"`
	Summary         string  `json:"summary"`
	Body            string  `json:"body"`
	Slug            string  `json:"slug"`
	ImgLink         string  `json:"img_link"`
	IsTop           bool    `json:"is_top"`
	IsPublish       bool    `json:"is_publish"`
	CategoryID      int64   `json:"category_id"`
	TopicID         *int64  `json:"topic_id"`
	TopicOrder      *int    `json:"topic_order"`
	TopicShortTitle *string `json:"topic_short_title"`
	Views           int     `json:"views"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
	TagIDs          []int64 `json:"tag_ids"`
}

type AdminArticleListItem struct {
	ID         int64  `json:"id"`
	Title      string `json:"title"`
	Slug       string `json:"slug"`
	Category   string `json:"category"`
	CategoryID int64  `json:"category_id"`
	IsTop      bool   `json:"is_top"`
	IsPublish  bool   `json:"is_publish"`
	Views      int    `json:"views"`
	TopicName  string `json:"topic_name"`
	TopicID    *int64 `json:"topic_id"`
	UpdatedAt  string `json:"updated_at"`
	CreatedAt  string `json:"created_at"`
}

func (s *Store) AdminListArticles(page, pageSize int, query string, categoryID int64, publishFilter int, sortKey string) (PageResult[AdminArticleListItem], error) {
	page, pageSize = NormalizePage(page, pageSize)
	from := `FROM articles a
		JOIN categories c ON c.id = a.category_id
		LEFT JOIN topics tp ON tp.id = a.topic_id`
	where := []string{"1=1"}
	args := []any{}
	if q := strings.TrimSpace(query); q != "" {
		like := "%" + q + "%"
		where = append(where, "(a.title LIKE ? OR a.slug LIKE ? OR c.name LIKE ? OR COALESCE(tp.name, '') LIKE ?)")
		args = append(args, like, like, like, like)
	}
	if categoryID > 0 {
		where = append(where, "a.category_id = ?")
		args = append(args, categoryID)
	}
	if publishFilter == 0 || publishFilter == 1 {
		where = append(where, "a.is_publish = ?")
		args = append(args, publishFilter)
	}
	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(*) `+from+` WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return PageResult[AdminArticleListItem]{}, err
	}
	order := "a.id DESC"
	switch sortKey {
	case "id_asc":
		order = "a.id ASC"
	case "views_desc":
		order = "a.views DESC, a.id DESC"
	case "views_asc":
		order = "a.views ASC, a.id DESC"
	case "updated_at_asc":
		order = "a.updated_at ASC, a.id DESC"
	case "updated_at_desc":
		order = "a.updated_at DESC, a.id DESC"
	case "created_at_asc":
		order = "a.created_at ASC, a.id DESC"
	case "created_at_desc":
		order = "a.created_at DESC, a.id DESC"
	}
	offset := (page - 1) * pageSize
	q := `SELECT a.id, a.title, a.slug, c.name, a.category_id, a.is_top, a.is_publish, a.views,
		COALESCE(tp.name, ''), a.topic_id, a.updated_at, a.created_at ` + from + ` WHERE ` + whereSQL +
		` ORDER BY ` + order + ` LIMIT ? OFFSET ?`
	rows, err := s.DB.Query(q, append(args, pageSize, offset)...)
	if err != nil {
		return PageResult[AdminArticleListItem]{}, err
	}
	items := []AdminArticleListItem{}
	for rows.Next() {
		var it AdminArticleListItem
		var isTop, isPublish int
		var tid sql.NullInt64
		if err := rows.Scan(&it.ID, &it.Title, &it.Slug, &it.Category, &it.CategoryID, &isTop, &isPublish, &it.Views, &it.TopicName, &tid, &it.UpdatedAt, &it.CreatedAt); err != nil {
			rows.Close()
			return PageResult[AdminArticleListItem]{}, err
		}
		it.IsTop = isTop != 0
		it.IsPublish = isPublish != 0
		if tid.Valid {
			v := tid.Int64
			it.TopicID = &v
		}
		items = append(items, it)
	}
	rows.Close()
	return PageResult[AdminArticleListItem]{Items: items, Total: total, Page: page, PageSize: pageSize, Pages: TotalPages(total, pageSize)}, nil
}

func (s *Store) SaveArticle(a *AdminArticle, id int64) (int64, error) {
	now := Now()
	if strings.TrimSpace(a.Slug) == "" {
		// auto-slug fallback; imported Chinese titles get a timestamp suffix
		base := SlugifySafe(a.Title)
		if base == "" {
			base = fmt.Sprintf("article-%d", nowUnix())
		}
		a.Slug = base
	}
	isTop := 0
	if a.IsTop {
		isTop = 1
	}
	isPublish := 0
	if a.IsPublish {
		isPublish = 1
	}
	var topicID, topicOrder any
	if a.TopicID != nil && *a.TopicID > 0 {
		topicID = *a.TopicID
	}
	if a.TopicOrder != nil {
		topicOrder = *a.TopicOrder
	}
	var shortTitle any
	if a.TopicShortTitle != nil && strings.TrimSpace(*a.TopicShortTitle) != "" {
		shortTitle = strings.TrimSpace(*a.TopicShortTitle)
	}
	if a.Summary == "" {
		a.Summary = truncateRunes(stripMarkdown(a.Body), 120)
	}
	return func() (int64, error) {
		var articleID int64
		err := s.withTx(func(tx *sql.Tx) error {
			if id > 0 {
				var oldPublish int
				err := tx.QueryRow(`SELECT is_publish FROM articles WHERE id = ?`, id).Scan(&oldPublish)
				if err != nil {
					return err
				}
				createdAtExpr := ""
				args := []any{a.Title, a.Summary, a.Body, a.ImgLink, now, a.CategoryID, topicID, topicOrder, shortTitle, a.Slug, isTop, isPublish}
				if oldPublish == 0 && isPublish == 1 {
					createdAtExpr = ", created_at = ?"
					args = append(args, now)
				}
				args = append(args, id)
				_, err = tx.Exec(`UPDATE articles SET title=?, summary=?, body=?, img_link=?, updated_at=?,
					category_id=?, topic_id=?, topic_order=?, topic_short_title=?, slug=?, is_top=?, is_publish=?`+createdAtExpr+` WHERE id=?`, args...)
				if err != nil {
					return err
				}
				articleID = id
			} else {
				res, err := tx.Exec(`INSERT INTO articles(title, summary, body, img_link, created_at, updated_at,
					views, slug, is_top, is_publish, category_id, topic_id, topic_order, topic_short_title, author_id)
					VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, ?, ?, (SELECT id FROM users ORDER BY id LIMIT 1))`,
					a.Title, a.Summary, a.Body, a.ImgLink, now, now, a.Slug, isTop, isPublish, a.CategoryID, topicID, topicOrder, shortTitle)
				if err != nil {
					return err
				}
				articleID, err = res.LastInsertId()
				if err != nil {
					return err
				}
			}
			if _, err := tx.Exec(`DELETE FROM article_tags WHERE article_id = ?`, articleID); err != nil {
				return err
			}
			for _, tid := range a.TagIDs {
				if _, err := tx.Exec(`INSERT OR IGNORE INTO article_tags(article_id, tag_id) VALUES (?, ?)`, articleID, tid); err != nil {
					return err
				}
			}
			return nil
		})
		return articleID, err
	}()
}

func (s *Store) DeleteArticle(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM articles WHERE id = ?`, id)
	return err
}

var nonWordRe = regexp.MustCompile(`[^\p{L}\p{N}\s_-]+`)

// SlugifySafe builds slugs from ASCII/CJK text similar to markdown.Slugify.
func SlugifySafe(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "-")
	var b strings.Builder
	for _, r := range s {
		if r == '-' || r == '_' || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r > 127 {
			b.WriteRune(r)
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 80 {
		out = out[:80]
	}
	return out
}

func truncateRunes(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n]) + "..."
}

func stripMarkdown(s string) string {
	// rough plain-text extraction for summary generation
	s = regexp.MustCompile("(?s)```.*?```").ReplaceAllString(s, " ")
	s = regexp.MustCompile("`[^`]*`").ReplaceAllString(s, " ")
	s = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`).ReplaceAllString(s, " ")
	s = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`).ReplaceAllString(s, "$1")
	s = regexp.MustCompile(`(?m)^[#>*\-\s]+`).ReplaceAllString(s, " ")
	s = regexp.MustCompile(`\s+`).ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

// DashboardCounts returns simple counts for the admin dashboard.
func (s *Store) DashboardCounts() (map[string]int, error) {
	out := map[string]int{}
	queries := map[string]string{
		"articles":        "SELECT COUNT(*) FROM articles",
		"drafts":          "SELECT COUNT(*) FROM articles WHERE is_publish = 0",
		"categories":      "SELECT COUNT(*) FROM categories",
		"tags":            "SELECT COUNT(*) FROM tags",
		"subjects":        "SELECT COUNT(*) FROM subjects",
		"notes":           "SELECT COUNT(*) FROM notes",
		"friends":         "SELECT COUNT(*) FROM friend_links",
		"article_prompts": "SELECT COUNT(*) FROM article_prompts",
		"feedback":        "SELECT COUNT(*) FROM agent_feedback",
	}
	for k, q := range queries {
		var n int
		if err := s.DB.QueryRow(q).Scan(&n); err != nil {
			return nil, err
		}
		out[k] = n
	}
	return out, nil
}

// ArticleBodyText returns the raw Markdown body for search snippets.
func (s *Store) ArticleBodyText(id int64) (string, error) {
	var body string
	err := s.DB.QueryRow(`SELECT body FROM articles WHERE id = ?`, id).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return body, err
}
