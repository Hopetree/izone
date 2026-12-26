package server

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Hopetree/izone/internal/store"
)

type seoMeta struct {
	Title       string
	PageTitle   string
	Description string
	Keywords    string
	Robots      string
	Canonical   string
	Image       string
	Type        string
	SiteName    string
	Published   string
	Modified    string
	Section     string
	Tags        []string
	JSONLD      []any
}

var seoTitleTagRE = regexp.MustCompile(`(?is)<title[^>]*>.*?</title>`)

func seoConfigString(cfg map[string]any, key string) string {
	v, ok := cfg[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

func seoConfigEnabled(cfg map[string]any, key string) bool {
	v, ok := cfg[key]
	if !ok || v == nil {
		return true
	}
	switch t := v.(type) {
	case bool:
		return t
	case float64:
		return t != 0
	case int:
		return t != 0
	case int64:
		return t != 0
	case string:
		s := strings.ToLower(strings.TrimSpace(t))
		if s == "" {
			return true
		}
		return s != "false" && s != "0"
	default:
		s := strings.ToLower(strings.TrimSpace(fmt.Sprint(t)))
		return s != "false" && s != "0"
	}
}

func seoJoinTitle(parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return strings.Join(out, "_")
}

func seoDocumentTitle(pageTitle, endTitle string) string {
	pageTitle = strings.TrimSpace(pageTitle)
	endTitle = strings.TrimSpace(endTitle)
	if pageTitle == "" {
		return endTitle
	}
	if endTitle == "" {
		return pageTitle
	}
	return pageTitle + "_" + endTitle
}

func seoAbsoluteURL(siteURL, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw
	}
	if strings.HasPrefix(raw, "//") {
		if strings.HasPrefix(siteURL, "https://") {
			return "https:" + raw
		}
		return "http:" + raw
	}
	if !strings.HasPrefix(raw, "/") {
		raw = "/" + raw
	}
	return siteURL + raw
}

func seoCanonicalURL(siteURL, path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return siteURL + path
}

func seoISO8601(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	loc := time.FixedZone("CST", 8*3600)
	if t, err := time.ParseInLocation("2006-01-02 15:04:05", value, loc); err == nil {
		return t.Format(time.RFC3339)
	}
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t.Format(time.RFC3339)
	}
	return value
}

func seoWebsiteJSONLD(siteURL, siteName, description string) map[string]any {
	root := strings.TrimRight(siteURL, "/") + "/"
	if siteURL == "" {
		root = "/"
	}
	doc := map[string]any{
		"@context":   "https://schema.org",
		"@type":      "WebSite",
		"name":       siteName,
		"url":        root,
		"inLanguage": "zh-CN",
	}
	if description != "" {
		doc["description"] = description
	}
	if siteURL != "" {
		doc["potentialAction"] = map[string]any{
			"@type": "SearchAction",
			"target": map[string]any{
				"@type":       "EntryPoint",
				"urlTemplate": siteURL + "/search/?q={search_term_string}",
			},
			"query-input": "required name=search_term_string",
		}
	}
	return doc
}

func seoWebsiteRef(siteURL, siteName string) map[string]any {
	ref := map[string]any{"@type": "WebSite"}
	if siteName != "" {
		ref["name"] = siteName
	}
	if siteURL != "" {
		ref["url"] = strings.TrimRight(siteURL, "/") + "/"
	}
	return ref
}

func seoCollectionJSONLD(siteURL, siteName, name, description, canonical string) map[string]any {
	doc := map[string]any{
		"@context":   "https://schema.org",
		"@type":      "CollectionPage",
		"name":       name,
		"inLanguage": "zh-CN",
	}
	if description != "" {
		doc["description"] = description
	}
	if canonical != "" {
		doc["url"] = canonical
	}
	if siteURL != "" {
		doc["isPartOf"] = seoWebsiteRef(siteURL, siteName)
	}
	return doc
}

