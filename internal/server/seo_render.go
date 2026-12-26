package server

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Hopetree/izone/internal/markdown"
	"github.com/Hopetree/izone/internal/store"
)

// Only known crawler/social/AI user agents receive server-rendered HTML.
// Normal browsers always keep the existing Vue SPA experience.
var seoCrawlerUAMarkers = []string{
	"googlebot", "google-inspectiontool", "storebot-google", "googleother", "adsbot-google", "google-extended",
	"bingbot", "bingpreview", "msnbot", "adidxbot",
	"baiduspider", "sogou web spider", "sogou inst spider", "sogou spider",
	"360spider", "haosouspider", "yisouspider", "bytespider",
	"duckduckbot", "yandexbot", "applebot", "slurp", "exabot", "seznambot",
	"mj12bot", "ahrefsbot", "semrushbot", "dotbot", "petalbot",
	"meta-webindexer", "meta-externalagent",
	"twitterbot", "facebookexternalhit", "facebookcatalog", "facebot",
	"telegrambot", "whatsapp", "slackbot", "slack-imgproxy", "linkedinbot",
	"discordbot", "pinterestbot", "redditbot", "embedly", "quora link preview",
	"vkshare", "skypeuripreview", "line-poker", "kakaotalk-scrap", "yeti/", "daumoa", "naver",
	"gptbot", "oai-searchbot", "oai-adsbot", "chatgpt-user", "claudebot", "claude-user",
	"claude-searchbot", "perplexitybot", "perplexity-user", "ccbot",
	"anthropic-ai", "cohere-ai", "amazonbot", "mistralai-user", "youbot",
	"shapbot", "exasearchbot", "keenablebot", "serankingbacklinksbot",
	"mirendilbot", "dataforseobot", "elevenlabscrawler",
	"heritrix", "archivecrawler", "crawl-frontier-feed",
	"seojuice-searchbot", "kweluxbot", "nvidiabot",
}

// Generic crawler-token fallback catches new bot families not yet listed above.
var seoCrawlerTokenRE = regexp.MustCompile(`(?i)(?:bot|spider|crawler|crawl|slurp|indexer|fetcher|scraper)(?:[/\s;),]|$)`)

// Device brands containing "bot" that belong to real browsers, not crawlers.
var seoBrowserFalsePositiveTokens = []string{"cubot"}

func isSEOCrawlerUA(ua string) bool {
	ua = strings.ToLower(strings.TrimSpace(ua))
	if ua == "" {
		return false
	}
	for _, marker := range seoCrawlerUAMarkers {
		if strings.Contains(ua, marker) {
			return true
		}
	}
	for _, token := range seoBrowserFalsePositiveTokens {
		if strings.Contains(ua, token) {
			return false
		}
	}
	return seoCrawlerTokenRE.MatchString(ua)
}

type crawlerNavItem struct {
	Name        string
	URL         string
	Description string
}

type crawlerLayoutData struct {
	Title    string
	SiteName string
	Head     template.HTML
	Nav      []crawlerNavItem
	Content  template.HTML
	Year     int
}

type crawlerListArticle struct {
	Title        string
	URL          string
	Summary      string
	Date         string
	CategoryName string
	CategoryURL  string
}

type crawlerListData struct {
	Heading     string
	Description string
	Articles    []crawlerListArticle
}

type crawlerTagItem struct {
	Name        string
	URL         string
	Description string
	Count       int
}

type crawlerTagListData struct {
	Tags []crawlerTagItem
}

type crawlerSubjectItem struct {
	Name         string
	URL          string
	Description  string
	ArticleCount int
}

type crawlerSubjectListData struct {
	Subjects []crawlerSubjectItem
}

type crawlerTopicGroup struct {
	Name     string
	Articles []crawlerListArticle
}

type crawlerSubjectDetailData struct {
	Subject crawlerSubjectItem
	Topics  []crawlerTopicGroup
}

type crawlerTagLink struct {
	Name string
	URL  string
}

