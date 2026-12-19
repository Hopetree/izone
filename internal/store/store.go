package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var shanghai = loadLocation()

func loadLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("CST", 8*3600)
	}
	return loc
}

func Now() string {
	return time.Now().In(shanghai).Format("2006-01-02 15:04:05")
}

func NowDateTime() time.Time {
	return time.Now().In(shanghai)
}

func nowUnix() int64 {
	return time.Now().Unix()
}

type Store struct {
	DB *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{DB: db}
}

type User struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	IsSuperuser  bool   `json:"is_superuser"`
	CreatedAt    string `json:"created_at"`
}

// EnsureAdmin creates the single administrator account if no users exist.
// Returns true when a new account was created.
func (s *Store) EnsureAdmin(username, password string) (bool, error) {
	var count int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return false, err
	}
	if count > 0 {
		return false, nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return false, err
	}
	_, err = s.DB.Exec(`INSERT INTO users(username, password_hash, is_superuser, created_at) VALUES (?, ?, 1, ?)`,
		username, string(hash), Now())
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) GetUserByUsername(username string) (*User, error) {
	u := &User{}
	var super int
	err := s.DB.QueryRow(`SELECT id, username, password_hash, is_superuser, created_at FROM users WHERE username = ?`, username).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &super, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.IsSuperuser = super != 0
	return u, nil
}

func (s *Store) GetUserByID(id int64) (*User, error) {
	u := &User{}
	var super int
	err := s.DB.QueryRow(`SELECT id, username, password_hash, is_superuser, created_at FROM users WHERE id = ?`, id).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &super, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.IsSuperuser = super != 0
	return u, nil
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// UpdateUserPassword replaces the stored bcrypt hash for a user.
func (s *Store) UpdateUserPassword(id int64, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	res, err := s.DB.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, string(hash), id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return errors.New("用户不存在")
	}
	return nil
}

func (s *Store) SiteConfig() (map[string]any, error) {
	var raw string
	err := s.DB.QueryRow(`SELECT config_data FROM site_config WHERE id = 1`).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}
	data := map[string]any{}
	if strings.TrimSpace(raw) != "" {
		if err := json.Unmarshal([]byte(raw), &data); err != nil {
			return map[string]any{}, nil
		}
	}
	return data, nil
}

func (s *Store) SaveSiteConfig(data map[string]any) error {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(`INSERT INTO site_config(id, config_data) VALUES (1, ?)
		ON CONFLICT(id) DO UPDATE SET config_data = excluded.config_data`, string(b))
	return err
}

type SiteStats struct {
	Article int `json:"article"`
	Subject int `json:"subject"`
	Tag     int `json:"tag"`
	Note    int `json:"note"`
}

func (s *Store) SiteStats() (SiteStats, error) {
	var st SiteStats
	row := s.DB.QueryRow(`SELECT
		(SELECT COUNT(*) FROM articles WHERE is_publish = 1),
		(SELECT COUNT(*) FROM subjects),
		(SELECT COUNT(*) FROM tags),
		(SELECT COUNT(*) FROM notes WHERE is_publish = 1)`)
	err := row.Scan(&st.Article, &st.Subject, &st.Tag, &st.Note)
	return st, err
}

func (s *Store) AboutBlog() (string, string, error) {
	var body, updated string
	err := s.DB.QueryRow(`SELECT body, updated_at FROM about_blog ORDER BY id LIMIT 1`).Scan(&body, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", nil
	}
	return body, updated, err
}

func (s *Store) SaveAboutBlog(body string) error {
	now := Now()
	var id int64
	err := s.DB.QueryRow(`SELECT id FROM about_blog ORDER BY id LIMIT 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = s.DB.Exec(`INSERT INTO about_blog(body, created_at, updated_at) VALUES (?, ?, ?)`, body, now, now)
		return err
	}
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(`UPDATE about_blog SET body = ?, updated_at = ? WHERE id = ?`, body, now, id)
	return err
}

// tx helpers
func (s *Store) withTx(fn func(tx *sql.Tx) error) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func int64sToArgs(ids []int64) []any {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return args
}
