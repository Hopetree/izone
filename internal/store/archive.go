package store

type archiveYearCount struct {
	Year  string
	Count int
}

// archiveYearBundles groups consecutive archive years (newest first) into
// pages without ever splitting a year. Years are added to the current page
// until it reaches pageSize, so small years never become an underfilled page
// on their own. A trailing underfilled page is merged into the previous page;
// only when all articles together are smaller than pageSize can a page be
// below that target. A single year larger than pageSize occupies its own page.
func archiveYearBundles(years []archiveYearCount, pageSize int) [][]string {
	if len(years) == 0 || pageSize <= 0 {
		return nil
	}
	pages := make([][]string, 0)
	current := make([]string, 0)
	currentCount := 0
	for _, item := range years {
		current = append(current, item.Year)
		currentCount += item.Count
		if currentCount >= pageSize {
			pages = append(pages, current)
			current = make([]string, 0)
			currentCount = 0
		}
	}
	if len(current) > 0 {
		if len(pages) > 0 {
			pages[len(pages)-1] = append(pages[len(pages)-1], current...)
		} else {
			pages = append(pages, current)
		}
	}
	return pages
}

// ListArchiveArticles returns archive articles paginated by whole-year groups.
// Every year shown on a page includes all of that year's published articles;
// page_size is a minimum page-size target: years keep merging until a page
// reaches the target, and only the final remaining group is merged backward
// when necessary.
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