type crawlerArticleData struct {
	Title        string
	Published    string
	Modified     string
	Author       string
	Views        int
	CoverImage   string
	CategoryName string
	CategoryURL  string
	SubjectName  string
	SubjectURL   string
	TopicName    string
	Tags         []crawlerTagLink
	BodyHTML     template.HTML
	TOC          template.HTML
	Prev         *store.ArticleNav
	Next         *store.ArticleNav
}

type crawlerNoteItem struct {
	Title       string
	CreatedAt   string
	Tags        []string
	ContentHTML template.HTML
}

type crawlerNoteListData struct {
	Notes []crawlerNoteItem
}

type crawlerAboutData struct {
	BodyHTML template.HTML
}

type crawlerFriendItem struct {
	Name        string
	Description string
	Link        string
	HomeURL     string
}

type crawlerFriendData struct {
	Items  []crawlerFriendItem
	Hidden []crawlerFriendItem
}

type crawlerNavGroup struct {
	Name        string
	Description string
	Links       []crawlerNavItem
}

type crawlerNavPageData struct {
	Groups []crawlerNavGroup
}

type crawlerEvolutionItem struct {
	Title       string
	URL         string
	WorkDate    string
	Platform    string
	Model       string
	Description string
}

type crawlerEvolutionData struct {
	Works []crawlerEvolutionItem
}

