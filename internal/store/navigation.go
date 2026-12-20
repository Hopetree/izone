package store

import (
	"database/sql"
	"errors"
	"strings"
)

type NavCategory struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Color       string `json:"color"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
	IsShow      bool   `json:"is_show"`
	LinkCount   int    `json:"link_count"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

type NavLink struct {
	ID            int64  `json:"id"`
	CategoryID    int64  `json:"category_id"`
	CategoryName  string `json:"category_name,omitempty"`
	CategoryColor string `json:"category_color,omitempty"`
	Name          string `json:"name"`
	URL           string `json:"url"`
	Icon          string `json:"icon"`
	Description   string `json:"description"`
	IsPinned      bool   `json:"is_pinned"`
	IsShow        bool   `json:"is_show"`
	SortOrder     int    `json:"sort_order"`
	CreatedAt     string `json:"created_at,omitempty"`
	UpdatedAt     string `json:"updated_at,omitempty"`
}

type NavCategoryWithLinks struct {
	NavCategory
	Links []NavLink `json:"links"`
}

type Navigation struct {
	Categories []NavCategoryWithLinks `json:"categories"`
	Total      int                    `json:"total"`
}

func (s *Store) ListNavCategories(onlyVisible bool) ([]NavCategory, error) {
	q := `SELECT c.id, c.name, c.color, c.description, c.sort_order, c.is_show, c.created_at, c.updated_at,
		(SELECT COUNT(*) FROM nav_links l WHERE l.category_id = c.id) AS link_count
		FROM nav_categories c`
	if onlyVisible {
		q += ` WHERE c.is_show = 1`
	}
	q += ` ORDER BY c.sort_order ASC, c.id ASC`
	rows, err := s.DB.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []NavCategory{}
	for rows.Next() {
		var c NavCategory
		var show int
		if err := rows.Scan(&c.ID, &c.Name, &c.Color, &c.Description, &c.SortOrder, &show, &c.CreatedAt, &c.UpdatedAt, &c.LinkCount); err != nil {
			return nil, err
		}
		c.IsShow = show != 0
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) GetNavCategory(id int64) (*NavCategory, error) {
	c := &NavCategory{}
	var show int
	err := s.DB.QueryRow(`SELECT c.id, c.name, c.color, c.description, c.sort_order, c.is_show, c.created_at, c.updated_at,
		(SELECT COUNT(*) FROM nav_links l WHERE l.category_id = c.id) AS link_count
		FROM nav_categories c WHERE c.id = ?`, id).
		Scan(&c.ID, &c.Name, &c.Color, &c.Description, &c.SortOrder, &show, &c.CreatedAt, &c.UpdatedAt, &c.LinkCount)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c.IsShow = show != 0
	return c, nil
}

func (s *Store) SaveNavCategory(c *NavCategory, id int64) (int64, error) {
	now := Now()
	show := 0
	if c.IsShow {
		show = 1
	}
	if id > 0 {
		_, err := s.DB.Exec(`UPDATE nav_categories SET name=?, color=?, description=?, sort_order=?, is_show=?, updated_at=? WHERE id=?`,
			c.Name, c.Color, c.Description, c.SortOrder, show, now, id)
		return id, err
	}
	res, err := s.DB.Exec(`INSERT INTO nav_categories(name, color, description, sort_order, is_show, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		c.Name, c.Color, c.Description, c.SortOrder, show, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) DeleteNavCategory(id int64) error {
	var count int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM nav_links WHERE category_id = ?`, id).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return errors.New("该分类下仍有站点，无法删除")
	}
	_, err := s.DB.Exec(`DELETE FROM nav_categories WHERE id = ?`, id)
	return err
}

