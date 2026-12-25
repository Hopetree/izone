package server

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/Hopetree/izone/internal/markdown"
	"github.com/Hopetree/izone/internal/store"
)

func isRemovedSiteConfigKey(key string) bool {
	switch key {
	case "site_cnzz_protocol", "site_la51_protocol", "site_verification":
		return true
	default:
		return false
	}
}

func (s *Server) siteConfig() map[string]any {
	stored, _ := s.store.SiteConfig()
	defaults := map[string]any{
		"site_logo_name":           s.cfg.SiteLogoName,
		"site_base_title":          s.cfg.SiteBaseTitle,
		"site_end_title":           s.cfg.SiteEndTitle,
		"site_description":         s.cfg.SiteDescription,
		"site_keywords":            s.cfg.SiteKeywords,
		"site_create_date":         s.cfg.SiteCreateDate,
		"site_github":              s.cfg.SiteGithub,
		"site_icp_number":          s.cfg.SiteICPNumber,
		"site_http_type":           "http",
		"site_article_guidelines":  defaultArticleGuidelines,
		"site_nav_enabled":         true,
		"site_evolution_enabled":   true,
		"audit_log_retention_days": defaultAuditRetentionDays,
	}
	for k, v := range stored {
		if isRemovedSiteConfigKey(k) {
			continue
		}
		defaults[k] = v
	}
	createDate := fmt.Sprint(defaults["site_create_date"])
	daysInfo, startYear := siteCreateDay(createDate)
	defaults["site_create_date_info"] = daysInfo
	defaults["site_create_year"] = startYear
	defaults["this_year"] = time.Now().Year()
	defaults["site_url"] = s.cfg.SiteURL
	return defaults
}

func siteCreateDay(startStr string) (string, int) {
	loc := time.FixedZone("CST", 8*3600)
	start, err := time.ParseInLocation("2006-01-02", startStr, loc)
	if err != nil {
		return "-", time.Now().Year()
	}
	now := time.Now().In(loc)
	end := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	years := end.Year() - start.Year()
	anchor := time.Date(start.Year()+years, start.Month(), start.Day(), 0, 0, 0, 0, loc)
	if anchor.After(end) {
		years--
		anchor = time.Date(start.Year()+years, start.Month(), start.Day(), 0, 0, 0, 0, loc)
	}
	remaining := int(end.Sub(anchor).Hours() / 24)
	if years > 0 {
		return fmt.Sprintf("%d 年 %d 天", years, remaining), start.Year()
	}
	return fmt.Sprintf("%d 天", remaining), start.Year()
}

func (s *Server) handleSiteConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.siteConfig())
}

const (
	articleGuidelinesPurpose    = "站点级文章写作基础规范（Agent Prompt），供 Agent / 自动化工具在创建或更新文章前读取。"
	articleGuidelinesPrecedence = "仅在用户没有明确提出写作要求时作为默认基础规范；用户针对本次文章的明确要求优先覆盖本规范。"
)

func (s *Server) articleGuidelinesInfo() map[string]any {
	guidelines, _ := s.siteConfig()["site_article_guidelines"].(string)
	return map[string]any{
		"site_article_guidelines": guidelines,
		"purpose":                 articleGuidelinesPurpose,
		"precedence":              articleGuidelinesPrecedence,
	}
}

func (s *Server) handleArticleGuidelines(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.articleGuidelinesInfo())
}

func (s *Server) handleSidebar(w http.ResponseWriter, r *http.Request) {
	stats, err := s.store.SiteStats()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	categories, err := s.store.ListCategories(true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	tags, err := s.store.ListTags(true, 50)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	hot, err := s.store.HotArticles(10)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"stats":      stats,
		"categories": categories,
		"tags":       tags,
		"hot":        hot,
	})
}

