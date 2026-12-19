package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/Hopetree/izone/internal/store"
)

func seedHeroArticle(t *testing.T, st *store.Store, catID int64, slug, title string, isTop, isPublish bool, createdAt string, views int) int64 {
	t.Helper()
	id, err := st.SaveArticle(&store.AdminArticle{
		Title: title, Summary: "摘要", Body: "正文", Slug: slug,
		CategoryID: catID, IsTop: isTop, IsPublish: isPublish,
	}, 0)
	if err != nil {
		t.Fatalf("save article %s: %v", slug, err)
	}
	if _, err := st.DB.Exec(`UPDATE articles SET created_at = ?, updated_at = ?, views = ? WHERE id = ?`, createdAt, createdAt, views, id); err != nil {
		t.Fatalf("update article %s timestamps: %v", slug, err)
	}
	return id
}

func seedYesterdayArticleViews(t *testing.T, st *store.Store, articleID int64, views int) {
	t.Helper()
	date := store.NowDateTime().AddDate(0, 0, -1).Format("2006-01-02")
	if _, err := st.DB.Exec(`INSERT INTO article_daily_views(date, article_id, views) VALUES (?, ?, ?)
		ON CONFLICT(date, article_id) DO UPDATE SET views = excluded.views`, date, articleID, views); err != nil {
		t.Fatalf("seed yesterday views: %v", err)
	}
}

func fetchHero(t *testing.T, h http.Handler, sort string) (store.PageResult[store.ArticleCard], []int64) {
	t.Helper()
	rec := doRequest(h, http.MethodGet, "/api/v1/articles?hero=1&sort="+sort, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("hero status = %d body=%s", rec.Code, rec.Body.String())
	}
	var res store.PageResult[store.ArticleCard]
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode hero: %v", err)
	}
	ids := make([]int64, 0, len(res.Items))
	for _, item := range res.Items {
		ids = append(ids, item.ID)
	}
	return res, ids
}

func TestHomeHeroPriorityAndListExclusion(t *testing.T) {
	st, _, h := setupTestServer(t)
	catID, err := st.SaveCategory(&store.Category{Name: "测试分类", Slug: "hero-test-cat"}, 0)
	if err != nil {
		t.Fatalf("save category: %v", err)
	}
	p1 := seedHeroArticle(t, st, catID, "pinned-old", "置顶旧文", true, true, "2026-12-01 10:00:00", 10)
	p2 := seedHeroArticle(t, st, catID, "pinned-new", "置顶新文", true, true, "2026-12-02 10:00:00", 10)
	y1 := seedHeroArticle(t, st, catID, "yesterday-top", "昨日第一", false, true, "2026-12-03 10:00:00", 20)
	y2 := seedHeroArticle(t, st, catID, "yesterday-second", "昨日第二", false, true, "2026-12-04 10:00:00", 500)
	y3 := seedHeroArticle(t, st, catID, "yesterday-third", "昨日第三", false, true, "2026-12-05 10:00:00", 30)
	fresh := seedHeroArticle(t, st, catID, "fresh-latest", "最新文章", false, true, "2026-12-10 10:00:00", 5)
	older := seedHeroArticle(t, st, catID, "older-latest", "次新文章", false, true, "2026-12-09 10:00:00", 5)
	seedHeroArticle(t, st, catID, "draft-pinned", "草稿置顶", true, false, "2026-12-11 10:00:00", 1000)
	seedYesterdayArticleViews(t, st, y1, 100)
	seedYesterdayArticleViews(t, st, y2, 80)
	seedYesterdayArticleViews(t, st, y3, 60)

	// Priority: pinned (new -> old) -> yesterday leaderboard -> fallback.
	res, heroIDs := fetchHero(t, h, "top")
	if len(res.Items) != 3 || res.Total != 3 || res.PageSize != 3 || res.Pages != 1 {
		t.Fatalf("hero meta = %+v, want 3 items/pages=1", res)
	}
	wantHero := []int64{p2, p1, y1}
	for i, want := range wantHero {
		if heroIDs[i] != want {
			t.Fatalf("hero order = %v, want %v", heroIDs, wantHero)
		}
	}
	if !res.Items[0].IsTop || !res.Items[1].IsTop || res.Items[2].IsTop {
		t.Fatalf("hero is_top flags = %v/%v/%v", res.Items[0].IsTop, res.Items[1].IsTop, res.Items[2].IsTop)
	}

	// Excluding hero IDs removes them before pagination; no duplicates across pages.
	path := fmt.Sprintf("/api/v1/articles?page=1&page_size=3&sort=top&exclude_ids=%d,%d,%d", p2, p1, y1)
	rec := doRequest(h, http.MethodGet, path, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d body=%s", rec.Code, rec.Body.String())
	}
	var page1 store.PageResult[store.ArticleCard]
	if err := json.Unmarshal(rec.Body.Bytes(), &page1); err != nil {
		t.Fatalf("decode page1: %v", err)
	}
	if page1.Total != 4 || page1.Pages != 2 || len(page1.Items) != 3 {
		t.Fatalf("page1 meta = total %d pages %d items %d, want 4/2/3", page1.Total, page1.Pages, len(page1.Items))
	}
	if page1.Items[0].ID != fresh || page1.Items[1].ID != older || page1.Items[2].ID != y3 {
		t.Fatalf("page1 order = %+v, want fresh, older, y3", page1.Items)
	}
	rec = doRequest(h, http.MethodGet, fmt.Sprintf("/api/v1/articles?page=2&page_size=3&sort=top&exclude_ids=%d,%d,%d", p2, p1, y1), "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("page2 status = %d body=%s", rec.Code, rec.Body.String())
	}
	var page2 store.PageResult[store.ArticleCard]
	if err := json.Unmarshal(rec.Body.Bytes(), &page2); err != nil {
		t.Fatalf("decode page2: %v", err)
	}
	if len(page2.Items) != 1 || page2.Items[0].ID != y2 {
		t.Fatalf("page2 items = %+v, want only y2", page2.Items)
	}
	seen := map[int64]bool{}
	for _, item := range append(page1.Items, page2.Items...) {
		if seen[item.ID] {
			t.Fatalf("duplicate list article %d", item.ID)
		}
		seen[item.ID] = true
		for _, hid := range heroIDs {
			if item.ID == hid {
				t.Fatalf("hero article %d leaked into list", hid)
			}
		}
	}

	// Invalid exclude_ids should be rejected.
	if rec := doRequest(h, http.MethodGet, "/api/v1/articles?exclude_ids=bad", "", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid exclude_ids status = %d, want 400", rec.Code)
	}
}