func seoArticleJSONLD(siteURL, siteName, logoURL string, a *store.ArticleDetail, m seoMeta) map[string]any {
	doc := map[string]any{
		"@context":   "https://schema.org",
		"@type":      "BlogPosting",
		"headline":   a.Title,
		"inLanguage": "zh-CN",
	}
	if m.Description != "" {
		doc["description"] = m.Description
	}
	if m.Image != "" {
		doc["image"] = []string{m.Image}
	}
	if m.Published != "" {
		doc["datePublished"] = m.Published
	}
	if m.Modified != "" {
		doc["dateModified"] = m.Modified
	}
	if m.Canonical != "" {
		doc["url"] = m.Canonical
		doc["mainEntityOfPage"] = map[string]any{
			"@type": "WebPage",
			"@id":   m.Canonical,
		}
	}
	if m.Section != "" {
		doc["articleSection"] = m.Section
	}
	if len(m.Tags) > 0 {
		doc["keywords"] = strings.Join(m.Tags, ",")
	}
	authorName := strings.TrimSpace(a.AuthorName)
	if authorName == "" {
		authorName = siteName
	}
	if authorName != "" {
		doc["author"] = map[string]any{
			"@type": "Person",
			"name":  authorName,
		}
	}
	if siteName != "" {
		publisher := map[string]any{
			"@type": "Organization",
			"name":  siteName,
		}
		if logoURL != "" {
			publisher["logo"] = map[string]any{
				"@type": "ImageObject",
				"url":   logoURL,
			}
		}
		doc["publisher"] = publisher
	}
	if siteURL != "" {
		doc["isPartOf"] = seoWebsiteRef(siteURL, siteName)
	}
	return doc
}

