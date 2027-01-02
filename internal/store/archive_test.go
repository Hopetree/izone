package store

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/Hopetree/izone/internal/database"
)

func TestArchiveYearBundles(t *testing.T) {
	if got := archiveYearBundles(nil, 50); got != nil {
		t.Fatalf("empty years = %v, want nil", got)
	}
	// Keep adding years until the page reaches pageSize; a trailing
	// underfilled group merges into the previous page.
	got := archiveYearBundles([]archiveYearCount{
		{Year: "2026", Count: 30},
		{Year: "2025", Count: 20},
		{Year: "2024", Count: 1},
	}, 50)
	want := [][]string{{"2026", "2025", "2024"}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("bundles = %v, want %v", got, want)
	}

	// A single small year must merge with the next year instead of being
	// left alone as an underfilled page; a year > pageSize stands alone.
	got = archiveYearBundles([]archiveYearCount{
		{Year: "2027", Count: 1},
		{Year: "2026", Count: 74},
		{Year: "2025", Count: 28},
		{Year: "2024", Count: 56},
		{Year: "2023", Count: 37},
		{Year: "2022", Count: 2},
		{Year: "2021", Count: 6},
		{Year: "2020", Count: 9},
		{Year: "2019", Count: 24},
		{Year: "2018", Count: 17},
	}, 50)
	want = [][]string{
		{"2027", "2026"},
		{"2025", "2024"},
		{"2023", "2022", "2021", "2020", "2019", "2018"},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("bundles = %v, want %v", got, want)
	}

	got = archiveYearBundles([]archiveYearCount{
		{Year: "2026", Count: 74},
		{Year: "2025", Count: 28},
		{Year: "2024", Count: 56},
	}, 50)
	want = [][]string{{"2026"}, {"2025", "2024"}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("oversized year bundles = %v, want %v", got, want)
	}
}

func TestListArchiveArticlesYearGroupedPages(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "archive.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	st := New(db)

	if _, err := db.Exec(`INSERT INTO categories(name, slug, description, created_at, updated_at)
		VALUES ('归档测试', 'archive-test', '', '2026-01-01 00:00:00', '2026-01-01 00:00:00')`); err != nil {
		t.Fatalf("seed category: %v", err)
	}
	var categoryID int64
	if err := db.QueryRow(`SELECT id FROM categories WHERE slug = 'archive-test'`).Scan(&categoryID); err != nil {
		t.Fatalf("query category: %v", err)
	}
	counts := []struct {
		year  string
		count int
	}{
		{"2026", 7},
		{"2025", 6},
		{"2024", 2},
		{"2023", 4},
		{"2022", 1},
		{"2021", 5},
	}
	seq := 0
	for _, item := range counts {
		for i := 0; i < item.count; i++ {
			seq++
			slug := fmt.Sprintf("archive-%02d", seq)
			created := fmt.Sprintf("%s-%02d-%02d 10:00:00", item.year, (i%12)+1, (i%28)+1)
			if _, err := db.Exec(`INSERT INTO articles(title, summary, body, created_at, updated_at, slug, is_publish, category_id)
				VALUES (?, '', '正文', ?, ?, ?, 1, ?)`, fmt.Sprintf("%s-%d", item.year, i), created, created, slug, categoryID); err != nil {
				t.Fatalf("seed article: %v", err)
			}
		}
	}

	// Another draft must not affect archive counts or pages.
	if _, err := db.Exec(`INSERT INTO articles(title, summary, body, created_at, updated_at, slug, is_publish, category_id)
		VALUES ('草稿', '', '正文', '2026-12-31 10:00:00', '2026-12-31 10:00:00', 'archive-draft', 0, ?)`, categoryID); err != nil {
		t.Fatalf("seed draft: %v", err)
	}

	// page_size 5 with counts 7,6,2,4,1,5 => [2026], [2025], [2024,2023], [2022,2021]
	wantCounts := []int{7, 6, 6, 6}
	wantYears := [][]string{{"2026"}, {"2025"}, {"2024", "2023"}, {"2022", "2021"}}
	seen := map[int64]bool{}
	for i, wantCount := range wantCounts {
		page := i + 1
		res, err := st.ListArchiveArticles(page, 5)
		if err != nil {
			t.Fatalf("page %d: %v", page, err)
		}
		if res.Total != 25 || res.Pages != 4 || res.Page != page || res.PageSize != 5 {
			t.Fatalf("page %d meta = total %d pages %d page %d size %d", page, res.Total, res.Pages, res.Page, res.PageSize)
		}
		if len(res.Items) != wantCount {
			t.Fatalf("page %d items = %d, want %d (years must not split)", page, len(res.Items), wantCount)
		}
		yearSet := map[string]int{}
		for _, item := range res.Items {
			if seen[item.ID] {
				t.Fatalf("article %d duplicated across archive pages", item.ID)
			}
			seen[item.ID] = true
			year := item.CreatedAt[:4]
			yearSet[year]++
		}
		if len(yearSet) != len(wantYears[i]) {
			t.Fatalf("page %d years = %v, want %v", page, yearSet, wantYears[i])
		}
		for _, year := range wantYears[i] {
			want := 0
			for _, c := range counts {
				if c.year == year {
					want = c.count
				}
			}
			if yearSet[year] != want {
				t.Fatalf("page %d year %s articles = %d, want full year %d", page, year, yearSet[year], want)
			}
		}
	}
	if len(seen) != 25 {
		t.Fatalf("archive pages union = %d articles, want 25", len(seen))
	}

	outOfRange, err := st.ListArchiveArticles(99, 5)
	if err != nil {
		t.Fatalf("out-of-range page: %v", err)
	}
	if len(outOfRange.Items) != 0 || outOfRange.Items == nil || outOfRange.Pages != 4 || outOfRange.Total != 25 {
		t.Fatalf("out-of-range page = %+v", outOfRange)
	}
}
