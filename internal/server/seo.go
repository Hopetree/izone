package server

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Hopetree/izone/internal/markdown"
	"github.com/Hopetree/izone/internal/store"
)

func (s *Server) handleRSS(w http.ResponseWriter, r *http.Request) {
	cfg := s.siteConfig()
	items, err := s.store.ListArticles(store.ListParams{Page: 1, PageSize: 10, Sort: store.SortTime})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	type rssItem struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		GUID        string `xml:"guid"`
		PubDate     string `xml:"pubDate"`
		Description string `xml:"description"`
	}
	type rssChannel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Items       []rssItem `xml:"item"`
	}
	type rssDoc struct {
		XMLName xml.Name   `xml:"rss"`
		Version string     `xml:"version,attr"`
		Channel rssChannel `xml:"channel"`
	}
	ch := rssChannel{
		Title:       fmt.Sprint(cfg["site_end_title"]),
		Link:        s.cfg.SiteURL,
		Description: fmt.Sprint(cfg["site_description"]),
	}
	for _, it := range items.Items {
		detail, err := s.store.GetArticleBySlug(it.Slug, false)
		if err != nil || detail == nil {
			continue
		}
		md := markdown.Render(detail.Body)
		pub := it.CreatedAt
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", it.CreatedAt, time.FixedZone("CST", 8*3600)); err == nil {
			pub = t.Format(time.RFC1123Z)
		}
		link := s.cfg.SiteURL + it.URL
		ch.Items = append(ch.Items, rssItem{
			Title:       it.Title,
			Link:        link,
			GUID:        link,
			PubDate:     pub,
			Description: md.HTML,
		})
	}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	_, _ = w.Write([]byte(xml.Header))
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	_ = enc.Encode(rssDoc{Version: "2.0", Channel: ch})
}

func (s *Server) handleSitemap(w http.ResponseWriter, r *http.Request) {
	type urlEntry struct {
		Loc     string `xml:"loc"`
		LastMod string `xml:"lastmod,omitempty"`
	}
	type urlset struct {
		XMLName xml.Name   `xml:"urlset"`
		Xmlns   string     `xml:"xmlns,attr"`
		URLs    []urlEntry `xml:"url"`
	}
	base := s.cfg.SiteURL
	entries := []urlEntry{
		{Loc: base + "/"},
		{Loc: base + "/subject/"},
		{Loc: base + "/archive/"},
		{Loc: base + "/tags/"},
		{Loc: base + "/friend/"},
		{Loc: base + "/about/"},
		{Loc: base + "/note/"},
		{Loc: base + "/project/"},
	}
	for page := 1; ; page++ {
		articles, err := s.store.ListArticles(store.ListParams{Page: page, PageSize: 200})
		if err != nil {
			break
		}
		for _, a := range articles.Items {
			lm := a.UpdatedAt
			if len(lm) >= 10 {
				lm = lm[:10]
			}
			entries = append(entries, urlEntry{Loc: base + a.URL, LastMod: lm})
		}
		if page >= articles.Pages {
			break
		}
	}
	cats, _ := s.store.ListCategories(true)
	for _, c := range cats {
		entries = append(entries, urlEntry{Loc: base + "/category/" + c.Slug + "/"})
	}
	tags, _ := s.store.ListTags(true, 0)
	for _, t := range tags {
		entries = append(entries, urlEntry{Loc: base + "/tag/" + t.Slug + "/"})
	}
	subjects, _ := s.store.ListSubjects(false)
	for _, sub := range subjects {
		entries = append(entries, urlEntry{Loc: fmt.Sprintf("%s/subject/%d/", base, sub.ID)})
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write([]byte(xml.Header))
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	_ = enc.Encode(urlset{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9", URLs: entries})
}

func (s *Server) handleRobots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	body := "User-agent: *\nAllow: /\nDisallow: /admin/\nDisallow: /api/\nSitemap: " + strings.TrimRight(s.cfg.SiteURL, "/") + "/sitemap.xml\n"
	_, _ = w.Write([]byte(body))
}
