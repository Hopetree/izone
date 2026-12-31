package store_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Hopetree/izone/internal/database"
	"github.com/Hopetree/izone/internal/store"
)

func TestRecordAnalyticsBatchAndOverview(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	st := store.New(db)

	catID, err := st.SaveCategory(&store.Category{Name: "测试分类", Slug: "test-cat"}, 0)
	if err != nil {
		t.Fatalf("save category: %v", err)
	}
	artID, err := st.SaveArticle(&store.AdminArticle{
		Title: "测试文章", Body: "正文", Slug: "test-article", CategoryID: catID, IsPublish: true,
	}, 0)
	if err != nil {
		t.Fatalf("save article: %v", err)
	}

	now := store.NowDateTime()
	yesterday := now.AddDate(0, 0, -1)
	events := []store.AnalyticsEvent{
		{Kind: "article", ArticleID: artID, VisitorID: "visitor-a", At: yesterday},
		{Kind: "page", Page: "home", VisitorID: "visitor-a", At: yesterday},
		{Kind: "article", ArticleID: artID, VisitorID: "visitor-a", At: now},
		{Kind: "page", Page: "home", VisitorID: "visitor-b", At: now},
	}
	if err := st.RecordAnalyticsBatch(events); err != nil {
		t.Fatalf("record batch: %v", err)
	}

	var totalViews int
	if err := db.QueryRow(`SELECT views FROM articles WHERE id = ?`, artID).Scan(&totalViews); err != nil {
		t.Fatalf("query views: %v", err)
	}
	if totalViews != 2 {
		t.Fatalf("article views = %d, want 2", totalViews)
	}

	overview, err := st.StatsOverview(7)
	if err != nil {
		t.Fatalf("stats overview: %v", err)
	}
	if overview.Today.PV != 2 || overview.Today.ArticleViews != 1 || overview.Today.PageViews != 1 {
		t.Fatalf("today = %+v, want PV=2 article=1 page=1", overview.Today)
	}
	if overview.Today.UV != 2 {
		t.Fatalf("today UV = %d, want 2", overview.Today.UV)
	}
	if overview.Yesterday.PV != 2 || overview.Yesterday.UV != 1 {
		t.Fatalf("yesterday = %+v, want PV=2 UV=1", overview.Yesterday)
	}
	if overview.Range.UV != 2 {
		t.Fatalf("range UV = %d, want 2 distinct visitors across days", overview.Range.UV)
	}
	var hourlyToday, hourlyYesterday int
	for _, v := range overview.HourlyToday {
		hourlyToday += v
	}
	for _, v := range overview.HourlyYesterday {
		hourlyYesterday += v
	}
	if hourlyToday != 2 || hourlyYesterday != 2 {
		t.Fatalf("hourly today=%d yesterday=%d, want 2/2", hourlyToday, hourlyYesterday)
	}
	var pageViews int
	if err := db.QueryRow(`SELECT views FROM page_daily_views WHERE date = ? AND page = 'home'`, now.Format("2006-01-02")).Scan(&pageViews); err != nil {
		t.Fatalf("query page views: %v", err)
	}
	if pageViews != 1 {
		t.Fatalf("home page views today = %d, want 1", pageViews)
	}

	// Ensure a bad event does not poison the rest of the batch.
	if err := st.RecordAnalyticsBatch([]store.AnalyticsEvent{
		{Kind: "unknown", At: time.Now()},
		{Kind: "article", ArticleID: 0, At: time.Now()},
		{Kind: "page", Page: "", At: time.Now()},
	}); err != nil {
		t.Fatalf("invalid events should be ignored: %v", err)
	}
}

func TestRecordAnalyticsBatchSkipsMissingArticleAndFutureRows(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	st := store.New(db)
	now := store.NowDateTime()
	future := now.AddDate(0, 0, 2)

	// An event for a missing article must not abort the rest of the batch.
	events := []store.AnalyticsEvent{
		{Kind: "article", ArticleID: 999999, VisitorID: "visitor-stale", At: now},
		{Kind: "page", Page: "home", VisitorID: "visitor-ok", At: now},
		{Kind: "page", Page: "archive", VisitorID: "visitor-future", At: future},
	}
	if err := st.RecordAnalyticsBatch(events); err != nil {
		t.Fatalf("record batch with missing article should succeed: %v", err)
	}
	overview, err := st.StatsOverview(7)
	if err != nil {
		t.Fatalf("stats overview: %v", err)
	}
	if overview.Today.PV != 1 || overview.Today.PageViews != 1 || overview.Today.UV != 1 {
		t.Fatalf("today = %+v, want only valid page event", overview.Today)
	}
	for _, p := range overview.Pages {
		if p.Page == "archive" {
			t.Fatalf("future page row should not appear in selected range: %+v", overview.Pages)
		}
	}
}

