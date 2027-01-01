package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Hopetree/izone/internal/database"
)

func TestHourlyElapsedTotals(t *testing.T) {
	today := make([]int, 24)
	yesterday := make([]int, 24)
	for h := 0; h < 24; h++ {
		today[h] = h + 1
		yesterday[h] = (h + 1) * 2
	}

	cases := []struct {
		name            string
		now             time.Time
		wantHours       int
		wantTodayPV     int
		wantYesterdayPV int
	}{
		{name: "midnight has no completed hour", now: time.Date(2027, 1, 1, 0, 30, 0, 0, shanghai), wantHours: 0, wantTodayPV: 0, wantYesterdayPV: 0},
		{name: "morning uses completed hours only", now: time.Date(2027, 1, 1, 9, 15, 0, 0, shanghai), wantHours: 9, wantTodayPV: 45, wantYesterdayPV: 90},
		{name: "late night excludes current hour", now: time.Date(2027, 1, 1, 23, 59, 0, 0, shanghai), wantHours: 23, wantTodayPV: 276, wantYesterdayPV: 552},
	}
	for _, tc := range cases {
		hours, todayPV, yesterdayPV := hourlyElapsedTotals(tc.now, today, yesterday)
		if hours != tc.wantHours || todayPV != tc.wantTodayPV || yesterdayPV != tc.wantYesterdayPV {
			t.Fatalf("%s: got hours=%d today=%d yesterday=%d, want %d/%d/%d", tc.name, hours, todayPV, yesterdayPV, tc.wantHours, tc.wantTodayPV, tc.wantYesterdayPV)
		}
	}
}

func TestWeeklyCompareBoundaryDays(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "stats-boundary.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	st := New(db)

	// Seed unique visitors to verify elapsed-window UV queries around year boundary.
	visitorRows := []struct{ date, visitor string }{
		{"2026-12-21", "prev-mon"},
		{"2026-12-26", "prev-sat"},
		{"2026-12-27", "prev-sun"},
		{"2026-12-28", "cur-mon"},
		{"2026-12-29", "cur-mon"},
		{"2026-12-31", "cur-thu"},
		{"2027-01-03", "cur-sun"},
	}
	for _, row := range visitorRows {
		if _, err := db.Exec(`INSERT INTO daily_visitors(date, visitor_id) VALUES (?, ?)`, row.date, row.visitor); err != nil {
			t.Fatalf("seed visitor: %v", err)
		}
	}

	summary := map[string]StatsSummary{
		"2026-12-21": {PV: 10, UV: 1},
		"2026-12-22": {PV: 20, UV: 1},
		"2026-12-23": {PV: 30, UV: 1},
		"2026-12-24": {PV: 40, UV: 1},
		"2026-12-25": {PV: 50, UV: 1},
		"2026-12-26": {PV: 60, UV: 1},
		"2026-12-27": {PV: 70, UV: 1},
		"2026-12-28": {PV: 100, UV: 1},
		"2026-12-29": {PV: 200, UV: 1},
		"2026-12-30": {PV: 300, UV: 0},
		"2026-12-31": {PV: 400, UV: 1},
		"2027-01-01": {PV: 500, UV: 0},
		"2027-01-02": {PV: 600, UV: 0},
		"2027-01-03": {PV: 999, UV: 1},
	}
	summaryFor := func(date string) StatsSummary { return summary[date] }

	// Monday: elapsed_days=0 must not query an invalid range or count today's data.
	monday := time.Date(2026, 12, 28, 9, 0, 0, 0, shanghai)
	wc, err := st.weeklyCompare(monday, summaryFor)
	if err != nil {
		t.Fatalf("monday weeklyCompare: %v", err)
	}
	if wc.CurrentStart != "2026-12-28" || wc.CurrentEnd != "2027-01-03" || wc.PreviousStart != "2026-12-21" || wc.PreviousEnd != "2026-12-27" {
		t.Fatalf("year-boundary ranges = %+v", wc)
	}
	if wc.ElapsedDays != 0 || wc.ElapsedCurrentPV != 0 || wc.ElapsedPreviousPV != 0 || wc.ElapsedCurrentUV != 0 || wc.ElapsedPreviousUV != 0 {
		t.Fatalf("monday elapsed fields should all be zero: %+v", wc)
	}
	if wc.CurrentPV != 3099 || wc.PreviousPV != 280 || wc.CurrentUV != 3 || wc.PreviousUV != 3 {
		t.Fatalf("monday full-week fields = currentPV %d prevPV %d currentUV %d prevUV %d", wc.CurrentPV, wc.PreviousPV, wc.CurrentUV, wc.PreviousUV)
	}

	// Sunday: elapsed covers Monday-Saturday and excludes today's 999 PV/visitor.
	sunday := time.Date(2027, 1, 3, 23, 0, 0, 0, shanghai)
	wc, err = st.weeklyCompare(sunday, summaryFor)
	if err != nil {
		t.Fatalf("sunday weeklyCompare: %v", err)
	}
	if wc.ElapsedDays != 6 {
		t.Fatalf("sunday elapsed_days = %d, want 6", wc.ElapsedDays)
	}
	if wc.ElapsedCurrentPV != 2100 || wc.ElapsedPreviousPV != 210 {
		t.Fatalf("sunday elapsed PV = %d/%d, want 2100/210", wc.ElapsedCurrentPV, wc.ElapsedPreviousPV)
	}
	if wc.ElapsedCurrentUV != 2 || wc.ElapsedPreviousUV != 2 {
		t.Fatalf("sunday elapsed UV = %d/%d, want 2/2", wc.ElapsedCurrentUV, wc.ElapsedPreviousUV)
	}
	if wc.CurrentPV != 3099 || wc.CurrentUV != 3 || wc.PreviousUV != 3 {
		t.Fatalf("sunday full totals = %+v", wc)
	}

	// All-zero previous period must not cause errors; frontend renders 新增/—.
	zeroSummary := func(string) StatsSummary { return StatsSummary{} }
	wc, err = st.weeklyCompare(monday, zeroSummary)
	if err != nil {
		t.Fatalf("zero weeklyCompare: %v", err)
	}
	if wc.ElapsedCurrentPV != 0 || wc.ElapsedPreviousPV != 0 {
		t.Fatalf("zero summary elapsed PV = %d/%d", wc.ElapsedCurrentPV, wc.ElapsedPreviousPV)
	}
}
