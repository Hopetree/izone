package store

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

type StatsOverview struct {
	Days              int              `json:"days"`
	Today             StatsSummary     `json:"today"`
	Yesterday         StatsSummary     `json:"yesterday"`
	Range             StatsSummary     `json:"range"`
	TotalArticleViews int              `json:"total_article_views"`
	TotalPageViews    int              `json:"total_page_views"`
	TotalVisitors     int              `json:"total_visitors"`
	TotalArticles     int              `json:"total_articles"`
	Daily             []DailyStat      `json:"daily"`
	Pages             []PageStat       `json:"pages"`
	TopArticles       []TopArticleStat `json:"top_articles"`
	HourlyToday       []int            `json:"hourly_today"`
	HourlyYesterday   []int            `json:"hourly_yesterday"`
}

// RecordPageView records a non-article page visit for today.
func (s *Store) RecordPageView(page, visitorID string) error {
	now := NowDateTime()
	date := now.Format("2006-01-02")
	hour := now.Hour()
	if _, err := s.DB.Exec(`INSERT INTO page_daily_views(date, page, views) VALUES (?, ?, 1)
		ON CONFLICT(date, page) DO UPDATE SET views = views + 1`, date, page); err != nil {
		return err
	}
	if visitorID != "" {
		if _, err := s.DB.Exec(`INSERT OR IGNORE INTO daily_visitors(date, visitor_id) VALUES (?, ?)`, date, visitorID); err != nil {
			return err
		}
	}
	_, err := s.DB.Exec(`INSERT INTO visit_hourly(date, hour, views) VALUES (?, ?, 1)
		ON CONFLICT(date, hour) DO UPDATE SET views = views + 1`, date, hour)
	return err
}

// RecordVisitorDay marks a visitor active today.
func (s *Store) RecordVisitorDay(visitorID string) error {
	if visitorID == "" {
		return nil
	}
	_, err := s.DB.Exec(`INSERT OR IGNORE INTO daily_visitors(date, visitor_id) VALUES (?, ?)`, NowDate(), visitorID)
	return err
}

// IncrementHourly increments today's hourly page view counter.
func (s *Store) IncrementHourly() error {
	now := NowDateTime()
	_, err := s.DB.Exec(`INSERT INTO visit_hourly(date, hour, views) VALUES (?, ?, 1)
		ON CONFLICT(date, hour) DO UPDATE SET views = views + 1`, now.Format("2006-01-02"), now.Hour())
	return err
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
	startDate := dates[0]
	rangeStart := startDate
	if yesterday < rangeStart {
		rangeStart = yesterday
	}

	articleByDate := map[string]int{}
	pageByDate := map[string]int{}
	uvByDate := map[string]int{}

	rows, err := s.DB.Query(`SELECT date, SUM(views) FROM article_daily_views WHERE date >= ? GROUP BY date`, rangeStart)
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

	rows, err = s.DB.Query(`SELECT date, SUM(views) FROM page_daily_views WHERE date >= ? GROUP BY date`, rangeStart)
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

	rows, err = s.DB.Query(`SELECT date, COUNT(*) FROM daily_visitors WHERE date >= ? GROUP BY date`, rangeStart)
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
		out.Range.UV += st.UV
		out.Range.ArticleViews += st.ArticleViews
		out.Range.PageViews += st.PageViews
	}

	// Totals across all time.
	_ = s.DB.QueryRow(`SELECT COALESCE(SUM(views), 0) FROM articles`).Scan(&out.TotalArticleViews)
	_ = s.DB.QueryRow(`SELECT COALESCE(SUM(views), 0) FROM page_daily_views`).Scan(&out.TotalPageViews)
	_ = s.DB.QueryRow(`SELECT COUNT(DISTINCT visitor_id) FROM daily_visitors`).Scan(&out.TotalVisitors)
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM articles`).Scan(&out.TotalArticles)

	// Page breakdown for the selected range.
	pageRows, err := s.DB.Query(`SELECT page, SUM(views) AS v FROM page_daily_views WHERE date >= ?
		GROUP BY page ORDER BY v DESC LIMIT 12`, startDate)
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
		LEFT JOIN article_daily_views d ON d.article_id = a.id AND d.date >= ?
		GROUP BY a.id
		ORDER BY range_views DESC, a.views DESC
		LIMIT 8`, startDate)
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

	return out, nil
}
