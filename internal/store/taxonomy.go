package store

import (
	"database/sql"
	"errors"
	"strings"
)

// ---------- categories ----------

func (s *Store) ListCategories(withCounts bool) ([]Category, error) {
	q := `SELECT c.id, c.name, c.slug, c.description, c.created_at, c.updated_at FROM categories c`
	if withCounts {
		q = `SELECT c.id, c.name, c.slug, c.description, c.created_at, c.updated_at,
			(SELECT COUNT(*) FROM articles a WHERE a.category_id = c.id AND a.is_publish = 1) AS total_num
			FROM categories c WHERE total_num > 0 ORDER BY total_num DESC, c.id ASC`
	} else {
		q += ` ORDER BY c.id ASC`
	}
	rows, err := s.DB.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Category{}
	for rows.Next() {
		var c Category
		if withCounts {
			if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt, &c.UpdatedAt, &c.TotalNum); err != nil {
				return nil, err
			}
		} else {
			if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt, &c.UpdatedAt); err != nil {
				return nil, err
			}
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) ListAllCategoriesWithCounts() ([]Category, error) {
	q := `SELECT c.id, c.name, c.slug, c.description, c.created_at, c.updated_at,
		(SELECT COUNT(*) FROM articles a WHERE a.category_id = c.id AND a.is_publish = 1) AS total_num
		FROM categories c ORDER BY total_num DESC, c.id ASC`
	rows, err := s.DB.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Category{}
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt, &c.UpdatedAt, &c.TotalNum); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) GetCategoryBySlug(slug string) (*Category, error) {
	c := &Category{}
	err := s.DB.QueryRow(`SELECT id, name, slug, description, created_at, updated_at FROM categories WHERE slug = ?`, slug).
		Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM articles WHERE category_id = ? AND is_publish = 1`, c.ID).Scan(&c.TotalNum); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Store) GetCategoryByID(id int64) (*Category, error) {
	c := &Category{}
	err := s.DB.QueryRow(`SELECT id, name, slug, description, created_at, updated_at FROM categories WHERE id = ?`, id).
		Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return c, err
}

func (s *Store) SaveCategory(c *Category, id int64) (int64, error) {
	now := Now()
	if strings.TrimSpace(c.Slug) == "" {
		c.Slug = SlugifySafe(c.Name)
	}
	if id > 0 {
		_, err := s.DB.Exec(`UPDATE categories SET name=?, slug=?, description=?, updated_at=? WHERE id=?`, c.Name, c.Slug, c.Description, now, id)
		return id, err
	}
	res, err := s.DB.Exec(`INSERT INTO categories(name, slug, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`, c.Name, c.Slug, c.Description, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) DeleteCategory(id int64) error {
	var n int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM articles WHERE category_id = ?`, id).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return errors.New("该分类下仍有文章，无法删除")
	}
	_, err := s.DB.Exec(`DELETE FROM categories WHERE id = ?`, id)
	return err
}

// ---------- tags ----------

