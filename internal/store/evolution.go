package store

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	EvolutionTitleLimit       = 10.0
	EvolutionDescriptionLimit = 80.0
	EvolutionEventTitleLimit  = 20.0
	EvolutionArtifactMaxBytes = 5 << 20
)

var evolutionSlugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,119}$`)

type EvolutionWork struct {
	ID               int64  `json:"id"`
	Slug             string `json:"slug"`
	Title            string `json:"title"`
	WorkDate         string `json:"work_date"`
	Platform         string `json:"platform"`
	Model            string `json:"model"`
	Description      string `json:"description"`
	EventTitle       string `json:"event_title"`
	EventDate        string `json:"event_date"`
	CoverImage       string `json:"cover_image"`
	ArtifactFilename string `json:"artifact_filename"`
	ArtifactHTML     string `json:"artifact_html,omitempty"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}

// TextUnits measures mixed Chinese/English text where each CJK/full-width
// character counts as 1 and each ASCII character counts as 0.5. That matches
// the product rule: English letters count as half a Chinese character.
func TextUnits(s string) float64 {
	units := 0.0
	for _, r := range s {
		if r <= 127 {
			units += 0.5
		} else {
			units += 1
		}
	}
	return units
}

func slugFromArtifactFilename(filename string) string {
	base := strings.TrimSpace(filepath.Base(strings.TrimSpace(filename)))
	if base == "" || base == "." {
		return ""
	}
	ext := filepath.Ext(base)
	base = strings.TrimSuffix(base, ext)
	return strings.ToLower(strings.TrimSpace(base))
}

func NormalizeEvolutionWork(w *EvolutionWork) {
	w.Slug = strings.ToLower(strings.TrimSpace(w.Slug))
	w.Title = strings.TrimSpace(w.Title)
	w.WorkDate = strings.TrimSpace(w.WorkDate)
	w.Platform = strings.TrimSpace(w.Platform)
	w.Model = strings.TrimSpace(w.Model)
	w.Description = strings.TrimSpace(w.Description)
	w.EventTitle = strings.TrimSpace(w.EventTitle)
	w.EventDate = strings.TrimSpace(w.EventDate)
	w.CoverImage = strings.TrimSpace(w.CoverImage)
	w.ArtifactFilename = strings.TrimSpace(w.ArtifactFilename)
	if w.Slug == "" {
		w.Slug = slugFromArtifactFilename(w.ArtifactFilename)
	}
}