// buildSEOMeta resolves route-level metadata and HTTP status for public SPA pages.
func (s *Server) buildSEOMeta(r *http.Request) (seoMeta, int) {
	cfg := s.siteConfig()
	siteURL := strings.TrimRight(seoConfigString(cfg, "site_url"), "/")
	endTitle := seoConfigString(cfg, "site_end_title")
	siteDesc := seoConfigString(cfg, "site_description")
	siteKeywords := seoConfigString(cfg, "site_keywords")
	siteName := seoConfigString(cfg, "site_logo_name")
	if siteName == "" {
		siteName = seoConfigString(cfg, "site_base_title")
	}
	if siteName == "" {
		siteName = "izone"
	}
	defaultImage := seoAbsoluteURL(siteURL, "/static/blog/img/brand-logo.png")

	base := func(pageTitle, desc, keywords string) seoMeta {
		pageTitle = strings.TrimSpace(pageTitle)
		if pageTitle == "" {
			pageTitle = siteName
		}
		desc = strings.TrimSpace(desc)
		if desc == "" {
			desc = siteDesc
		}
		keywords = strings.TrimSpace(keywords)
		if keywords == "" {
			keywords = siteKeywords
		}
		return seoMeta{
			Title:       seoDocumentTitle(pageTitle, endTitle),
			PageTitle:   pageTitle,
			Description: desc,
			Keywords:    keywords,
			Robots:      "index,follow",
			Image:       defaultImage,
			Type:        "website",
			SiteName:    siteName,
		}
	}
	canonical := func(path string) string {
		return seoCanonicalURL(siteURL, path)
	}
	websiteLD := func() map[string]any {
		return seoWebsiteJSONLD(siteURL, siteName, siteDesc)
	}
	notFound := func(pageTitle, desc string) (seoMeta, int) {
		m := base(pageTitle, desc, "")
		m.Robots = "noindex,follow"
		m.Canonical = ""
		m.JSONLD = nil
		return m, http.StatusNotFound
	}
	serverError := func() (seoMeta, int) {
		m := base("服务暂时不可用", "页面暂时无法访问，请稍后重试。", "")
		m.Robots = "noindex,nofollow"
		m.Canonical = ""
		m.JSONLD = nil
		return m, http.StatusInternalServerError
	}
	articleMeta := func(a *store.ArticleDetail, subjectRoute bool) seoMeta {
		categoryName := ""
		if a.Category != nil {
			categoryName = a.Category.Name
		}
		label := seoJoinTitle(a.Title, categoryName)
		if subjectRoute {
			label = seoJoinTitle(a.Title, a.TopicName)
		}
		tags := make([]string, 0, len(a.Tags))
		for _, tag := range a.Tags {
			if name := strings.TrimSpace(tag.Name); name != "" {
				tags = append(tags, name)
			}
		}
		m := base(label, a.Summary, strings.Join(tags, ","))
		path := a.URL
		if path == "" {
			if a.TopicID != nil && *a.TopicID > 0 {
				path = "/subject/article/" + a.Slug + "/"
			} else {
				path = "/article/" + a.Slug + "/"
			}
		}
		m.Canonical = canonical(path)
		m.Type = "article"
		if img := seoAbsoluteURL(siteURL, a.ImgLink); img != "" {
			m.Image = img
		}
		m.Published = seoISO8601(a.CreatedAt)
		m.Modified = seoISO8601(a.UpdatedAt)
		if m.Modified == "" {
			m.Modified = m.Published
		}
		m.Section = categoryName
		m.Tags = tags
		m.JSONLD = []any{
			websiteLD(),
			seoArticleJSONLD(siteURL, siteName, defaultImage, a, m),
		}
		return m
	}

	cleanPath := strings.Trim(r.URL.Path, "/")
	var segs []string
	if cleanPath != "" {
		segs = strings.Split(cleanPath, "/")
	}
	if len(segs) == 0 {
		baseTitle := seoConfigString(cfg, "site_base_title")
		if baseTitle == "" {
			baseTitle = siteName
		}
		m := base(baseTitle, "", "")
		m.Canonical = canonical("/")
		m.JSONLD = []any{websiteLD()}
		return m, http.StatusOK
	}

	if len(segs) == 1 {
		switch segs[0] {
		case "subject":
			m := base("专题", "专题文章列表", "专题,专栏,系列文章")
			m.Canonical = canonical("/subject/")
			m.JSONLD = []any{websiteLD(), seoCollectionJSONLD(siteURL, siteName, m.PageTitle, m.Description, m.Canonical)}
			return m, http.StatusOK
		case "tags":
			m := base("标签云", "按使用热度浏览全部文章标签，支持按标签名称或描述搜索", "标签云,文章标签,tags")
			m.Canonical = canonical("/tags/")
			m.JSONLD = []any{websiteLD(), seoCollectionJSONLD(siteURL, siteName, m.PageTitle, m.Description, m.Canonical)}
			return m, http.StatusOK
		case "archive":
			m := base("博客归档，浏览网站所有文章", "博客归档，按照年份、月份对整站文章进行归档排序", "博客归档")
			m.Canonical = canonical("/archive/")
			m.JSONLD = []any{websiteLD(), seoCollectionJSONLD(siteURL, siteName, m.PageTitle, m.Description, m.Canonical)}
			return m, http.StatusOK
		case "friend":
			m := base("友情链接，申请友联", "友情链接页面，欢迎交换友链", "friend页面,友情链接,申请友联")
			m.Canonical = canonical("/friend/")
			m.JSONLD = []any{websiteLD(), seoCollectionJSONLD(siteURL, siteName, m.PageTitle, m.Description, m.Canonical)}
			return m, http.StatusOK
		case "about":
			m := base("关于网站，网站及博主介绍", "本网站是一个个人技术博客，本着学习和分享的精神，记录编程与运维实践。", "网站About页面,关于网站,关于博主,关于站长")
			m.Canonical = canonical("/about/")
			m.JSONLD = []any{websiteLD()}
			return m, http.StatusOK
		case "note":
			m := base("我的笔记", "我的笔记，记录一些工作中或个人用到的技巧", "笔记,note,常用命令")
			m.Canonical = canonical("/note/")
			m.JSONLD = []any{websiteLD(), seoCollectionJSONLD(siteURL, siteName, m.PageTitle, m.Description, m.Canonical)}
			return m, http.StatusOK
		case "search":
			m := base("文章搜索", "文章搜索，网站全文搜索功能", "全文搜索")
			m.Robots = "noindex,follow"
			m.Canonical = canonical("/search/")
			m.JSONLD = []any{websiteLD()}
			return m, http.StatusOK
		case "evolution":
			enabled := seoConfigEnabled(cfg, "site_evolution_enabled")
			m := base("模型进化史", "记录不同时间、不同输出平台与不同模型生成的单文件 HTML 作品，支持在线打开对比模型能力与同题表现", "大模型,模型进化史,HTML,AI Demo,DeepSeek")
			m.Canonical = canonical("/evolution/")
			if enabled {
				m.JSONLD = []any{websiteLD(), seoCollectionJSONLD(siteURL, siteName, m.PageTitle, m.Description, m.Canonical)}
			} else {
				m.Robots = "noindex,follow"
			}
			return m, http.StatusOK
		case "nav":
			enabled := seoConfigEnabled(cfg, "site_nav_enabled")
			m := base("导航", "常用网站、工具与文档的统一入口", "导航,常用网站,工具导航,书签")
			m.Canonical = canonical("/nav/")
			if enabled {
				m.JSONLD = []any{websiteLD(), seoCollectionJSONLD(siteURL, siteName, m.PageTitle, m.Description, m.Canonical)}
			} else {
				m.Robots = "noindex,follow"
			}
			return m, http.StatusOK
		default:
			return notFound("404 - 页面不存在", "你访问的页面不存在或已被移除")
		}
	}

	if len(segs) == 2 {
		switch segs[0] {
		case "article":
			if segs[1] == "" {
				return notFound("文章不存在或已删除", "这篇文章可能已被删除、移至草稿，或者链接中的地址有误。")
			}
			if s.store == nil {
				return serverError()
			}
			a, err := s.store.GetArticleBySlug(segs[1], false)
			if err != nil {
				return serverError()
			}
			if a == nil {
				return notFound("文章不存在或已删除", "这篇文章可能已被删除、移至草稿，或者链接中的地址有误。")
			}
			return articleMeta(a, false), http.StatusOK
		case "category":
			if segs[1] == "" {
				return notFound("分类不存在或已删除", "这个文章分类可能已被删除，或者链接地址有误。")
			}
			if s.store == nil {
				return serverError()
			}
			cat, err := s.store.GetCategoryBySlug(segs[1])
			if err != nil {
				return serverError()
			}
			if cat == nil {
				return notFound("分类不存在或已删除", "这个文章分类可能已被删除，或者链接地址有误。")
			}
			m := base(seoJoinTitle(cat.Name, "文章分类"), cat.Description, cat.Name)
			m.Canonical = canonical("/category/" + cat.Slug + "/")
			m.JSONLD = []any{websiteLD(), seoCollectionJSONLD(siteURL, siteName, m.PageTitle, m.Description, m.Canonical)}
			return m, http.StatusOK
		case "tag":
			if segs[1] == "" {
				return notFound("标签不存在或已删除", "这个文章标签可能已被删除，或者链接地址有误。")
			}
			if s.store == nil {
				return serverError()
			}
			tag, err := s.store.GetTagBySlug(segs[1])
			if err != nil {
				return serverError()
			}
			if tag == nil {
				return notFound("标签不存在或已删除", "这个文章标签可能已被删除，或者链接地址有误。")
			}
			m := base(seoJoinTitle(tag.Name, "文章标签"), tag.Description, tag.Name)
			m.Canonical = canonical("/tag/" + tag.Slug + "/")
			m.JSONLD = []any{websiteLD(), seoCollectionJSONLD(siteURL, siteName, m.PageTitle, m.Description, m.Canonical)}
			return m, http.StatusOK
		case "subject":
			id, err := strconv.ParseInt(segs[1], 10, 64)
			if err != nil || id <= 0 {
				return notFound("专题不存在或已删除", "这个专题可能已被删除，或者链接地址有误。")
			}
			if s.store == nil {
				return serverError()
			}
			sub, err := s.store.GetSubject(id)
			if err != nil {
				return serverError()
			}
			if sub == nil {
				return notFound("专题不存在或已删除", "这个专题可能已被删除，或者链接地址有误。")
			}
			m := base(seoJoinTitle(sub.Name, "专题"), sub.Description, sub.Name)
			m.Canonical = canonical("/subject/" + strconv.FormatInt(sub.ID, 10) + "/")
			if img := seoAbsoluteURL(siteURL, sub.CoverImage); img != "" {
				m.Image = img
			}
			m.JSONLD = []any{websiteLD(), seoCollectionJSONLD(siteURL, siteName, m.PageTitle, m.Description, m.Canonical)}
			return m, http.StatusOK
		case "friend":
			if segs[1] == "add" {
				m := base("友情链接，申请友联", "申请友情链接", "friend页面,友情链接,申请友联")
				m.Robots = "noindex,follow"
				m.Canonical = canonical("/friend/add/")
				return m, http.StatusOK
			}
		}
		return notFound("404 - 页面不存在", "你访问的页面不存在或已被移除")
	}

	if len(segs) == 3 && segs[0] == "subject" && segs[1] == "article" && segs[2] != "" {
		if s.store == nil {
			return serverError()
		}
		a, err := s.store.GetArticleBySlug(segs[2], false)
		if err != nil {
			return serverError()
		}
		if a == nil {
			return notFound("文章不存在或已删除", "这篇专题文章可能已被删除、移至草稿，或者链接中的地址有误。")
		}
		return articleMeta(a, true), http.StatusOK
	}

	return notFound("404 - 页面不存在", "你访问的页面不存在或已被移除")
}

