package store

type archiveYearCount struct {
	Year  string
	Count int
}

// archiveYearBundles groups consecutive archive years (newest first) into
// pages without ever splitting a year. A single year larger than pageSize
// gets its own page instead of being truncated or split across pages.
func archiveYearBundles(years []archiveYearCount, pageSize int) [][]string {
	if len(years) == 0 || pageSize <= 0 {
		return nil
	}
	pages := make([][]string, 0)
	current := make([]string, 0)
	currentCount := 0
	flush := func() {
		if len(current) == 0 {
			return
		}
		pages = append(pages, current)
		current = make([]string, 0)
		currentCount = 0
	}
	for _, item := range years {
		if len(current) > 0 && currentCount+item.Count > pageSize {
			flush()
		}
		current = append(current, item.Year)
		currentCount += item.Count
	}
	flush()
	return pages
}

// ListArchiveArticles returns archive articles paginated by whole-year groups.
// Every year shown on a page includes all of that year's published articles;
// page_size is a target capacity and may be exceeded by a single large year.
func (s *Store) ListArchiveArticles(page, pageSize int) (PageResult[ArticleCard], error) {
	page, pageSize = NormalizePage(page, pageSize)

	rows, err := s.DB.Query(`SELECT substr(created_at, 1, 4) AS year, COUNT(*)
		FROM articles
		WHERE is_publish = 1 AND created_at <> ''
		GROUP BY year
		ORDER BY year DESC`)
	if err != nil {
		return PageResult[ArticleCard]{}, err
	}
	years := make([]archiveYearCount, 0)
	total := 0
	for rows.Next() {
		var item archiveYearCount
		if err := rows.Scan(&item.Year, &item.Count); err != nil {
			rows.Close()
			return PageResult[ArticleCard]{}, err
		}
		years = append(years, item)
		total += item.Count
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return PageResult[ArticleCard]{}, err
	}
	rows.Close()

	bundles := archiveYearBundles(years, pageSize)
	result := PageResult[ArticleCard]{
		Items:    []ArticleCard{},
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Pages:    len(bundles),
	}
	if page > len(bundles) {
		return result, nil
	}

	selectedYears := bundles[page-1]
	args := make([]any, len(selectedYears))
	for i, year := range selectedYears {
		args[i] = year
	}
	q := articleCardSelect + ` WHERE a.is_publish = 1 AND substr(a.created_at, 1, 4) IN (` +
		placeholders(len(selectedYears)) + `) ORDER BY ` + articleOrder(SortTime)
	cards, err := s.queryArticleCards(q, args...)
	if err != nil {
		return PageResult[ArticleCard]{}, err
	}
	if err := s.attachTags(cards); err != nil {
		return PageResult[ArticleCard]{}, err
	}
	result.Items = cards
	return result, nil
}