func validDateString(s string) bool {
	if len(s) != 10 {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func ValidateEvolutionWork(w *EvolutionWork) error {
	if w.Slug == "" {
		return errors.New("访问 slug 不能为空（可留空自动使用作品原文件名去掉扩展名）")
	}
	if !evolutionSlugPattern.MatchString(w.Slug) {
		return errors.New("访问 slug 仅支持小写字母、数字、点、横线和下划线，且需以字母或数字开头，最长 120 字符")
	}
	if w.Title == "" {
		return errors.New("作品标题不能为空")
	}
	if TextUnits(w.Title) > EvolutionTitleLimit+1e-9 {
		return fmt.Errorf("作品标题不能超过 %.0f 个中文长度（英文字母按 0.5 计）", EvolutionTitleLimit)
	}
	if w.WorkDate == "" || !validDateString(w.WorkDate) {
		return errors.New("作品日期格式应为 YYYY-MM-DD")
	}
	if w.Platform == "" {
		return errors.New("输出平台不能为空")
	}
	if w.Model == "" {
		return errors.New("输出模型不能为空")
	}
	if w.Description == "" {
		return errors.New("创作背景不能为空")
	}
	if TextUnits(w.Description) > EvolutionDescriptionLimit+1e-9 {
		return fmt.Errorf("创作背景不能超过 %.0f 个中文长度（英文字母按 0.5 计）", EvolutionDescriptionLimit)
	}
	if w.EventTitle != "" || w.EventDate != "" {
		if w.EventTitle == "" {
			return errors.New("请填写事件标题")
		}
		if TextUnits(w.EventTitle) > EvolutionEventTitleLimit+1e-9 {
			return fmt.Errorf("事件标题不能超过 %.0f 个中文长度（英文字母按 0.5 计）", EvolutionEventTitleLimit)
		}
		if w.EventDate == "" || !validDateString(w.EventDate) {
			return errors.New("事件日期格式应为 YYYY-MM-DD")
		}
	}
	if w.CoverImage == "" {
		return errors.New("请上传作品封面图")
	}
	if w.ArtifactFilename == "" {
		w.ArtifactFilename = "work.html"
	}
	if len(w.ArtifactHTML) == 0 {
		return errors.New("请上传作品 HTML 文件")
	}
	if len(w.ArtifactHTML) > EvolutionArtifactMaxBytes {
		return errors.New("作品 HTML 文件不能超过 5MB")
	}
	return nil
}

const evolutionWorkSelect = `SELECT id, slug, title, work_date, platform, model, description, event_title, event_date, cover_image, artifact_filename, created_at, updated_at FROM evolution_works`

func scanEvolutionWork(scan func(dest ...any) error) (EvolutionWork, error) {
	var w EvolutionWork
	err := scan(&w.ID, &w.Slug, &w.Title, &w.WorkDate, &w.Platform, &w.Model, &w.Description, &w.EventTitle, &w.EventDate, &w.CoverImage, &w.ArtifactFilename, &w.CreatedAt, &w.UpdatedAt)
	return w, err
}

func (s *Store) ListEvolutionWorks() ([]EvolutionWork, error) {
	rows, err := s.DB.Query(evolutionWorkSelect + ` ORDER BY work_date DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []EvolutionWork{}
	for rows.Next() {
		w, err := scanEvolutionWork(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func (s *Store) GetEvolutionWork(id int64) (*EvolutionWork, error) {
	row := s.DB.QueryRow(evolutionWorkSelect+` WHERE id = ?`, id)
	w, err := scanEvolutionWork(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func (s *Store) GetEvolutionWorkBySlug(slug string) (*EvolutionWork, error) {
	row := s.DB.QueryRow(evolutionWorkSelect+` WHERE slug = ?`, strings.ToLower(strings.TrimSpace(slug)))
	w, err := scanEvolutionWork(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func (s *Store) evolutionSlugTaken(slug string, excludeID int64) (bool, error) {
	var n int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM evolution_works WHERE slug = ? AND id <> ?`, slug, excludeID).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

func (s *Store) GetEvolutionWorkArtifact(id int64) (filename, html string, err error) {
	err = s.DB.QueryRow(`SELECT artifact_filename, artifact_html FROM evolution_works WHERE id = ?`, id).Scan(&filename, &html)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", nil
	}
	return filename, html, err
}

func (s *Store) CreateEvolutionWork(w *EvolutionWork) (int64, error) {
	NormalizeEvolutionWork(w)
	if err := ValidateEvolutionWork(w); err != nil {
		return 0, err
	}
	if taken, err := s.evolutionSlugTaken(w.Slug, 0); err != nil {
		return 0, err
	} else if taken {
		return 0, errors.New("访问 slug 已存在，请更换")
	}
	now := Now()
	res, err := s.DB.Exec(`INSERT INTO evolution_works(slug, title, work_date, platform, model, description, event_title, event_date, cover_image, artifact_filename, artifact_html, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		w.Slug, w.Title, w.WorkDate, w.Platform, w.Model, w.Description, w.EventTitle, w.EventDate, w.CoverImage, w.ArtifactFilename, w.ArtifactHTML, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateEvolutionWork(w *EvolutionWork, id int64) error {
	NormalizeEvolutionWork(w)
	if err := ValidateEvolutionWork(w); err != nil {
		return err
	}
	if taken, err := s.evolutionSlugTaken(w.Slug, id); err != nil {
		return err
	} else if taken {
		return errors.New("访问 slug 已存在，请更换")
	}
	res, err := s.DB.Exec(`UPDATE evolution_works SET slug=?, title=?, work_date=?, platform=?, model=?, description=?, event_title=?, event_date=?, cover_image=?, artifact_filename=?, artifact_html=?, updated_at=? WHERE id=?`,
		w.Slug, w.Title, w.WorkDate, w.Platform, w.Model, w.Description, w.EventTitle, w.EventDate, w.CoverImage, w.ArtifactFilename, w.ArtifactHTML, Now(), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) DeleteEvolutionWork(id int64) (bool, error) {
	res, err := s.DB.Exec(`DELETE FROM evolution_works WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