const crawlerPageTemplates = `{{define "layout"}}<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
{{.Head}}
<meta name="referrer" content="origin">
<style>
body{margin:0;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif;line-height:1.75;color:#1f2937;background:#f8fafc}
a{color:#2563eb;text-decoration:none}a:hover{text-decoration:underline}
.container{max-width:960px;margin:0 auto;padding:0 20px}
.site-header{background:#fff;border-bottom:1px solid #e5e7eb}
.site-header .container{display:flex;flex-wrap:wrap;gap:10px 24px;align-items:center;padding-top:14px;padding-bottom:14px}
.brand{font-weight:700;font-size:18px;color:#111827}
.site-header nav{display:flex;flex-wrap:wrap;gap:8px 14px;font-size:14px}
main{padding:28px 0 44px}
.article-card,.post-card,.note{background:#fff;border:1px solid #e5e7eb;border-radius:10px;padding:18px 20px;margin:0 0 16px}
h1{font-size:28px;line-height:1.35;margin:8px 0 16px}
h2{font-size:20px;margin:18px 0 8px}
.meta{color:#6b7280;font-size:13px;margin:6px 0}
.summary{color:#374151;margin:8px 0 0}
.prose img{max-width:100%;height:auto;border-radius:8px}
.prose pre{overflow-x:auto;background:#0f172a;color:#e2e8f0;padding:12px;border-radius:8px}
.prose code{background:#f1f5f9;padding:1px 4px;border-radius:4px}
.prose pre code{background:none;padding:0}
.cover{max-width:100%;height:auto;border-radius:10px;margin:12px 0}
.toc{background:#fff;border:1px solid #e5e7eb;border-radius:10px;padding:14px 18px;margin-top:20px}
.tags a{margin-right:10px}
.pager{display:flex;justify-content:space-between;gap:16px;margin:20px 0;flex-wrap:wrap}
.breadcrumb{font-size:13px;color:#6b7280;margin-bottom:12px}
.site-footer{border-top:1px solid #e5e7eb;background:#fff;padding:18px 0;color:#6b7280;font-size:13px}
ul{padding-left:20px}
</style>
</head>
<body>
<header class="site-header">
  <div class="container">
    <a class="brand" href="/">{{.SiteName}}</a>
    <nav aria-label="站点导航">
      {{range .Nav}}<a href="{{.URL}}">{{.Name}}</a>{{end}}
    </nav>
  </div>
</header>
<main class="container">
{{.Content}}
</main>
<footer class="site-footer">
  <div class="container">
    <p><a href="/">首页</a> · <a href="/sitemap.xml">站点地图</a> · <a href="/feed/">RSS 订阅</a></p>
    <p>© {{.Year}} {{.SiteName}}</p>
  </div>
</footer>
</body>
</html>{{end}}

{{define "list"}}<header class="page-head">
  <h1>{{.Heading}}</h1>
  {{if .Description}}<p>{{.Description}}</p>{{end}}
</header>
{{if .Articles}}<section class="post-list">
  {{range .Articles}}<article class="post-card">
    <h2><a href="{{.URL}}">{{.Title}}</a></h2>
    <p class="meta">{{if .Date}}{{.Date}}{{end}}{{if .CategoryName}} · <a href="{{.CategoryURL}}">{{.CategoryName}}</a>{{end}}</p>
    {{if .Summary}}<p class="summary">{{.Summary}}</p>{{end}}
  </article>{{end}}
</section>{{else}}<p class="empty">暂无文章</p>{{end}}{{end}}

{{define "article"}}<nav class="breadcrumb" aria-label="面包屑">
  <a href="/">首页</a>{{if .CategoryName}} / <a href="{{.CategoryURL}}">{{.CategoryName}}</a>{{end}}{{if .SubjectName}} / <a href="{{.SubjectURL}}">{{.SubjectName}}</a>{{end}} / <span>{{.Title}}</span>
</nav>
<article class="article-card">
  <header>
    <h1>{{.Title}}</h1>
    <p class="meta">发表于 {{.Published}}{{if .Modified}} · 更新于 {{.Modified}}{{end}} · 阅读 {{.Views}}{{if .Author}} · 作者 {{.Author}}{{end}}</p>
  </header>
  {{if .CoverImage}}<img class="cover" src="{{.CoverImage}}" alt="{{.Title}}" />{{end}}
  <div class="article-body prose">{{.BodyHTML}}</div>
  {{if .TOC}}<aside class="toc"><h2>本文大纲</h2>{{.TOC}}</aside>{{end}}
  {{if .Tags}}<footer class="tags"><p class="meta">标签：{{range .Tags}}<a href="{{.URL}}">#{{.Name}}</a>{{end}}</p></footer>{{end}}
</article>
<nav class="pager" aria-label="上一篇 / 下一篇">
  {{if .Prev}}<a href="{{.Prev.URL}}" rel="prev">上一篇：{{.Prev.Title}}</a>{{end}}
  {{if .Next}}<a href="{{.Next.URL}}" rel="next">下一篇：{{.Next.Title}}</a>{{end}}
</nav>{{end}}

{{define "subject_list"}}<header class="page-head">
  <h1>专题</h1>
  <p>专题文章列表</p>
</header>
{{if .Subjects}}{{range .Subjects}}<article class="post-card">
  <h2><a href="{{.URL}}">{{.Name}}</a></h2>
  {{if .Description}}<p class="summary">{{.Description}}</p>{{end}}
  <p class="meta">{{.ArticleCount}} 篇文章</p>
</article>{{end}}{{else}}<p class="empty">暂无专题</p>{{end}}{{end}}

{{define "subject_detail"}}<nav class="breadcrumb" aria-label="面包屑">
  <a href="/">首页</a> / <a href="/subject/">专题</a> / <span>{{.Subject.Name}}</span>
</nav>
<header class="page-head">
  <h1>{{.Subject.Name}}</h1>
  {{if .Subject.Description}}<p>{{.Subject.Description}}</p>{{end}}
  <p class="meta">{{.Subject.ArticleCount}} 篇文章</p>
</header>
{{range .Topics}}<section class="topic-group">
  <h2>{{.Name}}</h2>
  <ul>{{range .Articles}}<li><a href="{{.URL}}">{{.Title}}</a>{{if .Summary}} — {{.Summary}}{{end}}</li>{{end}}</ul>
</section>{{end}}{{end}}

{{define "tags"}}<header class="page-head">
  <h1>标签云</h1>
  <p>按使用热度浏览全部文章标签，支持按标签名称或描述搜索</p>
</header>
{{if .Tags}}<ul class="tag-list">{{range .Tags}}<li><a href="{{.URL}}">{{.Name}}</a>（{{.Count}} 篇）{{if .Description}} - {{.Description}}{{end}}</li>{{end}}</ul>{{else}}<p class="empty">暂无标签</p>{{end}}{{end}}

{{define "notes"}}<header class="page-head">
  <h1>我的笔记</h1>
  <p>我的笔记，记录一些工作中或个人用到的技巧</p>
</header>
{{if .Notes}}{{range .Notes}}<article class="note">
  <h2>{{.Title}}</h2>
  <p class="meta">{{.CreatedAt}}</p>
  {{if .Tags}}<p class="meta">{{range .Tags}}#{{.}} {{end}}</p>{{end}}
  <div class="prose">{{.ContentHTML}}</div>
</article>{{end}}{{else}}<p class="empty">暂无笔记</p>{{end}}{{end}}

{{define "about"}}<header class="page-head">
  <h1>关于本站</h1>
</header>
<div class="article-card prose">{{.BodyHTML}}</div>{{end}}

{{define "friend"}}<header class="page-head">
  <h1>友情链接</h1>
</header>
{{if .Items}}<ul class="friend-list">{{range .Items}}<li><a href="{{.Link}}" target="_blank" rel="noopener">{{.Name}}</a>{{if .Description}} - {{.Description}}{{end}}</li>{{end}}</ul>{{else}}<p class="empty">暂无友链</p>{{end}}
{{if .Hidden}}<h2>失联友链</h2>
<ul>{{range .Hidden}}<li>{{if .HomeURL}}<a href="{{.HomeURL}}" target="_blank" rel="noopener">{{.Name}}</a>{{else}}{{.Name}}{{end}}{{if .Description}} - {{.Description}}{{end}}</li>{{end}}</ul>{{end}}{{end}}

{{define "nav"}}<header class="page-head">
  <h1>导航</h1>
  <p>常用网站、工具与文档的统一入口</p>
</header>
{{if .Groups}}{{range .Groups}}<section class="nav-group">
  <h2>{{.Name}}</h2>
  {{if .Description}}<p>{{.Description}}</p>{{end}}
  <ul>{{range .Links}}<li><a href="{{.URL}}" target="_blank" rel="noopener">{{.Name}}</a>{{if .Description}} - {{.Description}}{{end}}</li>{{end}}</ul>
</section>{{end}}{{else}}<p class="empty">暂无导航站点</p>{{end}}{{end}}

{{define "evolution"}}<header class="page-head">
  <h1>模型进化史</h1>
  <p>记录不同时间、不同输出平台与不同模型生成的单文件 HTML 作品，支持在线打开对比模型能力与同题表现</p>
</header>
{{if .Works}}{{range .Works}}<article class="post-card">
  <h2><a href="{{.URL}}">{{.Title}}</a></h2>
  <p class="meta">{{.WorkDate}}{{if .Platform}} · {{.Platform}}{{end}}{{if .Model}} · {{.Model}}{{end}}</p>
  {{if .Description}}<p class="summary">{{.Description}}</p>{{end}}
</article>{{end}}{{else}}<p class="empty">暂无作品</p>{{end}}{{end}}`