func TestStatsOverviewWeekCompareMondayStart(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	st := store.New(db)

	now := store.NowDateTime()
	offset := (int(now.Weekday()) + 6) % 7 // Monday=0
	monday := now.AddDate(0, 0, -offset)
	previousMonday := monday.AddDate(0, 0, -7)
	dateFmt := "2006-01-02"

	previousTotal := 0
	for i := 0; i < 7; i++ {
		date := previousMonday.AddDate(0, 0, i).Format(dateFmt)
		views := (i + 1) * 10
		previousTotal += views
		if _, err := db.Exec(`INSERT INTO page_daily_views(date, page, views) VALUES (?, 'home', ?)`, date, views); err != nil {
			t.Fatalf("seed previous week page views: %v", err)
		}
	}
	if _, err := db.Exec(`INSERT INTO daily_visitors(date, visitor_id) VALUES (?, 'prev-a'), (?, 'prev-a'), (?, 'prev-b')`,
		previousMonday.Format(dateFmt), previousMonday.AddDate(0, 0, 1).Format(dateFmt), previousMonday.AddDate(0, 0, 4).Format(dateFmt)); err != nil {
		t.Fatalf("seed previous week visitors: %v", err)
	}

	currentTotal := 0
	for i := 0; i <= offset; i++ {
		date := monday.AddDate(0, 0, i).Format(dateFmt)
		views := (i + 1) * 20
		currentTotal += views
		if _, err := db.Exec(`INSERT INTO page_daily_views(date, page, views) VALUES (?, 'home', ?)`, date, views); err != nil {
			t.Fatalf("seed current week page views: %v", err)
		}
	}
	if _, err := db.Exec(`INSERT INTO daily_visitors(date, visitor_id) VALUES (?, 'cur-a')`, monday.Format(dateFmt)); err != nil {
		t.Fatalf("seed current week visitors: %v", err)
	}
	if offset >= 1 {
		if _, err := db.Exec(`INSERT INTO daily_visitors(date, visitor_id) VALUES (?, 'cur-a')`, monday.AddDate(0, 0, 1).Format(dateFmt)); err != nil {
			t.Fatalf("seed current week visitors: %v", err)
		}
	}
	if offset >= 2 {
		if _, err := db.Exec(`INSERT INTO daily_visitors(date, visitor_id) VALUES (?, 'cur-b')`, monday.AddDate(0, 0, 2).Format(dateFmt)); err != nil {
			t.Fatalf("seed current week visitors: %v", err)
		}
	}

	overview, err := st.StatsOverview(7)
	if err != nil {
		t.Fatalf("stats overview: %v", err)
	}
	wc := overview.WeeklyCompare
	if wc.CurrentStart != monday.Format(dateFmt) || wc.CurrentEnd != monday.AddDate(0, 0, 6).Format(dateFmt) {
		t.Fatalf("current week range = %s..%s, want Monday..Sunday", wc.CurrentStart, wc.CurrentEnd)
	}
	if wc.PreviousStart != previousMonday.Format(dateFmt) || wc.PreviousEnd != monday.AddDate(0, 0, -1).Format(dateFmt) {
		t.Fatalf("previous week range = %s..%s", wc.PreviousStart, wc.PreviousEnd)
	}
	if len(wc.Days) != 7 {
		t.Fatalf("week compare days = %d, want 7", len(wc.Days))
	}
	first := wc.Days[0]
	if first.Weekday != "周一" || first.Date != monday.Format(dateFmt) || first.PreviousDate != previousMonday.Format(dateFmt) {
		t.Fatalf("first day metadata = %+v", first)
	}
	if first.CurrentPV != 20 || first.PreviousPV != 10 || first.CurrentUV != 1 || first.PreviousUV != 1 {
		t.Fatalf("first day values = %+v, want currentPV=20 prevPV=10 currentUV=1 prevUV=1", first)
	}
	if wc.Days[6].Weekday != "周日" {
		t.Fatalf("last weekday = %q, want 周日", wc.Days[6].Weekday)
	}
	if wc.CurrentPV != currentTotal || wc.PreviousPV != previousTotal {
		t.Fatalf("weekly PV totals = %d/%d, want %d/%d", wc.CurrentPV, wc.PreviousPV, currentTotal, previousTotal)
	}
	wantCurrentUV := 1
	if offset >= 2 {
		wantCurrentUV = 2
	}
	if wc.CurrentUV != wantCurrentUV || wc.PreviousUV != 2 {
		t.Fatalf("weekly UV = %d/%d, want %d/2", wc.CurrentUV, wc.PreviousUV, wantCurrentUV)
	}
	wantElapsedCurrentPV, wantElapsedPreviousPV := 0, 0
	for i := 0; i < offset; i++ {
		wantElapsedCurrentPV += (i + 1) * 20
		wantElapsedPreviousPV += (i + 1) * 10
	}
	if wc.ElapsedDays != offset || wc.ElapsedCurrentPV != wantElapsedCurrentPV || wc.ElapsedPreviousPV != wantElapsedPreviousPV {
		t.Fatalf("elapsed days/PV = %d/%d/%d, want %d/%d/%d", wc.ElapsedDays, wc.ElapsedCurrentPV, wc.ElapsedPreviousPV, offset, wantElapsedCurrentPV, wantElapsedPreviousPV)
	}
	wantElapsedCurrentUV := 0
	if offset >= 1 {
		wantElapsedCurrentUV = 1
	}
	if offset >= 3 {
		wantElapsedCurrentUV = 2
	}
	wantElapsedPreviousUV := 0
	if offset >= 1 {
		wantElapsedPreviousUV = 1
	}
	if offset >= 5 {
		wantElapsedPreviousUV = 2
	}
	if wc.ElapsedCurrentUV != wantElapsedCurrentUV || wc.ElapsedPreviousUV != wantElapsedPreviousUV {
		t.Fatalf("elapsed UV = %d/%d, want %d/%d", wc.ElapsedCurrentUV, wc.ElapsedPreviousUV, wantElapsedCurrentUV, wantElapsedPreviousUV)
	}
}
