package store

import (
	"database/sql"
	"time"
)

type StatsSummary struct {
	PV           int `json:"pv"`
	UV           int `json:"uv"`
	ArticleViews int `json:"article_views"`
	PageViews    int `json:"page_views"`
}

type DailyStat struct {
	Date         string `json:"date"`
	PV           int    `json:"pv"`
	UV           int    `json:"uv"`
	ArticleViews int    `json:"article_views"`
	PageViews    int    `json:"page_views"`
}

type PageStat struct {
	Page  string `json:"page"`
	Views int    `json:"views"`
}

type TopArticleStat struct {
	ID         int64  `json:"id"`
	Title      string `json:"title"`
	Category   string `json:"category"`
	RangeViews int    `json:"range_views"`
	TotalViews int    `json:"total_views"`
}

type WeekCompareDay struct {
	Weekday      string `json:"weekday"`
	Date         string `json:"date"`
	PreviousDate string `json:"previous_date"`
	CurrentPV    int    `json:"current_pv"`
	PreviousPV   int    `json:"previous_pv"`
	CurrentUV    int    `json:"current_uv"`
	PreviousUV   int    `json:"previous_uv"`
}

type WeekCompare struct {
	CurrentStart      string           `json:"current_start"`
	CurrentEnd        string           `json:"current_end"`
	PreviousStart     string           `json:"previous_start"`
	PreviousEnd       string           `json:"previous_end"`
	CurrentPV         int              `json:"current_pv"`
	PreviousPV        int              `json:"previous_pv"`
	CurrentUV         int              `json:"current_uv"`
	PreviousUV        int              `json:"previous_uv"`
	ElapsedDays       int              `json:"elapsed_days"`
	ElapsedCurrentPV  int              `json:"elapsed_current_pv"`
	ElapsedPreviousPV int              `json:"elapsed_previous_pv"`
	ElapsedCurrentUV  int              `json:"elapsed_current_uv"`
	ElapsedPreviousUV int              `json:"elapsed_previous_uv"`
	Days              []WeekCompareDay `json:"days"`
}

type StatsOverview struct {
	Days                     int              `json:"days"`
	Today                    StatsSummary     `json:"today"`
	Yesterday                StatsSummary     `json:"yesterday"`
	Range                    StatsSummary     `json:"range"`
	TotalArticleViews        int              `json:"total_article_views"`
	TotalPageViews           int              `json:"total_page_views"`
	TotalVisitors            int              `json:"total_visitors"`
	TotalArticles            int              `json:"total_articles"`
	Daily                    []DailyStat      `json:"daily"`
	Pages                    []PageStat       `json:"pages"`
	TopArticles              []TopArticleStat `json:"top_articles"`
	WeeklyCompare            WeekCompare      `json:"week_compare"`
	HourlyToday              []int            `json:"hourly_today"`
	HourlyYesterday          []int            `json:"hourly_yesterday"`
	HourlyElapsedHours       int              `json:"hourly_elapsed_hours"`
	HourlyElapsedTodayPV     int              `json:"hourly_elapsed_today_pv"`
	HourlyElapsedYesterdayPV int              `json:"hourly_elapsed_yesterday_pv"`
}

// AnalyticsEvent is a validated page/article view event produced by the HTTP
// layer and persisted asynchronously in batches.
type AnalyticsEvent struct {
	Kind      string // "article" or "page"
	ArticleID int64
	Page      string
	VisitorID string
	At        time.Time
}