var crawlerTemplates = template.Must(template.New("crawler").Parse(crawlerPageTemplates))

func crawlerShortDate(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 10 {
		return value[:10]
	}
	return value
}

func crawlerNavItems(cfg map[string]any) []crawlerNavItem {
	items := []crawlerNavItem{
		{Name: "首页", URL: "/"},
		{Name: "专题", URL: "/subject/"},
		{Name: "归档", URL: "/archive/"},
		{Name: "标签", URL: "/tags/"},
		{Name: "便签笔记", URL: "/note/"},
	}
	if seoConfigEnabled(cfg, "site_evolution_enabled") {
		items = append(items, crawlerNavItem{Name: "模型进化史", URL: "/evolution/"})
	}
	if seoConfigEnabled(cfg, "site_nav_enabled") {
		items = append(items, crawlerNavItem{Name: "导航", URL: "/nav/"})
	}
	items = append(items,
		crawlerNavItem{Name: "友情链接", URL: "/friend/"},
		crawlerNavItem{Name: "关于", URL: "/about/"},
	)
	return items
}

func crawlerListArticles(cards []store.ArticleCard) []crawlerListArticle {
	out := make([]crawlerListArticle, 0, len(cards))
	for _, card := range cards {
		url := card.URL
		if url == "" {
			if card.TopicID != nil && *card.TopicID > 0 {
				url = "/subject/article/" + card.Slug + "/"
			} else {
				url = "/article/" + card.Slug + "/"
			}
		}
		item := crawlerListArticle{
			Title:   card.Title,
			URL:     url,
			Summary: card.Summary,
			Date:    crawlerShortDate(card.CreatedAt),
		}
		if card.Category != nil {
			item.CategoryName = card.Category.Name
			item.CategoryURL = "/category/" + card.Category.Slug + "/"
		}
		out = append(out, item)
	}
	return out
}

