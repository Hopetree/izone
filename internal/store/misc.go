package store

import (
	"database/sql"
	"errors"
	"net/url"
	"strings"
)

// ---------- notes ----------

type Note struct {
	ID        int64    `json:"id"`
	Title     string   `json:"title"`
	Content   string   `json:"content"`
	Tags      []string `json:"tags"`
	TagsRaw   string   `json:"-"`
	IsPublish bool     `json:"is_publish"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

func (n *Note) parseTags() {
	n.Tags = []string{}
	for _, t := range strings.Split(n.TagsRaw, ",") {
		t = strings.TrimSpace(t)
		if t != "" {
			n.Tags = append(n.Tags, t)
		}
	}
}

func (s *Store) ListNotes(includeDraft bool) ([]Note, error) {
	q := `SELECT id, title, content, tags, is_publish, created_at, updated_at FROM notes`
	if !includeDraft {
		q += ` WHERE is_publish = 1`
	}
	q += ` ORDER BY created_at DESC, id DESC LIMIT 500`
	rows, err := s.DB.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Note{}
	for rows.Next() {
		var n Note
		var pub int
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.TagsRaw, &pub, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		n.IsPublish = pub != 0
		n.parseTags()
		out = append(out, n)
	}
	return out, rows.Err()
}

func (s *Store) GetNote(id int64) (*Note, error) {
	n := &Note{}
	var pub int
	err := s.DB.QueryRow(`SELECT id, title, content, tags, is_publish, created_at, updated_at FROM notes WHERE id = ?`, id).
		Scan(&n.ID, &n.Title, &n.Content, &n.TagsRaw, &pub, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	n.IsPublish = pub != 0
	n.parseTags()
	return n, nil
}

func (s *Store) SaveNote(n *Note, id int64) (int64, error) {
	now := Now()
	pub := 0
	if n.IsPublish {
		pub = 1
	}
	if id > 0 {
		_, err := s.DB.Exec(`UPDATE notes SET title=?, content=?, tags=?, is_publish=?, updated_at=? WHERE id=?`,
			n.Title, n.Content, n.TagsRaw, pub, now, id)
		return id, err
	}
	res, err := s.DB.Exec(`INSERT INTO notes(title, content, tags, is_publish, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		n.Title, n.Content, n.TagsRaw, pub, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) DeleteNote(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM notes WHERE id = ?`, id)
	return err
}

// ---------- projects ----------

type Project struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Link        string `json:"link"`
	SortOrder   int    `json:"sort_order"`
	CoverImage  string `json:"cover_image"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func (s *Store) ListProjects() ([]Project, error) {
	rows, err := s.DB.Query(`SELECT id, name, description, link, sort_order, cover_image, created_at, updated_at FROM projects ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Project{}
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Link, &p.SortOrder, &p.CoverImage, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetProject(id int64) (*Project, error) {
	p := &Project{}
	err := s.DB.QueryRow(`SELECT id, name, description, link, sort_order, cover_image, created_at, updated_at FROM projects WHERE id = ?`, id).
		Scan(&p.ID, &p.Name, &p.Description, &p.Link, &p.SortOrder, &p.CoverImage, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

func (s *Store) SaveProject(p *Project, id int64) (int64, error) {
	now := Now()
	if p.CoverImage == "" {
		p.CoverImage = "subject/default/default.png"
	}
	if id > 0 {
		_, err := s.DB.Exec(`UPDATE projects SET name=?, description=?, link=?, sort_order=?, cover_image=?, updated_at=? WHERE id=?`,
			p.Name, p.Description, p.Link, p.SortOrder, p.CoverImage, now, id)
		return id, err
	}
	res, err := s.DB.Exec(`INSERT INTO projects(name, description, link, sort_order, cover_image, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.Name, p.Description, p.Link, p.SortOrder, p.CoverImage, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) DeleteProject(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM projects WHERE id = ?`, id)
	return err
}

// ---------- carousels ----------

type Carousel struct {
	ID      int64  `json:"id"`
	Number  int    `json:"number"`
	Title   string `json:"title"`
	Content string `json:"content"`
	ImgURL  string `json:"img_url"`
	URL     string `json:"url"`
}

func (s *Store) ListCarousels() ([]Carousel, error) {
	rows, err := s.DB.Query(`SELECT id, number, title, content, img_url, url FROM carousels ORDER BY number ASC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Carousel{}
	for rows.Next() {
		var c Carousel
		if err := rows.Scan(&c.ID, &c.Number, &c.Title, &c.Content, &c.ImgURL, &c.URL); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) GetCarousel(id int64) (*Carousel, error) {
	c := &Carousel{}
	err := s.DB.QueryRow(`SELECT id, number, title, content, img_url, url FROM carousels WHERE id = ?`, id).
		Scan(&c.ID, &c.Number, &c.Title, &c.Content, &c.ImgURL, &c.URL)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return c, err
}

func (s *Store) SaveCarousel(c *Carousel, id int64) (int64, error) {
	if c.Number <= 0 {
		c.Number = 1
	}
	if c.URL == "" {
		c.URL = "#"
	}
	if id > 0 {
		_, err := s.DB.Exec(`UPDATE carousels SET number=?, title=?, content=?, img_url=?, url=? WHERE id=?`,
			c.Number, c.Title, c.Content, c.ImgURL, c.URL, id)
		return id, err
	}
	res, err := s.DB.Exec(`INSERT INTO carousels(number, title, content, img_url, url) VALUES (?, ?, ?, ?, ?)`,
		c.Number, c.Title, c.Content, c.ImgURL, c.URL)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) DeleteCarousel(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM carousels WHERE id = ?`, id)
	return err
}

// ---------- friend links ----------

type FriendLink struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Link          string `json:"link"`
	Logo          string `json:"logo"`
	CreatedAt     string `json:"created_at"`
	IsActive      bool   `json:"is_active"`
	IsShow        bool   `json:"is_show"`
	NotShowReason string `json:"not_show_reason"`
	HomeURL       string `json:"home_url"`
}

func (f *FriendLink) computeHomeURL() {
	u, err := url.Parse(f.Link)
	if err == nil && u.Scheme != "" && u.Host != "" {
		f.HomeURL = u.Scheme + "://" + u.Host
		return
	}
	f.HomeURL = f.Link
}

func scanFriendLink(scan func(dest ...any) error) (FriendLink, error) {
	var f FriendLink
	var active, show int
	err := scan(&f.ID, &f.Name, &f.Description, &f.Link, &f.Logo, &f.CreatedAt, &active, &show, &f.NotShowReason)
	f.IsActive = active != 0
	f.IsShow = show != 0
	f.computeHomeURL()
	return f, err
}

func (s *Store) ListFriendLinksPublic() ([]FriendLink, []FriendLink, error) {
	rows, err := s.DB.Query(`SELECT id, name, description, link, logo, created_at, is_active, is_show, not_show_reason
		FROM friend_links WHERE is_active = 1 ORDER BY created_at ASC, id ASC`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	shown := []FriendLink{}
	hidden := []FriendLink{}
	for rows.Next() {
		f, err := scanFriendLink(rows.Scan)
		if err != nil {
			return nil, nil, err
		}
		if f.IsShow {
			shown = append(shown, f)
		} else {
			hidden = append(hidden, f)
		}
	}
	return shown, hidden, rows.Err()
}

func (s *Store) ListFriendLinksAdmin() ([]FriendLink, error) {
	rows, err := s.DB.Query(`SELECT id, name, description, link, logo, created_at, is_active, is_show, not_show_reason
		FROM friend_links ORDER BY created_at ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FriendLink{}
	for rows.Next() {
		f, err := scanFriendLink(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Store) GetFriendLink(id int64) (*FriendLink, error) {
	row := s.DB.QueryRow(`SELECT id, name, description, link, logo, created_at, is_active, is_show, not_show_reason FROM friend_links WHERE id = ?`, id)
	f, err := scanFriendLink(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &f, err
}

func (s *Store) SaveFriendLink(f *FriendLink, id int64) (int64, error) {
	if f.Logo == "" {
		f.Logo = "friend/default/default.png"
	}
	active, show := 0, 0
	if f.IsActive {
		active = 1
	}
	if f.IsShow {
		show = 1
	}
	if id > 0 {
		_, err := s.DB.Exec(`UPDATE friend_links SET name=?, description=?, link=?, logo=?, is_active=?, is_show=?, not_show_reason=? WHERE id=?`,
			f.Name, f.Description, f.Link, f.Logo, active, show, f.NotShowReason, id)
		return id, err
	}
	res, err := s.DB.Exec(`INSERT INTO friend_links(name, description, link, logo, created_at, is_active, is_show, not_show_reason) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		f.Name, f.Description, f.Link, f.Logo, Now(), active, show, f.NotShowReason)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) DeleteFriendLink(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM friend_links WHERE id = ?`, id)
	return err
}

// CreateFriendApplication inserts a pending friend link (is_active=0).
func (s *Store) ApplyFriendLink(name, description, link string) (int64, error) {
	res, err := s.DB.Exec(`INSERT INTO friend_links(name, description, link, logo, created_at, is_active, is_show, not_show_reason)
		VALUES (?, ?, ?, 'friend/default/default.png', ?, 0, 1, '')`, name, description, link, Now())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ---------- menu links ----------

type MenuLink struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Icon      string `json:"icon"`
	Link      string `json:"link"`
	Title     string `json:"title"`
	Active    bool   `json:"active"`
	SortOrder int    `json:"sort_order"`
}

func (s *Store) ListMenuLinks(onlyActive bool) ([]MenuLink, error) {
	q := `SELECT id, name, icon, link, title, active, sort_order FROM menu_links`
	if onlyActive {
		q += ` WHERE active = 1`
	}
	q += ` ORDER BY sort_order ASC, id ASC`
	rows, err := s.DB.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MenuLink{}
	for rows.Next() {
		var m MenuLink
		var active int
		if err := rows.Scan(&m.ID, &m.Name, &m.Icon, &m.Link, &m.Title, &active, &m.SortOrder); err != nil {
			return nil, err
		}
		m.Active = active != 0
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) GetMenuLink(id int64) (*MenuLink, error) {
	m := &MenuLink{}
	var active int
	err := s.DB.QueryRow(`SELECT id, name, icon, link, title, active, sort_order FROM menu_links WHERE id = ?`, id).
		Scan(&m.ID, &m.Name, &m.Icon, &m.Link, &m.Title, &active, &m.SortOrder)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	m.Active = active != 0
	return m, err
}

func (s *Store) SaveMenuLink(m *MenuLink, id int64) (int64, error) {
	active := 0
	if m.Active {
		active = 1
	}
	if id > 0 {
		_, err := s.DB.Exec(`UPDATE menu_links SET name=?, icon=?, link=?, title=?, active=?, sort_order=? WHERE id=?`,
			m.Name, m.Icon, m.Link, m.Title, active, m.SortOrder, id)
		return id, err
	}
	res, err := s.DB.Exec(`INSERT INTO menu_links(name, icon, link, title, active, sort_order) VALUES (?, ?, ?, ?, ?, ?)`,
		m.Name, m.Icon, m.Link, m.Title, active, m.SortOrder)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) DeleteMenuLink(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM menu_links WHERE id = ?`, id)
	return err
}