// RecordAnalyticsBatch persists a batch of view events in a single transaction.
// Events are aggregated first so a burst of views only updates each counter once.
func (s *Store) RecordAnalyticsBatch(events []AnalyticsEvent) error {
	if len(events) == 0 {
		return nil
	}
	type articleDayKey struct {
		date string
		id   int64
	}
	type pageDayKey struct {
		date string
		page string
	}
	type hourKey struct {
		date string
		hour int
	}
	type visitorDayKey struct {
		date      string
		visitorID string
	}
	return s.withTx(func(tx *sql.Tx) error {
		// Validate article IDs first so a view queued just before an article is
		// deleted cannot trigger a foreign-key failure and poison the whole batch.
		articleIDs := make([]int64, 0)
		seenArticle := map[int64]bool{}
		for _, ev := range events {
			if ev.Kind == "article" && ev.ArticleID > 0 && !seenArticle[ev.ArticleID] {
				seenArticle[ev.ArticleID] = true
				articleIDs = append(articleIDs, ev.ArticleID)
			}
		}
		validArticle := map[int64]bool{}
		if len(articleIDs) > 0 {
			args := int64sToArgs(articleIDs)
			rows, err := tx.Query(`SELECT id FROM articles WHERE id IN (`+placeholders(len(articleIDs))+`)`, args...)
			if err != nil {
				return err
			}
			for rows.Next() {
				var id int64
				if err := rows.Scan(&id); err != nil {
					rows.Close()
					return err
				}
				validArticle[id] = true
			}
			if err := rows.Err(); err != nil {
				rows.Close()
				return err
			}
			rows.Close()
		}
		articleCounts := map[int64]int{}
		articleDaily := map[articleDayKey]int{}
		pageDaily := map[pageDayKey]int{}
		hourly := map[hourKey]int{}
		visitors := map[visitorDayKey]struct{}{}
		for _, ev := range events {
			at := ev.At
			if at.IsZero() {
				at = NowDateTime()
			} else {
				at = at.In(shanghai)
			}
			date := at.Format("2006-01-02")
			hour := at.Hour()
			switch ev.Kind {
			case "article":
				if ev.ArticleID <= 0 || !validArticle[ev.ArticleID] {
					continue
				}
				articleCounts[ev.ArticleID]++
				articleDaily[articleDayKey{date: date, id: ev.ArticleID}]++
			case "page":
				if ev.Page == "" {
					continue
				}
				pageDaily[pageDayKey{date: date, page: ev.Page}]++
			default:
				continue
			}
			hourly[hourKey{date: date, hour: hour}]++
			if ev.VisitorID != "" {
				visitors[visitorDayKey{date: date, visitorID: ev.VisitorID}] = struct{}{}
			}
		}
		for id, count := range articleCounts {
			if _, err := tx.Exec(`UPDATE articles SET views = views + ? WHERE id = ?`, count, id); err != nil {
				return err
			}
		}
		for k, count := range articleDaily {
			if _, err := tx.Exec(`INSERT INTO article_daily_views(date, article_id, views) VALUES (?, ?, ?)
				ON CONFLICT(date, article_id) DO UPDATE SET views = views + excluded.views`, k.date, k.id, count); err != nil {
				return err
			}
		}
		for k, count := range pageDaily {
			if _, err := tx.Exec(`INSERT INTO page_daily_views(date, page, views) VALUES (?, ?, ?)
				ON CONFLICT(date, page) DO UPDATE SET views = views + excluded.views`, k.date, k.page, count); err != nil {
				return err
			}
		}
		for k, count := range hourly {
			if _, err := tx.Exec(`INSERT INTO visit_hourly(date, hour, views) VALUES (?, ?, ?)
				ON CONFLICT(date, hour) DO UPDATE SET views = views + excluded.views`, k.date, k.hour, count); err != nil {
				return err
			}
		}
		for k := range visitors {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO daily_visitors(date, visitor_id) VALUES (?, ?)`, k.date, k.visitorID); err != nil {
				return err
			}
		}
		return nil
	})
}

// StatsOverview aggregates visit statistics for the admin dashboard.
func (s *Store) StatsOverview(days int) (*StatsOverview, error) {
	if days < 1 {
		days = 14
	}
	if days > 90 {
		days = 90
	}
	now := NowDateTime()
	today := now.Format("2006-01-02")
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")

	// Build date list for the selected range (oldest -> newest, including today).
	dates := make([]string, 0, days)
	for i := days - 1; i >= 0; i-- {
		dates = append(dates, now.AddDate(0, 0, -i).Format("2006-01-02"))
	}
	weekdayOffset := (int(now.Weekday()) + 6) % 7
	currentMonday := now.AddDate(0, 0, -weekdayOffset)
	previousMonday := currentMonday.AddDate(0, 0, -7)
	dateFmt := "2006-01-02"

	startDate := dates[0]
	rangeStart := startDate
	if yesterday < rangeStart {
		rangeStart = yesterday
	}
	if previousMonday.Format(dateFmt) < rangeStart {
		rangeStart = previousMonday.Format(dateFmt)
	}

	articleByDate := map[string]int{}
	pageByDate := map[string]int{}
	uvByDate := map[string]int{}

	rows, err := s.DB.Query(`SELECT date, SUM(views) FROM article_daily_views WHERE date >= ? AND date <= ? GROUP BY date`, rangeStart, today)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var d string
		var v int
		if err := rows.Scan(&d, &v); err != nil {
			rows.Close()
			return nil, err
		}
		articleByDate[d] = v
	}
	rows.Close()

	rows, err = s.DB.Query(`SELECT date, SUM(views) FROM page_daily_views WHERE date >= ? AND date <= ? GROUP BY date`, rangeStart, today)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var d string
		var v int
		if err := rows.Scan(&d, &v); err != nil {
			rows.Close()
			return nil, err
		}
		pageByDate[d] = v
	}
	rows.Close()

	rows, err = s.DB.Query(`SELECT date, COUNT(*) FROM daily_visitors WHERE date >= ? AND date <= ? GROUP BY date`, rangeStart, today)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var d string
		var v int
		if err := rows.Scan(&d, &v); err != nil {
			rows.Close()
			return nil, err
		}
		uvByDate[d] = v
	}
	rows.Close()

	summaryFor := func(date string) StatsSummary {
		av := articleByDate[date]
		pv := pageByDate[date]
		return StatsSummary{PV: av + pv, UV: uvByDate[date], ArticleViews: av, PageViews: pv}
	}

	out := &StatsOverview{Days: days, Today: summaryFor(today), Yesterday: summaryFor(yesterday)}
	out.Daily = make([]DailyStat, 0, len(dates))
	for _, d := range dates {
		av := articleByDate[d]
		pv := pageByDate[d]
		st := StatsSummary{PV: av + pv, UV: uvByDate[d], ArticleViews: av, PageViews: pv}
		out.Daily = append(out.Daily, DailyStat{Date: d, PV: st.PV, UV: st.UV, ArticleViews: st.ArticleViews, PageViews: st.PageViews})
		out.Range.PV += st.PV
		out.Range.ArticleViews += st.ArticleViews
		out.Range.PageViews += st.PageViews
	}
	if err := s.DB.QueryRow(`SELECT COUNT(DISTINCT visitor_id) FROM daily_visitors WHERE date >= ? AND date <= ?`, startDate, today).Scan(&out.Range.UV); err != nil {
		return nil, err
	}

	// Totals across all time.
	_ = s.DB.QueryRow(`SELECT COALESCE(SUM(views), 0) FROM articles`).Scan(&out.TotalArticleViews)
	_ = s.DB.QueryRow(`SELECT COALESCE(SUM(views), 0) FROM page_daily_views`).Scan(&out.TotalPageViews)
	_ = s.DB.QueryRow(`SELECT COUNT(DISTINCT visitor_id) FROM daily_visitors`).Scan(&out.TotalVisitors)
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM articles`).Scan(&out.TotalArticles)

	// Page breakdown for the selected range.
	pageRows, err := s.DB.Query(`SELECT page, SUM(views) AS v FROM page_daily_views WHERE date >= ? AND date <= ?
		GROUP BY page ORDER BY v DESC LIMIT 10`, startDate, today)
	if err != nil {
		return nil, err
	}
	out.Pages = []PageStat{}
	for pageRows.Next() {
		var p PageStat
		if err := pageRows.Scan(&p.Page, &p.Views); err != nil {
			pageRows.Close()
			return nil, err
		}
		out.Pages = append(out.Pages, p)
	}
	pageRows.Close()

	// Top articles by views within the selected range, falling back to total views.
	artRows, err := s.DB.Query(`
		SELECT a.id, a.title, c.name, a.views, COALESCE(SUM(d.views), 0) AS range_views
		FROM articles a
		JOIN categories c ON c.id = a.category_id
		LEFT JOIN article_daily_views d ON d.article_id = a.id AND d.date >= ? AND d.date <= ?
		GROUP BY a.id
		ORDER BY range_views DESC, a.views DESC
		LIMIT 10`, startDate, today)
	if err != nil {
		return nil, err
	}
	out.TopArticles = []TopArticleStat{}
	for artRows.Next() {
		var a TopArticleStat
		if err := artRows.Scan(&a.ID, &a.Title, &a.Category, &a.TotalViews, &a.RangeViews); err != nil {
			artRows.Close()
			return nil, err
		}
		out.TopArticles = append(out.TopArticles, a)
	}
	artRows.Close()

	// Hourly distribution for today / yesterday.
	out.HourlyToday = make([]int, 24)
	out.HourlyYesterday = make([]int, 24)
	hRows, err := s.DB.Query(`SELECT date, hour, views FROM visit_hourly WHERE date IN (?, ?)`, today, yesterday)
	if err != nil {
		return nil, err
	}
	for hRows.Next() {
		var d string
		var h, v int
		if err := hRows.Scan(&d, &h, &v); err != nil {
			hRows.Close()
			return nil, err
		}
		if h < 0 || h > 23 {
			continue
		}
		if d == today {
			out.HourlyToday[h] += v
		} else if d == yesterday {
			out.HourlyYesterday[h] += v
		}
	}
	hRows.Close()

	out.HourlyElapsedHours, out.HourlyElapsedTodayPV, out.HourlyElapsedYesterdayPV = hourlyElapsedTotals(now, out.HourlyToday, out.HourlyYesterday)

	week, err := s.weeklyCompare(now, summaryFor)
	if err != nil {
		return nil, err
	}
	out.WeeklyCompare = week
	return out, nil
}

// hourlyElapsedTotals compares today and yesterday over the same completed
// hours: hours 0 through now.Hour()-1, excluding the still-in-progress hour.
func hourlyElapsedTotals(now time.Time, today, yesterday []int) (elapsedHours, todayPV, yesterdayPV int) {
	elapsedHours = now.Hour()
	if elapsedHours < 0 {
		elapsedHours = 0
	}
	if elapsedHours > 24 {
		elapsedHours = 24
	}
	for h := 0; h < elapsedHours; h++ {
		if h < len(today) {
			todayPV += today[h]
		}
		if h < len(yesterday) {
			yesterdayPV += yesterday[h]
		}
	}
	return elapsedHours, todayPV, yesterdayPV
}

// weeklyCompare builds Monday-start week-over-week stats for a given local
// time. elapsed_* fields compare only completed days (Monday through
// yesterday) against the same weekdays of the previous week, excluding the
// still-in-progress current day.
func (s *Store) weeklyCompare(now time.Time, summaryFor func(string) StatsSummary) (WeekCompare, error) {
	weekdayOffset := (int(now.Weekday()) + 6) % 7 // Monday=0 ... Sunday=6
	currentMonday := now.AddDate(0, 0, -weekdayOffset)
	currentSunday := currentMonday.AddDate(0, 0, 6)
	previousMonday := currentMonday.AddDate(0, 0, -7)
	dateFmt := "2006-01-02"

	weekdays := []string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"}
	week := WeekCompare{
		CurrentStart:  currentMonday.Format(dateFmt),
		CurrentEnd:    currentSunday.Format(dateFmt),
		PreviousStart: previousMonday.Format(dateFmt),
		PreviousEnd:   currentMonday.AddDate(0, 0, -1).Format(dateFmt),
		ElapsedDays:   weekdayOffset,
		Days:          make([]WeekCompareDay, 7),
	}
	for i := 0; i < 7; i++ {
		curDate := currentMonday.AddDate(0, 0, i).Format(dateFmt)
		prevDate := previousMonday.AddDate(0, 0, i).Format(dateFmt)
		cur := summaryFor(curDate)
		prev := summaryFor(prevDate)
		week.Days[i] = WeekCompareDay{
			Weekday:      weekdays[i],
			Date:         curDate,
			PreviousDate: prevDate,
			CurrentPV:    cur.PV,
			PreviousPV:   prev.PV,
			CurrentUV:    cur.UV,
			PreviousUV:   prev.UV,
		}
		week.CurrentPV += cur.PV
		week.PreviousPV += prev.PV
		if i < weekdayOffset {
			week.ElapsedCurrentPV += cur.PV
			week.ElapsedPreviousPV += prev.PV
		}
	}
	if err := s.DB.QueryRow(`SELECT COUNT(DISTINCT visitor_id) FROM daily_visitors WHERE date >= ? AND date <= ?`,
		week.CurrentStart, week.CurrentEnd).Scan(&week.CurrentUV); err != nil {
		return WeekCompare{}, err
	}
	if err := s.DB.QueryRow(`SELECT COUNT(DISTINCT visitor_id) FROM daily_visitors WHERE date >= ? AND date <= ?`,
		week.PreviousStart, week.PreviousEnd).Scan(&week.PreviousUV); err != nil {
		return WeekCompare{}, err
	}
	if week.ElapsedDays > 0 {
		currentElapsedEnd := currentMonday.AddDate(0, 0, week.ElapsedDays-1).Format(dateFmt)
		previousElapsedEnd := previousMonday.AddDate(0, 0, week.ElapsedDays-1).Format(dateFmt)
		if err := s.DB.QueryRow(`SELECT COUNT(DISTINCT visitor_id) FROM daily_visitors WHERE date >= ? AND date <= ?`,
			week.CurrentStart, currentElapsedEnd).Scan(&week.ElapsedCurrentUV); err != nil {
			return WeekCompare{}, err
		}
		if err := s.DB.QueryRow(`SELECT COUNT(DISTINCT visitor_id) FROM daily_visitors WHERE date >= ? AND date <= ?`,
			week.PreviousStart, previousElapsedEnd).Scan(&week.ElapsedPreviousUV); err != nil {
			return WeekCompare{}, err
		}
	}
	return week, nil
}