func TestHomeHeroAlwaysFillsThreeAndSupportsMultiplePinned(t *testing.T) {
	st, _, h := setupTestServer(t)
	catID, err := st.SaveCategory(&store.Category{Name: "测试分类2", Slug: "hero-test-cat2"}, 0)
	if err != nil {
		t.Fatalf("save category: %v", err)
	}
	p1 := seedHeroArticle(t, st, catID, "pin-1", "置顶1", true, true, "2026-12-01 10:00:00", 1)
	p2 := seedHeroArticle(t, st, catID, "pin-2", "置顶2", true, true, "2026-12-02 10:00:00", 1)
	p3 := seedHeroArticle(t, st, catID, "pin-3", "置顶3", true, true, "2026-12-03 10:00:00", 1)
	p4 := seedHeroArticle(t, st, catID, "pin-4", "置顶4", true, true, "2026-12-04 10:00:00", 1)
	normal := seedHeroArticle(t, st, catID, "normal", "普通文章", false, true, "2026-12-05 10:00:00", 1)
	unused := seedHeroArticle(t, st, catID, "yesterday-second", "昨日第二", false, true, "2026-12-06 10:00:00", 1)
	_ = normal
	seedYesterdayArticleViews(t, st, unused, 50)

	res, ids := fetchHero(t, h, "top")
	if len(res.Items) != 3 {
		t.Fatalf("hero len = %d, want 3", len(res.Items))
	}
	want := []int64{p4, p3, p2}
	for i, id := range want {
		if ids[i] != id {
			t.Fatalf("hero ids = %v, want %v (pinned newest first, limit 3)", ids, want)
		}
		if !res.Items[i].IsTop {
			t.Fatalf("hero item %d should be pinned", ids[i])
		}
	}
	// The 4th pinned article falls into the list with is_top preserved for badge rendering.
	rec := doRequest(h, http.MethodGet, fmt.Sprintf("/api/v1/articles?page=1&page_size=10&sort=top&exclude_ids=%d,%d,%d", p4, p3, p2), "", "")
	var list store.PageResult[store.ArticleCard]
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list.Items) == 0 || list.Items[0].ID != p1 || !list.Items[0].IsTop {
		t.Fatalf("first remaining item = %+v, want pinned p1 with is_top=true", list.Items)
	}
}

func TestHomeHeroFallbackFillsWithCurrentRule(t *testing.T) {
	st, _, h := setupTestServer(t)
	catID, err := st.SaveCategory(&store.Category{Name: "测试分类3", Slug: "hero-test-cat3"}, 0)
	if err != nil {
		t.Fatalf("save category: %v", err)
	}
	pinned := seedHeroArticle(t, st, catID, "fallback-pin", "置顶", true, true, "2026-12-01 10:00:00", 1)
	ytop := seedHeroArticle(t, st, catID, "fallback-y", "昨日榜首", false, true, "2026-12-02 10:00:00", 1)
	latest := seedHeroArticle(t, st, catID, "fallback-latest", "最新", false, true, "2026-12-05 10:00:00", 1)
	second := seedHeroArticle(t, st, catID, "fallback-second", "次新", false, true, "2026-12-04 10:00:00", 1)
	seedYesterdayArticleViews(t, st, ytop, 99)
	_ = second

	res, ids := fetchHero(t, h, "top")
	if len(res.Items) != 3 {
		t.Fatalf("hero len = %d, want 3", len(res.Items))
	}
	want := []int64{pinned, ytop, latest}
	for i, id := range want {
		if ids[i] != id {
			t.Fatalf("hero ids = %v, want %v", ids, want)
		}
	}
}
