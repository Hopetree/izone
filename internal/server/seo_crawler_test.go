package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hopetree/izone/internal/store"
)

func doRequestUA(h http.Handler, method, path, ua string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if ua != "" {
		req.Header.Set("User-Agent", ua)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestSEOCrawlerDynamicRendering(t *testing.T) {
	st, _, h := setupTestServer(t)
	seedSEOSiteConfig(t, st)
	adminToken, _, err := st.CreateAPIToken("seo-crawler-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	catID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/categories",
		`{"name":"爬虫分类","slug":"crawler-cat","description":"爬虫分类描述"}`, adminToken), "create category")
	tagID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/tags",
		`{"name":"爬虫标签","slug":"crawler-tag","description":"爬虫标签描述"}`, adminToken), "create tag")
	subjectID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/subjects",
		`{"name":"爬虫专题","description":"爬虫专题描述","sort_order":1,"cover_image":"/media/subject.png"}`, adminToken), "create subject")
	topicID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/topics",
		`{"name":"爬虫主题","subject_id":`+itoa(subjectID)+`,"sort_order":1}`, adminToken), "create topic")

	articleBody := "# 爬虫正文标题\n\n这是爬虫正文唯一段落 **加粗**。\n\n```go\nfmt.Println(\"crawler\")\n```\n"
	mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/articles", mustJSONPayload(t, map[string]any{
		"title":       "爬虫文章标题",
		"summary":     "爬虫文章摘要",
		"body":        articleBody,
		"slug":        "crawler-article",
		"category_id": catID,
		"tag_ids":     []int64{tagID},
		"img_link":    "/media/crawler-cover.png",
		"is_publish":  true,
	}), adminToken), "create article")
	mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/articles", mustJSONPayload(t, map[string]any{
		"title":       "爬虫专题文章",
		"summary":     "爬虫专题摘要",
		"body":        "# 专题文章正文\n\n专题正文唯一段落。\n",
		"slug":        "crawler-subject-article",
		"category_id": catID,
		"topic_id":    topicID,
		"is_publish":  true,
	}), adminToken), "create subject article")
	mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/articles", mustJSONPayload(t, map[string]any{
		"title":       "爬虫草稿",
		"body":        "草稿正文不应公开",
		"slug":        "crawler-draft",
		"category_id": catID,
		"is_publish":  false,
	}), adminToken), "create draft")

	if _, err := st.SaveNote(&store.Note{
		Title: "爬虫笔记", Content: "笔记正文 **重点**", TagsRaw: "go,seo", IsPublish: true,
	}, 0); err != nil {
		t.Fatalf("seed note: %v", err)
	}
	if _, err := st.SaveFriendLink(&store.FriendLink{
		Name: "测试友链", Description: "友链描述", Link: "https://friend.example.com/", IsActive: true, IsShow: true,
	}, 0); err != nil {
		t.Fatalf("seed friend link: %v", err)
	}
	if err := st.SaveAboutBlog("# 关于测试\n\n关于正文唯一内容"); err != nil {
		t.Fatalf("seed about: %v", err)
	}
	navCatID, err := st.SaveNavCategory(&store.NavCategory{
		Name: "常用工具", Color: "#38bdf8", Description: "工具分类描述", SortOrder: 1, IsShow: true,
	}, 0)
	if err != nil {
		t.Fatalf("seed nav category: %v", err)
	}
	if _, err := st.SaveNavLink(&store.NavLink{
		CategoryID: navCatID, Name: "示例站点", URL: "https://example.org/", Description: "示例站点描述", IsShow: true,
	}, 0); err != nil {
		t.Fatalf("seed nav link: %v", err)
	}

	crawlerUAs := []string{
		"Mozilla/5.0 (Linux; Android 6.0.1; Nexus 5X Build/MMB29P) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)",
		"Mozilla/5.0 (compatible; Baiduspider/2.0; +http://www.baidu.com/search/spider.html)",
		"Mozilla/5.0 (compatible; bingbot/2.0; +http://www.bing.com/bingbot.htm)",
		"Twitterbot/1.0",
		"facebookexternalhit/1.1 (+http://www.facebook.com/externalhit_uatext.php)",
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; GPTBot/1.2; +https://openai.com/gptbot)",
		"Mozilla/5.0 (compatible; meta-webindexer/1.1; +https://developers.facebook.com/docs/sharing/webmasters/crawler)",
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko); compatible; ShapBot/0.1.0",
		"Mozilla/5.0 (compatible; ExaSearchBot/1.0; +https://crawler.exa.ai/)",
		"Mozilla/5.0 (compatible; KeenableBot/1.0; +https://keenable.ai/bot)",
		"Mozilla/5.0 (compatible; SERankingBacklinksBot/1.0; +https://seranking.com/backlinks-crawler)",
		"MirendilBot/1.0 (+https://crawler.mirendil.dev/bot)",
		"Mozilla/5.0 (compatible; DataForSeoBot/1.0; +https://dataforseo.com/dataforseo-bot)",
		"Mozilla/5.0 (compatible; ElevenlabsCrawler/1.0; +https://elevenlabs.io/docs/bots)",
		"heritrix/3.19.0 +https://example.com/crawler-info",
		"ArchiveCrawler/1.0",
		"crawl-frontier-feed/2.0",
		"SEOJuice-SearchBot/1.0",
		"Mozilla/5.0 (compatible; KweluxBot/1.0)",
		"Mozilla/5.0 (compatible; NVIDIABOT/1.0)",
		// 未显式列名的通用爬虫词兜底
		"NewFancyCrawler/2.1 (+https://newfancy.example/crawler)",
		"CustomIndexer/1.0",
	}
	for _, ua := range crawlerUAs {
		rec := doRequestUA(h, http.MethodGet, "/article/crawler-article/", ua)
		if rec.Code != http.StatusOK {
			t.Errorf("crawler %q status = %d", ua, rec.Code)
			continue
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Errorf("crawler %q content-type = %q", ua, ct)
		}
		if vary := rec.Header().Get("Vary"); vary != "User-Agent" {
			t.Errorf("crawler %q Vary = %q, want User-Agent", ua, vary)
		}
		body := rec.Body.String()
		for _, want := range []string{
			"<!doctype html>",
			"<title>爬虫文章标题_爬虫分类_TendCode_编程笔记</title>",
			`<link rel="canonical" href="http://example.test/article/crawler-article/" />`,
			`<script type="application/ld+json">`,
			"<h1>爬虫文章标题</h1>",
			"爬虫正文唯一段落",
			`<a href="/category/crawler-cat/">爬虫分类</a>`,
			`<a href="/tag/crawler-tag/">#爬虫标签</a>`,
			`<a href="/subject/">专题</a>`,
			`<a href="/archive/">归档</a>`,
			`<a href="/sitemap.xml">站点地图</a>`,
			`src="http://example.test/media/crawler-cover.png"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("crawler %q missing %q", ua, want)
			}
		}
		if strings.Contains(body, `<div id="app"></div>`) || strings.Contains(body, `type="module"`) {
			t.Errorf("crawler %q received SPA shell instead of rendered HTML", ua)
		}
	}

	// 普通浏览器 / 微信内置浏览器 / 空 UA 必须继续走原有 SPA，UI 与交互不变。
	browserUAs := []string{
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:132.0) Gecko/20100101 Firefox/132.0",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148 MicroMessenger/8.0.47(0x18002f2e) NetType/WIFI Language/zh_CN",
		"Mozilla/5.0 (Linux; Android 13; CUBOT X30) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36",
		"Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36 EdgA/131.0.0.0",
		"",
	}
	for _, ua := range browserUAs {
		rec := doRequestUA(h, http.MethodGet, "/article/crawler-article/", ua)
		if rec.Code != http.StatusOK {
			t.Errorf("browser %q status = %d", ua, rec.Code)
			continue
		}
		body := rec.Body.String()
		if !strings.Contains(body, `<div id="app"></div>`) {
			t.Errorf("browser %q should receive SPA shell", ua)
		}
		if strings.Contains(body, "爬虫正文唯一段落") || strings.Contains(body, "<h1>爬虫文章标题</h1>") {
			t.Errorf("browser %q should not receive crawler-rendered body", ua)
		}
		if !strings.Contains(body, `<link rel="canonical" href="http://example.test/article/crawler-article/" />`) {
			t.Errorf("browser %q still needs server-injected SEO head", ua)
		}
	}

	// 草稿 / 404 即使爬虫访问也保持 404，不输出原文。
	rec := doRequestUA(h, http.MethodGet, "/article/crawler-draft/", "Baiduspider/2.0")
	if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "草稿正文不应公开") {
		t.Errorf("crawler draft = status %d body has draft=%v", rec.Code, strings.Contains(rec.Body.String(), "草稿正文不应公开"))
	}
	rec = doRequestUA(h, http.MethodGet, "/no-such-page/", "Baiduspider/2.0")
	if rec.Code != http.StatusNotFound {
		t.Errorf("crawler unknown path status = %d, want 404", rec.Code)
	}

	// 其余公开路由的爬虫直出内容与内部链接。
	baidu := "Mozilla/5.0 (compatible; Baiduspider/2.0; +http://www.baidu.com/search/spider.html)"
	routeCases := []struct {
		path     string
		contains []string
	}{
		{
			path: "/",
			contains: []string{
				"<h1>TendCode是一个使用Go搭建的博客</h1>",
				`<a href="/article/crawler-article/">爬虫文章标题</a>`,
				"爬虫文章摘要",
			},
		},
		{
			path: "/category/crawler-cat/",
			contains: []string{
				"<h1>爬虫分类_文章分类</h1>",
				"爬虫分类描述",
				`<a href="/article/crawler-article/">爬虫文章标题</a>`,
			},
		},
		{
			path: "/tag/crawler-tag/",
			contains: []string{
				"<h1>爬虫标签_文章标签</h1>",
				"爬虫标签描述",
				`<a href="/article/crawler-article/">爬虫文章标题</a>`,
			},
		},
		{
			path: "/subject/",
			contains: []string{
				"<h1>专题</h1>",
				`<a href="/subject/` + itoa(subjectID) + `/">爬虫专题</a>`,
				"爬虫专题描述",
			},
		},
		{
			path: "/subject/" + itoa(subjectID) + "/",
			contains: []string{
				"<h1>爬虫专题</h1>",
				"<h2>爬虫主题</h2>",
				`<a href="/subject/article/crawler-subject-article/">爬虫专题文章</a>`,
			},
		},
		{
			path: "/subject/article/crawler-subject-article/",
			contains: []string{
				"<h1>爬虫专题文章</h1>",
				"专题正文唯一段落",
				`<a href="/subject/` + itoa(subjectID) + `/">爬虫专题</a>`,
				`<link rel="canonical" href="http://example.test/subject/article/crawler-subject-article/" />`,
			},
		},
		{
			path: "/tags/",
			contains: []string{
				"<h1>标签云清单</h1>",
				`<a href="/tag/crawler-tag/">爬虫标签</a>`,
				"1 篇",
			},
		},
		{
			path: "/archive/",
			contains: []string{
				"<h1>博客归档</h1>",
				`<a href="/article/crawler-article/">爬虫文章标题</a>`,
			},
		},
		{
			path: "/note/",
			contains: []string{
				"<h1>我的笔记</h1>",
				"爬虫笔记",
				"<strong>重点</strong>",
			},
		},
		{
			path: "/about/",
			contains: []string{
				"<h1>关于本站</h1>",
				"关于正文唯一内容",
			},
		},
		{
			path: "/friend/",
			contains: []string{
				"<h1>友情链接</h1>",
				`<a href="https://friend.example.com/" target="_blank" rel="noopener">测试友链</a>`,
				"友链描述",
			},
		},
		{
			path: "/nav/",
			contains: []string{
				"<h1>导航</h1>",
				"<h2>常用工具</h2>",
				`<a href="https://example.org/" target="_blank" rel="noopener">示例站点</a>`,
			},
		},
		{
			path: "/evolution/",
			contains: []string{
				"<h1>模型进化史</h1>",
			},
		},
	}
	for _, tc := range routeCases {
		rec := doRequestUA(h, http.MethodGet, tc.path, baidu)
		if rec.Code != http.StatusOK {
			t.Errorf("crawler %s status = %d", tc.path, rec.Code)
			continue
		}
		body := rec.Body.String()
		for _, want := range tc.contains {
			if !strings.Contains(body, want) {
				t.Errorf("crawler %s missing %q", tc.path, want)
			}
		}
		if strings.Contains(body, `<div id="app"></div>`) {
			t.Errorf("crawler %s should not receive SPA shell", tc.path)
		}
	}

	// noindex 页面不进行爬虫直出，继续返回 SPA（保持 noindex 元信息）。
	for _, path := range []string{"/search/?q=go", "/friend/add/"} {
		rec := doRequestUA(h, http.MethodGet, path, baidu)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `<div id="app"></div>`) {
			t.Errorf("crawler noindex page %s should serve SPA shell, status=%d", path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `<meta name="robots" content="noindex,follow" />`) {
			t.Errorf("crawler noindex page %s missing robots meta", path)
		}
	}

	// JSON-LD 在爬虫直出页面依然存在。
	if blocks := jsonLDBlocks(t, doRequestUA(h, http.MethodGet, "/article/crawler-article/", baidu).Body.String()); findJSONLD(blocks, "BlogPosting") == nil {
		t.Errorf("crawler article page missing BlogPosting JSON-LD")
	}

	// 确认文章 JSON 输出不受影响（防回归）。
	rec = doRequest(h, http.MethodGet, "/api/v1/articles/crawler-article", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("article API status = %d", rec.Code)
	}
	var detail map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil || detail["title"] != "爬虫文章标题" {
		t.Fatalf("article API regression: %v", err)
	}
}