func (s *Store) ListNavLinks(onlyVisible bool, categoryID int64) ([]NavLink, error) {
	q := `SELECT l.id, l.category_id, c.name, c.color, l.name, l.url, l.icon, l.description,
		l.is_pinned, l.is_show, l.sort_order, l.created_at, l.updated_at
		FROM nav_links l JOIN nav_categories c ON c.id = l.category_id`
	where := []string{}
	args := []any{}
	if onlyVisible {
		where = append(where, "c.is_show = 1", "l.is_show = 1")
	}
	if categoryID > 0 {
		where = append(where, "l.category_id = ?")
		args = append(args, categoryID)
	}
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	q += ` ORDER BY c.sort_order ASC, c.id ASC, l.sort_order ASC, l.id ASC`
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []NavLink{}
	for rows.Next() {
		var l NavLink
		var pinned, show int
		if err := rows.Scan(&l.ID, &l.CategoryID, &l.CategoryName, &l.CategoryColor, &l.Name, &l.URL,
			&l.Icon, &l.Description, &pinned, &show, &l.SortOrder, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		l.IsPinned = pinned != 0
		l.IsShow = show != 0
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Store) GetNavLink(id int64) (*NavLink, error) {
	l := &NavLink{}
	var pinned, show int
	err := s.DB.QueryRow(`SELECT l.id, l.category_id, c.name, c.color, l.name, l.url, l.icon, l.description,
		l.is_pinned, l.is_show, l.sort_order, l.created_at, l.updated_at
		FROM nav_links l JOIN nav_categories c ON c.id = l.category_id WHERE l.id = ?`, id).
		Scan(&l.ID, &l.CategoryID, &l.CategoryName, &l.CategoryColor, &l.Name, &l.URL,
			&l.Icon, &l.Description, &pinned, &show, &l.SortOrder, &l.CreatedAt, &l.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	l.IsPinned = pinned != 0
	l.IsShow = show != 0
	return l, nil
}

func (s *Store) ensureNavCategoryExists(id int64) error {
	var one int
	err := s.DB.QueryRow(`SELECT 1 FROM nav_categories WHERE id = ?`, id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("分类不存在")
	}
	return err
}

func (s *Store) SaveNavLink(l *NavLink, id int64) (int64, error) {
	if err := s.ensureNavCategoryExists(l.CategoryID); err != nil {
		return 0, err
	}
	now := Now()
	pinned, show := 0, 0
	if l.IsPinned {
		pinned = 1
	}
	if l.IsShow {
		show = 1
	}
	if id > 0 {
		_, err := s.DB.Exec(`UPDATE nav_links SET category_id=?, name=?, url=?, icon=?, description=?,
			is_pinned=?, is_show=?, sort_order=?, updated_at=? WHERE id=?`,
			l.CategoryID, l.Name, l.URL, l.Icon, l.Description, pinned, show, l.SortOrder, now, id)
		return id, err
	}
	res, err := s.DB.Exec(`INSERT INTO nav_links(category_id, name, url, icon, description, is_pinned, is_show, sort_order, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		l.CategoryID, l.Name, l.URL, l.Icon, l.Description, pinned, show, l.SortOrder, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) DeleteNavLink(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM nav_links WHERE id = ?`, id)
	return err
}

func (s *Store) Navigation() (Navigation, error) {
	cats, err := s.ListNavCategories(true)
	if err != nil {
		return Navigation{}, err
	}
	links, err := s.ListNavLinks(true, 0)
	if err != nil {
		return Navigation{}, err
	}
	byCategory := make(map[int64][]NavLink, len(cats))
	for _, l := range links {
		byCategory[l.CategoryID] = append(byCategory[l.CategoryID], l)
	}
	out := make([]NavCategoryWithLinks, 0, len(cats))
	total := 0
	for _, c := range cats {
		items := byCategory[c.ID]
		if len(items) == 0 {
			continue
		}
		c.LinkCount = len(items)
		out = append(out, NavCategoryWithLinks{NavCategory: c, Links: items})
		total += len(items)
	}
	return Navigation{Categories: out, Total: total}, nil
}