func renderCrawlerLayout(meta seoMeta, siteName string, nav []crawlerNavItem, contentName string, data any) ([]byte, bool) {
	var content bytes.Buffer
	if err := crawlerTemplates.ExecuteTemplate(&content, contentName, data); err != nil {
		log.Printf("render crawler content %s failed: %v", contentName, err)
		return nil, false
	}
	var page bytes.Buffer
	layout := crawlerLayoutData{
		Title:    meta.Title,
		SiteName: siteName,
		Head:     template.HTML(meta.headHTML()),
		Nav:      nav,
		Content:  template.HTML(content.String()),
		Year:     time.Now().Year(),
	}
	if err := crawlerTemplates.ExecuteTemplate(&page, "layout", layout); err != nil {
		log.Printf("render crawler layout failed: %v", err)
		return nil, false
	}
	return page.Bytes(), true
}

func writeHTMLResponse(w http.ResponseWriter, r *http.Request, body []byte, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Vary", "User-Agent")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	if r.Method == http.MethodHead {
		// Mark written so Gin does not append its default 404 body for HEAD requests.
		_, _ = w.Write(nil)
		return
	}
	_, _ = w.Write(body)
}

func (s *Server) crawlerArticleData(a *store.ArticleDetail, siteURL string) crawlerArticleData {
	md := s.renderArticle(a)
	item := crawlerArticleData{
		Title:     a.Title,
		Published: crawlerShortDate(a.CreatedAt),
		Modified:  crawlerShortDate(a.UpdatedAt),
		Author:    a.AuthorName,
		Views:     a.Views,
		BodyHTML:  template.HTML(md.body),
		TOC:       template.HTML(md.toc),
		Prev:      a.Prev,
		Next:      a.Next,
		TopicName: a.TopicName,
	}
	if a.Category != nil {
		item.CategoryName = a.Category.Name
		item.CategoryURL = "/category/" + a.Category.Slug + "/"
	}
	if a.SubjectID != nil && *a.SubjectID > 0 {
		item.SubjectName = a.SubjectName
		item.SubjectURL = "/subject/" + strconv.FormatInt(*a.SubjectID, 10) + "/"
	}
	if strings.TrimSpace(a.ImgLink) != "" {
		item.CoverImage = seoAbsoluteURL(siteURL, a.ImgLink)
	}
	for _, tag := range a.Tags {
		item.Tags = append(item.Tags, crawlerTagLink{
			Name: tag.Name,
			URL:  "/tag/" + tag.Slug + "/",
		})
	}
	return item
}