func (s *Store) ListTags(withCounts bool, limit int) ([]Tag, error) {
	var q string
	if withCounts {
		q = `SELECT t.id, t.name, t.slug, t.description, t.created_at, t.updated_at,
			(SELECT COUNT(*) FROM article_tags at JOIN articles a ON a.id = at.article_id
			 WHERE at.tag_id = t.id AND a.is_publish = 1) AS total_num
			FROM tags t WHERE total_num > 0 ORDER BY total_num DESC, t.id ASC`
	} else {
		q = `SELECT t.id, t.name, t.slug, t.description, t.created_at, t.updated_at FROM tags t ORDER BY t.id ASC`
	}
	var rows *sql.Rows
	var err error
	if limit > 0 {
		rows, err = s.DB.Query(q+` LIMIT ?`, limit)
	} else {
		rows, err = s.DB.Query(q)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Tag{}
	for rows.Next() {
		var t Tag
		if withCounts {
			if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.Description, &t.CreatedAt, &t.UpdatedAt, &t.TotalNum); err != nil {
				return nil, err
			}
		} else {
			if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.Description, &t.CreatedAt, &t.UpdatedAt); err != nil {
				return nil, err
			}
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) ListAllTagsWithCounts(limit int) ([]Tag, error) {
	q := `SELECT t.id, t.name, t.slug, t.description, t.created_at, t.updated_at,
		(SELECT COUNT(*) FROM article_tags at JOIN articles a ON a.id = at.article_id
		 WHERE at.tag_id = t.id AND a.is_publish = 1) AS total_num
		FROM tags t ORDER BY total_num DESC, t.id ASC`
	var rows *sql.Rows
	var err error
	if limit > 0 {
		rows, err = s.DB.Query(q+` LIMIT ?`, limit)
	} else {
		rows, err = s.DB.Query(q)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Tag{}
	for rows.Next() {
		var t Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.Description, &t.CreatedAt, &t.UpdatedAt, &t.TotalNum); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) GetTagBySlug(slug string) (*Tag, error) {
	t := &Tag{}
	err := s.DB.QueryRow(`SELECT id, name, slug, description, created_at, updated_at FROM tags WHERE slug = ?`, slug).
		Scan(&t.ID, &t.Name, &t.Slug, &t.Description, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM article_tags at JOIN articles a ON a.id = at.article_id WHERE at.tag_id = ? AND a.is_publish = 1`, t.ID).Scan(&t.TotalNum); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Store) GetTagByID(id int64) (*Tag, error) {
	t := &Tag{}
	err := s.DB.QueryRow(`SELECT id, name, slug, description, created_at, updated_at FROM tags WHERE id = ?`, id).
		Scan(&t.ID, &t.Name, &t.Slug, &t.Description, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return t, err
}

func (s *Store) SaveTag(t *Tag, id int64) (int64, error) {
	now := Now()
	if strings.TrimSpace(t.Slug) == "" {
		t.Slug = SlugifySafe(t.Name)
	}
	if id > 0 {
		_, err := s.DB.Exec(`UPDATE tags SET name=?, slug=?, description=?, updated_at=? WHERE id=?`, t.Name, t.Slug, t.Description, now, id)
		return id, err
	}
	res, err := s.DB.Exec(`INSERT INTO tags(name, slug, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`, t.Name, t.Slug, t.Description, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) DeleteTag(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM tags WHERE id = ?`, id)
	return err
}

// ---------- subjects & topics ----------

type Subject struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	SortOrder    int    `json:"sort_order"`
	CoverImage   string `json:"cover_image"`
	ArticleCount int    `json:"article_count"`
	CreatedAt    string `json:"created_at,omitempty"`
	UpdatedAt    string `json:"updated_at,omitempty"`
}

type Topic struct {
	ID          int64         `json:"id"`
	Name        string        `json:"name"`
	SubjectID   int64         `json:"subject_id"`
	SubjectName string        `json:"subject_name,omitempty"`
	SortOrder   int           `json:"sort_order"`
	CreatedAt   string        `json:"created_at,omitempty"`
	UpdatedAt   string        `json:"updated_at,omitempty"`
	Articles    []ArticleCard `json:"articles,omitempty"`
}

func (s *Store) ListSubjects(withCount bool) ([]Subject, error) {
	q := `SELECT id, name, description, sort_order, cover_image, created_at, updated_at FROM subjects ORDER BY sort_order ASC, id ASC`
	if withCount {
		q = `SELECT s.id, s.name, s.description, s.sort_order, s.cover_image, s.created_at, s.updated_at,
			(SELECT COUNT(*) FROM articles a JOIN topics tp ON tp.id = a.topic_id
			 WHERE tp.subject_id = s.id AND a.is_publish = 1) AS article_count
			FROM subjects s ORDER BY s.sort_order ASC, s.id ASC`
	}
	rows, err := s.DB.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Subject{}
	for rows.Next() {
		var sub Subject
		if withCount {
			if err := rows.Scan(&sub.ID, &sub.Name, &sub.Description, &sub.SortOrder, &sub.CoverImage, &sub.CreatedAt, &sub.UpdatedAt, &sub.ArticleCount); err != nil {
				return nil, err
			}
		} else {
			if err := rows.Scan(&sub.ID, &sub.Name, &sub.Description, &sub.SortOrder, &sub.CoverImage, &sub.CreatedAt, &sub.UpdatedAt); err != nil {
				return nil, err
			}
		}
		out = append(out, sub)
	}
	return out, rows.Err()
}

func (s *Store) GetSubject(id int64) (*Subject, error) {
	sub := &Subject{}
	err := s.DB.QueryRow(`SELECT id, name, description, sort_order, cover_image, created_at, updated_at FROM subjects WHERE id = ?`, id).
		Scan(&sub.ID, &sub.Name, &sub.Description, &sub.SortOrder, &sub.CoverImage, &sub.CreatedAt, &sub.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM articles a JOIN topics tp ON tp.id = a.topic_id WHERE tp.subject_id = ? AND a.is_publish = 1`, id).Scan(&sub.ArticleCount); err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *Store) SaveSubject(sub *Subject, id int64) (int64, error) {
	now := Now()
	if id > 0 {
		_, err := s.DB.Exec(`UPDATE subjects SET name=?, description=?, sort_order=?, cover_image=?, updated_at=? WHERE id=?`,
			sub.Name, sub.Description, sub.SortOrder, sub.CoverImage, now, id)
		return id, err
	}
	res, err := s.DB.Exec(`INSERT INTO subjects(name, description, sort_order, cover_image, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		sub.Name, sub.Description, sub.SortOrder, sub.CoverImage, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) DeleteSubject(id int64) error {
	var n int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM topics WHERE subject_id = ?`, id).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return errors.New("该专题下仍有主题，请先删除主题")
	}
	_, err := s.DB.Exec(`DELETE FROM subjects WHERE id = ?`, id)
	return err
}

// SubjectTopics returns topics of a subject. When withArticles is true each
// topic carries its published articles (used by public subject pages/tree).
func (s *Store) SubjectTopics(subjectID int64, withArticles bool) ([]Topic, error) {
	rows, err := s.DB.Query(`SELECT id, name, subject_id, sort_order, created_at, updated_at
		FROM topics WHERE subject_id = ? ORDER BY sort_order ASC, id DESC`, subjectID)
	if err != nil {
		return nil, err
	}
	topics := []Topic{}
	for rows.Next() {
		var t Topic
		if err := rows.Scan(&t.ID, &t.Name, &t.SubjectID, &t.SortOrder, &t.CreatedAt, &t.UpdatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		topics = append(topics, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !withArticles {
		return topics, nil
	}
	for i := range topics {
		articles, err := s.topicArticles(topics[i].ID)
		if err != nil {
			return nil, err
		}
		topics[i].Articles = articles
	}
	return topics, nil
}

// topicArticles returns published articles of one topic in display order.
func (s *Store) topicArticles(topicID int64) ([]ArticleCard, error) {
	rows, err := s.DB.Query(articleCardSelect+` WHERE a.topic_id = ? AND a.is_publish = 1
		ORDER BY COALESCE(a.topic_order, 99) ASC, a.id DESC`, topicID)
	if err != nil {
		return nil, err
	}
	out := []ArticleCard{}
	for rows.Next() {
		c, err := scanArticleCard(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.attachTags(out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) ListTopics(subjectID int64) ([]Topic, error) {
	q := `SELECT tp.id, tp.name, tp.subject_id, s.name, tp.sort_order, tp.created_at, tp.updated_at
		FROM topics tp JOIN subjects s ON s.id = tp.subject_id`
	args := []any{}
	if subjectID > 0 {
		q += ` WHERE tp.subject_id = ?`
		args = append(args, subjectID)
	}
	q += ` ORDER BY tp.subject_id ASC, tp.sort_order ASC, tp.id DESC`
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Topic{}
	for rows.Next() {
		var t Topic
		if err := rows.Scan(&t.ID, &t.Name, &t.SubjectID, &t.SubjectName, &t.SortOrder, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) GetTopic(id int64) (*Topic, error) {
	t := &Topic{}
	err := s.DB.QueryRow(`SELECT tp.id, tp.name, tp.subject_id, s.name, tp.sort_order, tp.created_at, tp.updated_at
		FROM topics tp JOIN subjects s ON s.id = tp.subject_id WHERE tp.id = ?`, id).
		Scan(&t.ID, &t.Name, &t.SubjectID, &t.SubjectName, &t.SortOrder, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return t, err
}

func (s *Store) SaveTopic(t *Topic, id int64) (int64, error) {
	now := Now()
	if id > 0 {
		_, err := s.DB.Exec(`UPDATE topics SET name=?, subject_id=?, sort_order=?, updated_at=? WHERE id=?`,
			t.Name, t.SubjectID, t.SortOrder, now, id)
		return id, err
	}
	res, err := s.DB.Exec(`INSERT INTO topics(name, subject_id, sort_order, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		t.Name, t.SubjectID, t.SortOrder, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) DeleteTopic(id int64) error {
	var n int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM articles WHERE topic_id = ?`, id).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return errors.New("该主题下仍有文章，请先移除文章关联")
	}
	_, err := s.DB.Exec(`DELETE FROM topics WHERE id = ?`, id)
	return err
}