func (m seoMeta) headHTML() string {
	var b strings.Builder
	addMeta := func(attr, key, value string) {
		if strings.TrimSpace(value) == "" {
			return
		}
		fmt.Fprintf(&b, "    <meta %s=\"%s\" content=\"%s\" />\n", attr, key, html.EscapeString(value))
	}
	addMeta("name", "description", m.Description)
	addMeta("name", "keywords", m.Keywords)
	addMeta("name", "robots", m.Robots)
	if m.Canonical != "" {
		fmt.Fprintf(&b, "    <link rel=\"canonical\" href=\"%s\" />\n", html.EscapeString(m.Canonical))
	}
	ogTitle := m.PageTitle
	if ogTitle == "" {
		ogTitle = m.Title
	}
	addMeta("property", "og:locale", "zh_CN")
	addMeta("property", "og:site_name", m.SiteName)
	addMeta("property", "og:type", m.Type)
	addMeta("property", "og:title", ogTitle)
	addMeta("property", "og:description", m.Description)
	addMeta("property", "og:url", m.Canonical)
	addMeta("property", "og:image", m.Image)
	if m.Type == "article" {
		addMeta("property", "article:published_time", m.Published)
		addMeta("property", "article:modified_time", m.Modified)
		addMeta("property", "article:section", m.Section)
		for _, tag := range m.Tags {
			addMeta("property", "article:tag", tag)
		}
	}
	card := "summary_large_image"
	if m.Image == "" {
		card = "summary"
	}
	addMeta("name", "twitter:card", card)
	addMeta("name", "twitter:title", ogTitle)
	addMeta("name", "twitter:description", m.Description)
	addMeta("name", "twitter:image", m.Image)
	for _, ld := range m.JSONLD {
		data, err := json.Marshal(ld)
		if err != nil || len(data) == 0 {
			continue
		}
		fmt.Fprintf(&b, "    <script type=\"application/ld+json\">%s</script>\n", data)
	}
	return b.String()
}

func renderSEOIndex(index string, m seoMeta) string {
	title := strings.TrimSpace(m.Title)
	if title == "" {
		title = "izone"
	}
	titleTag := "<title>" + html.EscapeString(title) + "</title>"
	head := m.headHTML()
	if seoTitleTagRE.MatchString(index) {
		index = seoTitleTagRE.ReplaceAllStringFunc(index, func(string) string {
			return titleTag
		})
	} else {
		head = "    " + titleTag + "\n" + head
	}
	lower := strings.ToLower(index)
	if idx := strings.Index(lower, "</head>"); idx >= 0 {
		index = index[:idx] + head + index[idx:]
	}
	return index
}