func (s *Server) handleMenuLinks(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListMenuLinks(true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleTopics(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListTopics(int64(queryInt(r, "subject_id", 0)))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleArticles(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	sortOpt := store.SortOption(q.Get("sort"))
	switch sortOpt {
	case store.SortTime, store.SortViews, store.SortHot, store.SortTop:
	default:
		sortOpt = store.SortTime
	}
	if queryBool(r, "hero") {
		items, err := s.store.HeroArticles(3, sortOpt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, store.PageResult[store.ArticleCard]{
			Items: items, Total: len(items), Page: 1, PageSize: 3, Pages: store.TotalPages(len(items), 3),
		})
		return
	}
	excludeIDs, err := queryInt64List(r, "exclude_ids")
	if err != nil {
		writeError(w, http.StatusBadRequest, "exclude_ids 参数格式错误")
		return
	}
	p := store.ListParams{
		Page:       queryInt(r, "page", 1),
		PageSize:   queryInt(r, "page_size", 10),
		Sort:       sortOpt,
		CategoryID: int64(queryInt(r, "category_id", 0)),
		TagID:      int64(queryInt(r, "tag_id", 0)),
		SubjectID:  int64(queryInt(r, "subject_id", 0)),
		TopicID:    int64(queryInt(r, "topic_id", 0)),
		ExcludeIDs: excludeIDs,
	}
	res, err := s.store.ListArticles(p)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) articleMarkdownCacheKey(a *store.ArticleDetail) string {
	return fmt.Sprintf("%d|%s", a.ID, a.UpdatedAt)
}

func (s *Server) renderArticle(a *store.ArticleDetail) mdCacheEntry {
	key := s.articleMarkdownCacheKey(a)
	s.mdMu.Lock()
	if e, ok := s.mdCache[key]; ok {
		s.mdMu.Unlock()
		return e
	}
	s.mdMu.Unlock()
	res := markdown.Render(a.Body)
	entry := mdCacheEntry{body: res.HTML, toc: res.TOC, hasMermaid: res.HasMermaid}
	s.mdMu.Lock()
	if len(s.mdCache) > 1000 {
		s.mdCache = make(map[string]mdCacheEntry)
	}
	s.mdCache[key] = entry
	s.mdMu.Unlock()
	return entry
}

var botKeywords = []string{"spider", "bot", "crawler", "slurp", "bingpreview", "facebookexternalhit", "python", "go-http-client", "curl", "wget", "httpclient", "okhttp", "axios", "node-fetch", "undici", "headlesschrome", "phantomjs", "lighthouse", "pagespeed"}

func (s *Server) isLikelyBot(r *http.Request) bool {
	ua := strings.ToLower(r.UserAgent())
	if ua == "" {
		return true
	}
	for _, k := range botKeywords {
		if strings.Contains(ua, k) {
			return true
		}
	}
	return false
}

func (s *Server) visitorID(w http.ResponseWriter, r *http.Request) string {
	if c, err := r.Cookie("izone_visitor"); err == nil && len(c.Value) >= 8 {
		return c.Value
	}
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	id := hex.EncodeToString(buf)
	http.SetCookie(w, &http.Cookie{
		Name:     "izone_visitor",
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   strings.HasPrefix(s.cfg.SiteURL, "https://"),
		MaxAge:   365 * 24 * 3600,
	})
	return id
}

// shouldRecordView deduplicates views per visitor/key for 30 minutes in memory.
func (s *Server) shouldRecordView(key string, now time.Time) bool {
	s.viewMu.Lock()
	defer s.viewMu.Unlock()
	if len(s.viewSeen) > 50000 {
		for k, exp := range s.viewSeen {
			if now.After(exp) {
				delete(s.viewSeen, k)
			}
		}
	}
	if exp, exists := s.viewSeen[key]; exists && now.Before(exp) {
		return false
	}
	s.viewSeen[key] = now.Add(30 * time.Minute)
	return true
}

func (s *Server) trackArticleView(w http.ResponseWriter, r *http.Request, a *store.ArticleDetail) {
	if r.URL.Query().Get("track") != "1" {
		return
	}
	if s.authenticateRequest(r) != nil || s.isLikelyBot(r) {
		return
	}
	visitor := s.visitorID(w, r)
	now := time.Now()
	if !s.shouldRecordView(fmt.Sprintf("article:%d:%s", a.ID, visitor), now) {
		return
	}
	if s.analytics.Record(store.AnalyticsEvent{Kind: "article", ArticleID: a.ID, VisitorID: visitor, At: now}) {
		a.Views++
	}
}

func (s *Server) handleArticleDetail(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	p := s.authenticateRequest(r)
	includeDraft := p != nil && p.IsAdmin()
	detail, err := s.store.GetArticleBySlug(slug, includeDraft)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if detail == nil {
		writeError(w, http.StatusNotFound, "文章不存在")
		return
	}
	s.trackArticleView(w, r, detail)
	md := s.renderArticle(detail)
	detail.BodyHTML = md.body
	detail.TOC = md.toc
	detail.HasMermaid = md.hasMermaid
	if r.URL.Query().Get("raw") != "1" {
		detail.Body = ""
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handleArchive(w http.ResponseWriter, r *http.Request) {
	res, err := s.store.ListArticles(store.ListParams{
		Page:     queryInt(r, "page", 1),
		PageSize: queryInt(r, "page_size", 50),
		Sort:     store.SortTime,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleCategories(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListCategories(true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleCategoryDetail(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	cat, err := s.store.GetCategoryBySlug(slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if cat == nil {
		writeError(w, http.StatusNotFound, "分类不存在")
		return
	}
	sortOpt := store.SortOption(r.URL.Query().Get("sort"))
	if sortOpt != store.SortViews {
		sortOpt = store.SortTime
	}
	articles, err := s.store.ListArticles(store.ListParams{
		Page:       queryInt(r, "page", 1),
		PageSize:   queryInt(r, "page_size", 10),
		Sort:       sortOpt,
		CategoryID: cat.ID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"category": cat, "articles": articles})
}

func (s *Server) handleTags(w http.ResponseWriter, r *http.Request) {
	page := queryInt(r, "page", 1)
	pageSize := queryInt(r, "page_size", 100)
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 500 {
		pageSize = 100
	}
	all, err := s.store.ListTags(true, 0)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	total := len(all)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	writeJSON(w, http.StatusOK, store.PageResult[store.Tag]{
		Items:    all[start:end],
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Pages:    store.TotalPages(total, pageSize),
	})
}

func (s *Server) handleTagDetail(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	tag, err := s.store.GetTagBySlug(slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if tag == nil {
		writeError(w, http.StatusNotFound, "标签不存在")
		return
	}
	sortOpt := store.SortOption(r.URL.Query().Get("sort"))
	if sortOpt != store.SortViews {
		sortOpt = store.SortTime
	}
	articles, err := s.store.ListArticles(store.ListParams{
		Page:     queryInt(r, "page", 1),
		PageSize: queryInt(r, "page_size", 10),
		Sort:     sortOpt,
		TagID:    tag.ID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tag": tag, "articles": articles})
}

func (s *Server) handleSubjects(w http.ResponseWriter, r *http.Request) {
	page := queryInt(r, "page", 1)
	pageSize := queryInt(r, "page_size", 100)
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 100
	}
	all, err := s.store.ListSubjects(true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	total := len(all)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	writeJSON(w, http.StatusOK, store.PageResult[store.Subject]{
		Items:    all[start:end],
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Pages:    store.TotalPages(total, pageSize),
	})
}

func (s *Server) handleSubjectDetail(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效的专题 ID")
		return
	}
	sub, err := s.store.GetSubject(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if sub == nil {
		writeError(w, http.StatusNotFound, "专题不存在")
		return
	}
	topics, err := s.store.SubjectTopics(id, true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	publicTopics := make([]store.Topic, 0, len(topics))
	for _, t := range topics {
		if len(t.Articles) > 0 {
			publicTopics = append(publicTopics, t)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"subject": sub, "topics": publicTopics})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	res, err := s.store.SearchArticles(q, queryInt(r, "page", 1), queryInt(r, "page_size", 10))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	terms := searchTerms(q)
	type searchItem struct {
		store.ArticleCard
		TitleHTML   string `json:"title_html"`
		SnippetHTML string `json:"snippet_html"`
	}
	items := make([]searchItem, 0, len(res.Items))
	for _, card := range res.Items {
		body, _ := s.store.ArticleBodyText(card.ID)
		plain := stripMarkdownText(body)
		if plain == "" {
			plain = stripMarkdownText(card.Summary)
		}
		snippet := makeSnippet(plain, terms, 130)
		items = append(items, searchItem{
			ArticleCard: card,
			TitleHTML:   highlightText(card.Title, terms),
			SnippetHTML: highlightText(snippet, terms),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"query":     q,
		"items":     items,
		"total":     res.Total,
		"page":      res.Page,
		"page_size": res.PageSize,
		"pages":     res.Pages,
	})
}

var markdownNoiseRe = regexp.MustCompile("(?s)```.*?```|`[^`]*`|!\\[[^\\]]*\\]\\([^)]*\\)")

func stripMarkdownText(s string) string {
	s = markdownNoiseRe.ReplaceAllString(s, " ")
	s = regexp.MustCompile(`(?m)^\s*:{3,}.*$`).ReplaceAllString(s, " ")
	s = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`).ReplaceAllString(s, "$1")
	s = regexp.MustCompile(`\*\*|__|~~|==`).ReplaceAllString(s, "")
	s = regexp.MustCompile(`(?m)^[#>*\-\s]+`).ReplaceAllString(s, " ")
	s = regexp.MustCompile(`\s+`).ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func searchTerms(q string) []string {
	var terms []string
	seen := map[string]bool{}
	for _, w := range strings.Fields(strings.ToLower(strings.TrimSpace(q))) {
		if w != "" && !seen[w] {
			seen[w] = true
			terms = append(terms, w)
		}
	}
	sort.Slice(terms, func(i, j int) bool { return len(terms[i]) > len(terms[j]) })
	return terms
}

func makeSnippet(text string, terms []string, maxLen int) string {
	if text == "" {
		return ""
	}
	runes := []rune(text)
	if len(runes) <= maxLen {
		return text
	}
	lower := strings.ToLower(text)
	idx := -1
	for _, t := range terms {
		if i := strings.Index(lower, t); i >= 0 {
			// convert byte index to rune index roughly by slicing runes
			runeIdx := len([]rune(lower[:i]))
			if idx == -1 || runeIdx < idx {
				idx = runeIdx
			}
		}
	}
	start := 0
	if idx > maxLen/3 {
		start = idx - maxLen/3
	}
	end := start + maxLen
	if end > len(runes) {
		end = len(runes)
		start = end - maxLen
		if start < 0 {
			start = 0
		}
	}
	out := string(runes[start:end])
	if start > 0 {
		out = "…" + out
	}
	if end < len(runes) {
		out += "…"
	}
	return out
}

func highlightText(text string, terms []string) string {
	if len(terms) == 0 || text == "" {
		return html.EscapeString(text)
	}
	quoted := make([]string, 0, len(terms))
	for _, t := range terms {
		if t != "" {
			quoted = append(quoted, regexp.QuoteMeta(t))
		}
	}
	if len(quoted) == 0 {
		return html.EscapeString(text)
	}
	re, err := regexp.Compile("(?i)(" + strings.Join(quoted, "|") + ")")
	if err != nil {
		return html.EscapeString(text)
	}
	locs := re.FindAllStringIndex(text, -1)
	if len(locs) == 0 {
		return html.EscapeString(text)
	}
	var sb strings.Builder
	last := 0
	for _, loc := range locs {
		sb.WriteString(html.EscapeString(text[last:loc[0]]))
		sb.WriteString(`<span class="highlighted">`)
		sb.WriteString(html.EscapeString(text[loc[0]:loc[1]]))
		sb.WriteString(`</span>`)
		last = loc[1]
	}
	sb.WriteString(html.EscapeString(text[last:]))
	return sb.String()
}

func (s *Server) handleNotes(w http.ResponseWriter, r *http.Request) {
	notes, err := s.store.ListNotes(false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	type noteItem struct {
		ID        int64    `json:"id"`
		Title     string   `json:"title"`
		Content   string   `json:"content"`
		HTML      string   `json:"html"`
		Tags      []string `json:"tags"`
		CreatedAt string   `json:"created_at"`
	}
	items := make([]noteItem, 0, len(notes))
	for _, n := range notes {
		res := markdown.Render(n.Content)
		items = append(items, noteItem{
			ID: n.ID, Title: n.Title, Content: n.Content, HTML: res.HTML, Tags: n.Tags, CreatedAt: n.CreatedAt,
		})
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleFriendLinks(w http.ResponseWriter, r *http.Request) {
	shown, hidden, err := s.store.ListFriendLinksPublic()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": shown, "hidden": hidden})
}

func (s *Server) handleFriendApply(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Link        string `json:"link"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	req.Link = strings.TrimSpace(req.Link)
	if req.Name == "" || req.Link == "" || req.Description == "" {
		writeError(w, http.StatusBadRequest, "有空值，不允许提交")
		return
	}
	if len([]rune(req.Name)) > 30 || len([]rune(req.Description)) > 100 {
		writeError(w, http.StatusBadRequest, "名称或描述太长")
		return
	}
	u, err := url.Parse(req.Link)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		writeError(w, http.StatusBadRequest, "请填写合法的 http/https 网址")
		return
	}
	id, err := s.store.ApplyFriendLink(req.Name, req.Description, req.Link)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "提交失败，请稍后重试")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "data": map[string]any{"id": id}, "message": "提交成功，等待管理员审核"})
}

func normalizePageKey(path string) string {
	p := strings.SplitN(path, "?", 2)[0]
	switch p {
	case "/", "":
		return "home"
	case "/archive/", "/archive":
		return "archive"
	case "/subject/", "/subject":
		return "subjects"
	case "/note/", "/note":
		return "notes"
	case "/friend/", "/friend":
		return "friend"
	case "/friend/add/", "/friend/add":
		return "friend_add"
	case "/about/", "/about":
		return "about"
	case "/tags/", "/tags":
		return "tags"
	case "/search/", "/search":
		return "search"
	case "/evolution/", "/evolution":
		return "evolution"
	}
	if strings.HasPrefix(p, "/article/") || strings.HasPrefix(p, "/subject/article/") {
		// 文章阅读由文章详情接口统一统计，避免重复计数
		return ""
	}
	if strings.HasPrefix(p, "/category/") {
		return "category"
	}
	if strings.HasPrefix(p, "/tag/") {
		return "tag"
	}
	if strings.HasPrefix(p, "/subject/") {
		return "subject"
	}
	return ""
}

func (s *Server) handleTrackPageView(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	page := normalizePageKey(req.Path)
	if page == "" {
		writeJSON(w, http.StatusOK, map[string]any{"recorded": false})
		return
	}
	if s.authenticateRequest(r) != nil || s.isLikelyBot(r) {
		writeJSON(w, http.StatusOK, map[string]any{"recorded": false})
		return
	}
	visitor := s.visitorID(w, r)
	now := time.Now()
	if !s.shouldRecordView("page:"+page+":"+visitor, now) {
		writeJSON(w, http.StatusOK, map[string]any{"recorded": false})
		return
	}
	recorded := s.analytics.Record(store.AnalyticsEvent{Kind: "page", Page: page, VisitorID: visitor, At: now})
	writeJSON(w, http.StatusOK, map[string]any{"recorded": recorded})
}

func (s *Server) handleAbout(w http.ResponseWriter, r *http.Request) {
	body, updated, err := s.store.AboutBlog()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if body == "" {
		body = fmt.Sprintf("<ul><li>作者 Github 地址：<a href=\"%s\">%s</a></li></ul>", html.EscapeString(s.cfg.SiteGithub), html.EscapeString(s.cfg.SiteGithub))
	}
	res := markdown.Render(body)
	writeJSON(w, http.StatusOK, map[string]any{
		"body_html":  res.HTML,
		"updated_at": updated,
	})
}