// renderCrawlerPage renders full server-side content for known crawlers only.
func (s *Server) renderCrawlerPage(r *http.Request, meta seoMeta) ([]byte, bool) {
	if s.store == nil {
		return nil, false
	}
	cfg := s.siteConfig()
	siteName := seoConfigString(cfg, "site_logo_name")
	if siteName == "" {
		siteName = seoConfigString(cfg, "site_base_title")
	}
	if siteName == "" {
		siteName = "izone"
	}
	siteURL := strings.TrimRight(seoConfigString(cfg, "site_url"), "/")
	nav := crawlerNavItems(cfg)
	page := func(name string, data any) ([]byte, bool) {
		return renderCrawlerLayout(meta, siteName, nav, name, data)
	}

	cleanPath := strings.Trim(r.URL.Path, "/")
	var segs []string
	if cleanPath != "" {
		segs = strings.Split(cleanPath, "/")
	}
	if len(segs) == 0 {
		res, err := s.store.ListArticles(store.ListParams{Page: 1, PageSize: 50, Sort: store.SortTop})
		if err != nil {
			return nil, false
		}
		heading := seoConfigString(cfg, "site_base_title")
		if heading == "" {
			heading = siteName
		}
		return page("list", crawlerListData{
			Heading:     heading,
			Description: seoConfigString(cfg, "site_description"),
			Articles:    crawlerListArticles(res.Items),
		})
	}

	if len(segs) == 1 {
		switch segs[0] {
		case "subject":
			subs, err := s.store.ListSubjects(true)
			if err != nil {
				return nil, false
			}
			items := make([]crawlerSubjectItem, 0, len(subs))
			for _, sub := range subs {
				items = append(items, crawlerSubjectItem{
					Name:         sub.Name,
					URL:          "/subject/" + strconv.FormatInt(sub.ID, 10) + "/",
					Description:  sub.Description,
					ArticleCount: sub.ArticleCount,
				})
			}
			return page("subject_list", crawlerSubjectListData{Subjects: items})
		case "tags":
			tags, err := s.store.ListTags(true, 0)
			if err != nil {
				return nil, false
			}
			items := make([]crawlerTagItem, 0, len(tags))
			for _, tag := range tags {
				items = append(items, crawlerTagItem{
					Name:        tag.Name,
					URL:         "/tag/" + tag.Slug + "/",
					Description: tag.Description,
					Count:       tag.TotalNum,
				})
			}
			return page("tags", crawlerTagListData{Tags: items})
		case "archive":
			res, err := s.store.ListArticles(store.ListParams{Page: 1, PageSize: 200, Sort: store.SortTime})
			if err != nil {
				return nil, false
			}
			return page("list", crawlerListData{
				Heading:     "博客归档",
				Description: "博客归档，按照年份、月份对整站文章进行归档排序",
				Articles:    crawlerListArticles(res.Items),
			})
		case "about":
			raw, _, err := s.store.AboutBlog()
			if err != nil {
				return nil, false
			}
			if strings.TrimSpace(raw) == "" {
				github := strings.TrimSpace(s.cfg.SiteGithub)
				raw = fmt.Sprintf("<ul><li>作者 Github 地址：<a href=\"%s\">%s</a></li></ul>", html.EscapeString(github), html.EscapeString(github))
			}
			md := markdown.Render(raw)
			return page("about", crawlerAboutData{BodyHTML: template.HTML(md.HTML)})
		case "note":
			notes, err := s.store.ListNotes(false)
			if err != nil {
				return nil, false
			}
			items := make([]crawlerNoteItem, 0, len(notes))
			for _, n := range notes {
				md := markdown.Render(n.Content)
				items = append(items, crawlerNoteItem{
					Title:       n.Title,
					CreatedAt:   crawlerShortDate(n.CreatedAt),
					Tags:        n.Tags,
					ContentHTML: template.HTML(md.HTML),
				})
			}
			return page("notes", crawlerNoteListData{Notes: items})
		case "friend":
			shown, hidden, err := s.store.ListFriendLinksPublic()
			if err != nil {
				return nil, false
			}
			toItems := func(links []store.FriendLink) []crawlerFriendItem {
				out := make([]crawlerFriendItem, 0, len(links))
				for _, f := range links {
					out = append(out, crawlerFriendItem{
						Name:        f.Name,
						Description: f.Description,
						Link:        f.Link,
						HomeURL:     f.HomeURL,
					})
				}
				return out
			}
			return page("friend", crawlerFriendData{Items: toItems(shown), Hidden: toItems(hidden)})
		case "nav":
			if !seoConfigEnabled(cfg, "site_nav_enabled") {
				return nil, false
			}
			data, err := s.store.Navigation()
			if err != nil {
				return nil, false
			}
			groups := make([]crawlerNavGroup, 0, len(data.Categories))
			for _, cat := range data.Categories {
				group := crawlerNavGroup{Name: cat.Name, Description: cat.Description}
				for _, l := range cat.Links {
					if !l.IsShow {
						continue
					}
					group.Links = append(group.Links, crawlerNavItem{Name: l.Name, URL: l.URL, Description: l.Description})
				}
				if len(group.Links) > 0 {
					groups = append(groups, group)
				}
			}
			return page("nav", crawlerNavPageData{Groups: groups})
		case "evolution":
			if !seoConfigEnabled(cfg, "site_evolution_enabled") {
				return nil, false
			}
			works, err := s.store.ListEvolutionWorks()
			if err != nil {
				return nil, false
			}
			items := make([]crawlerEvolutionItem, 0, len(works))
			for _, w := range works {
				items = append(items, crawlerEvolutionItem{
					Title:       w.Title,
					URL:         "/evolution/" + w.Slug + "/",
					WorkDate:    w.WorkDate,
					Platform:    w.Platform,
					Model:       w.Model,
					Description: w.Description,
				})
			}
			return page("evolution", crawlerEvolutionData{Works: items})
		default:
			return nil, false
		}
	}

	if len(segs) == 2 {
		switch segs[0] {
		case "article":
			if segs[1] == "" {
				return nil, false
			}
			a, err := s.store.GetArticleBySlug(segs[1], false)
			if err != nil || a == nil {
				return nil, false
			}
			return page("article", s.crawlerArticleData(a, siteURL))
		case "category":
			if segs[1] == "" {
				return nil, false
			}
			cat, err := s.store.GetCategoryBySlug(segs[1])
			if err != nil || cat == nil {
				return nil, false
			}
			res, err := s.store.ListArticles(store.ListParams{Page: 1, PageSize: 50, Sort: store.SortTime, CategoryID: cat.ID})
			if err != nil {
				return nil, false
			}
			return page("list", crawlerListData{
				Heading:     cat.Name + "_文章分类",
				Description: cat.Description,
				Articles:    crawlerListArticles(res.Items),
			})
		case "tag":
			if segs[1] == "" {
				return nil, false
			}
			tag, err := s.store.GetTagBySlug(segs[1])
			if err != nil || tag == nil {
				return nil, false
			}
			res, err := s.store.ListArticles(store.ListParams{Page: 1, PageSize: 50, Sort: store.SortTime, TagID: tag.ID})
			if err != nil {
				return nil, false
			}
			return page("list", crawlerListData{
				Heading:     tag.Name + "_文章标签",
				Description: tag.Description,
				Articles:    crawlerListArticles(res.Items),
			})
		case "subject":
			id, err := strconv.ParseInt(segs[1], 10, 64)
			if err != nil || id <= 0 {
				return nil, false
			}
			sub, err := s.store.GetSubject(id)
			if err != nil || sub == nil {
				return nil, false
			}
			topics, err := s.store.SubjectTopics(id, true)
			if err != nil {
				return nil, false
			}
			groups := make([]crawlerTopicGroup, 0, len(topics))
			for _, topic := range topics {
				if len(topic.Articles) == 0 {
					continue
				}
				groups = append(groups, crawlerTopicGroup{
					Name:     topic.Name,
					Articles: crawlerListArticles(topic.Articles),
				})
			}
			return page("subject_detail", crawlerSubjectDetailData{
				Subject: crawlerSubjectItem{
					Name:         sub.Name,
					URL:          "/subject/" + strconv.FormatInt(sub.ID, 10) + "/",
					Description:  sub.Description,
					ArticleCount: sub.ArticleCount,
				},
				Topics: groups,
			})
		case "friend":
			if segs[1] == "add" {
				return nil, false
			}
		}
		return nil, false
	}

	if len(segs) == 3 && segs[0] == "subject" && segs[1] == "article" && segs[2] != "" {
		a, err := s.store.GetArticleBySlug(segs[2], false)
		if err != nil || a == nil {
			return nil, false
		}
		return page("article", s.crawlerArticleData(a, siteURL))
	}
	return nil, false
}
