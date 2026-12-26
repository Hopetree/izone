package server_test

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/Hopetree/izone/internal/store"
)

func seedSEOSiteConfig(t *testing.T, st *store.Store) {
	t.Helper()
	if err := st.SaveSiteConfig(map[string]any{
		"site_logo_name":   "TendCode",
		"site_base_title":  "TendCode是一个使用Go搭建的博客",
		"site_end_title":   "TendCode_编程笔记",
		"site_description": "TendCode 站点描述",
		"site_keywords":    "Go,博客",
	}); err != nil {
		t.Fatalf("seed site config: %v", err)
	}
}

func mustJSONPayload(t *testing.T, payload map[string]any) string {
	t.Helper()
	b, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	return string(b)
}

func jsonLDBlocks(t *testing.T, body string) []map[string]any {
	t.Helper()
	re := regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)
	matches := re.FindAllStringSubmatch(body, -1)
	out := make([]map[string]any, 0, len(matches))
	for _, match := range matches {
		var doc map[string]any
		if err := json.Unmarshal([]byte(match[1]), &doc); err != nil {
			t.Fatalf("invalid json-ld: %v (%s)", err, match[1])
		}
		out = append(out, doc)
	}
	return out
}

func findJSONLD(blocks []map[string]any, typ string) map[string]any {
	for _, doc := range blocks {
		if doc["@type"] == typ {
			return doc
		}
	}
	return nil
}

func TestSEOServerInjectedMetadata(t *testing.T) {
	st, _, h := setupTestServer(t)
	seedSEOSiteConfig(t, st)
	adminToken, _, err := st.CreateAPIToken("seo-test-admin", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	catID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/categories",
		`{"name":"SEO 分类","slug":"seo-cat","description":"分类描述"}`, adminToken), "create category")
	tagID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/tags",
		`{"name":"SEO 标签","slug":"seo-tag","description":"标签描述"}`, adminToken), "create tag")
	subjectID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/subjects",
		`{"name":"SEO 专题","description":"专题描述","sort_order":1,"cover_image":"/media/subject-cover.png"}`, adminToken), "create subject")
	topicID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/topics",
		`{"name":"SEO 主题","subject_id":`+itoa(subjectID)+`,"sort_order":1}`, adminToken), "create topic")

	articleTitle := `SEO 测试 "文章" <标签>`
	articleSummary := `摘要 <b>"重点"</b>`
	mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/articles", mustJSONPayload(t, map[string]any{
		"title":       articleTitle,
		"summary":     articleSummary,
		"body":        "# 正文标题\n\n正文内容",
		"slug":        "seo-article",
		"category_id": catID,
		"tag_ids":     []int64{tagID},
		"img_link":    "https://cdn.example.test/cover.png",
		"is_publish":  true,
	}), adminToken), "create article")
	mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/articles", mustJSONPayload(t, map[string]any{
		"title":       "专题文章标题",
		"summary":     "专题文章摘要",
		"body":        "# 专题正文\n\n内容",
		"slug":        "seo-subject-article",
		"category_id": catID,
		"tag_ids":     []int64{tagID},
		"topic_id":    topicID,
		"img_link":    "/media/subject-article.png",
		"is_publish":  true,
	}), adminToken), "create subject article")
	mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/articles", mustJSONPayload(t, map[string]any{
		"title":       "草稿文章",
		"body":        "草稿正文",
		"slug":        "seo-draft",
		"category_id": catID,
		"is_publish":  false,
	}), adminToken), "create draft")

	// 首页
	rec := doRequest(h, http.MethodGet, "/", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("home status = %d body=%s", rec.Code, rec.Body.String())
	}
	home := rec.Body.String()
	for _, want := range []string{
		"<title>TendCode是一个使用Go搭建的博客_TendCode_编程笔记</title>",
		`<meta name="description" content="TendCode 站点描述" />`,
		`<meta name="keywords" content="Go,博客" />`,
		`<meta name="robots" content="index,follow" />`,
		`<link rel="canonical" href="http://example.test/" />`,
		`<meta property="og:type" content="website" />`,
		`<meta property="og:url" content="http://example.test/" />`,
		`<meta name="twitter:card" content="summary_large_image" />`,
		`<div id="app"></div>`,
	} {
		if !strings.Contains(home, want) {
			t.Errorf("home missing %q", want)
		}
	}
	if strings.Count(home, "<title>") != 1 {
		t.Errorf("home should contain exactly one title tag")
	}
	homeLD := jsonLDBlocks(t, home)
	if findJSONLD(homeLD, "WebSite") == nil {
		t.Errorf("home missing WebSite JSON-LD: %#v", homeLD)
	}

	// 普通文章详情：标题、摘要、关键词、canonical、OG、Twitter、BlogPosting
	rec = doRequest(h, http.MethodGet, "/article/seo-article/", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("article status = %d body=%s", rec.Code, rec.Body.String())
	}
	article := rec.Body.String()
	for _, want := range []string{
		"<title>SEO 测试 &#34;文章&#34; &lt;标签&gt;_SEO 分类_TendCode_编程笔记</title>",
		"<meta name=\"description\" content=\"摘要 &lt;b&gt;&#34;重点&#34;&lt;/b&gt;\" />",
		`<meta name="keywords" content="SEO 标签" />`,
		`<link rel="canonical" href="http://example.test/article/seo-article/" />`,
		`<meta property="og:type" content="article" />`,
		`<meta property="og:url" content="http://example.test/article/seo-article/" />`,
		`<meta property="og:image" content="https://cdn.example.test/cover.png" />`,
		`<meta property="article:section" content="SEO 分类" />`,
		`<meta property="article:tag" content="SEO 标签" />`,
		`<meta property="article:published_time" content="`,
		`<meta property="article:modified_time" content="`,
	} {
		if !strings.Contains(article, want) {
			t.Errorf("article missing %q", want)
		}
	}
	if strings.Contains(article, `<标签>`) || strings.Contains(article, `<b>"重点"</b>`) {
		t.Errorf("article metadata was not HTML escaped")
	}
	articleLD := jsonLDBlocks(t, article)
	if findJSONLD(articleLD, "WebSite") == nil {
		t.Errorf("article missing WebSite JSON-LD")
	}
	posting := findJSONLD(articleLD, "BlogPosting")
	if posting == nil {
		t.Fatalf("article missing BlogPosting JSON-LD: %#v", articleLD)
	}
	if posting["headline"] != articleTitle {
		t.Errorf("BlogPosting headline = %#v, want %q", posting["headline"], articleTitle)
	}
	if posting["articleSection"] != "SEO 分类" || posting["keywords"] != "SEO 标签" {
		t.Errorf("unexpected BlogPosting metadata: %#v", posting)
	}
	if posting["datePublished"] == nil || posting["datePublished"] == "" {
		t.Errorf("BlogPosting missing datePublished")
	}
	mainEntity, _ := posting["mainEntityOfPage"].(map[string]any)
	if mainEntity["@id"] != "http://example.test/article/seo-article/" {
		t.Errorf("BlogPosting mainEntityOfPage = %#v", mainEntity)
	}
	images, _ := posting["image"].([]any)
	if len(images) != 1 || images[0] != "https://cdn.example.test/cover.png" {
		t.Errorf("BlogPosting image = %#v", posting["image"])
	}

	// 不带尾斜杠也返回页面并 canonical 到尾斜杠 URL
	rec = doRequest(h, http.MethodGet, "/article/seo-article", "", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `href="http://example.test/article/seo-article/"`) {
		t.Errorf("no-slash article should canonicalize with slash: status=%d", rec.Code)
	}

	// 专题文章：标题用主题名，canonical 指向专题文章路径
	rec = doRequest(h, http.MethodGet, "/subject/article/seo-subject-article/", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("subject article status = %d", rec.Code)
	}
	subjectArticle := rec.Body.String()
	for _, want := range []string{
		"<title>专题文章标题_SEO 主题_TendCode_编程笔记</title>",
		`<link rel="canonical" href="http://example.test/subject/article/seo-subject-article/" />`,
		`<meta property="og:image" content="http://example.test/media/subject-article.png" />`,
	} {
		if !strings.Contains(subjectArticle, want) {
			t.Errorf("subject article missing %q", want)
		}
	}
	if posting := findJSONLD(jsonLDBlocks(t, subjectArticle), "BlogPosting"); posting == nil {
		t.Errorf("subject article missing BlogPosting JSON-LD")
	}

	// 分类、标签、专题与静态页
	cases := []struct {
		path     string
		contains []string
		ldType   string
	}{
		{
			path: "/category/seo-cat/",
			contains: []string{
				"<title>SEO 分类_文章分类_TendCode_编程笔记</title>",
				`<meta name="description" content="分类描述" />`,
				`<meta name="keywords" content="SEO 分类" />`,
				`<link rel="canonical" href="http://example.test/category/seo-cat/" />`,
			},
			ldType: "CollectionPage",
		},
		{
			path: "/tag/seo-tag/",
			contains: []string{
				"<title>SEO 标签_文章标签_TendCode_编程笔记</title>",
				`<meta name="description" content="标签描述" />`,
				`<link rel="canonical" href="http://example.test/tag/seo-tag/" />`,
			},
			ldType: "CollectionPage",
		},
		{
			path: "/subject/" + itoa(subjectID) + "/",
			contains: []string{
				"<title>SEO 专题_专题_TendCode_编程笔记</title>",
				`<meta name="description" content="专题描述" />`,
				`<link rel="canonical" href="http://example.test/subject/` + itoa(subjectID) + `/" />`,
				`<meta property="og:image" content="http://example.test/media/subject-cover.png" />`,
			},
			ldType: "CollectionPage",
		},
		{
			path: "/subject/",
			contains: []string{
				"<title>专题_TendCode_编程笔记</title>",
				`<link rel="canonical" href="http://example.test/subject/" />`,
			},
			ldType: "CollectionPage",
		},
		{
			path: "/tags/",
			contains: []string{
				"<title>标签云清单_TendCode_编程笔记</title>",
				`<link rel="canonical" href="http://example.test/tags/" />`,
			},
			ldType: "CollectionPage",
		},
		{
			path: "/archive/",
			contains: []string{
				"<title>博客归档，浏览网站所有文章_TendCode_编程笔记</title>",
				`<meta name="description" content="博客归档，按照年份、月份对整站文章进行归档排序" />`,
			},
			ldType: "CollectionPage",
		},
		{
			path: "/about/",
			contains: []string{
				"<title>关于网站，网站及博主介绍_TendCode_编程笔记</title>",
				`<link rel="canonical" href="http://example.test/about/" />`,
			},
			ldType: "WebSite",
		},
		{
			path: "/note/",
			contains: []string{
				"<title>我的笔记_TendCode_编程笔记</title>",
				`<link rel="canonical" href="http://example.test/note/" />`,
			},
			ldType: "CollectionPage",
		},
		{
			path: "/friend/",
			contains: []string{
				"<title>友情链接，申请友联_TendCode_编程笔记</title>",
				`<link rel="canonical" href="http://example.test/friend/" />`,
			},
			ldType: "CollectionPage",
		},
	}
	for _, tc := range cases {
		rec := doRequest(h, http.MethodGet, tc.path, "", "")
		if rec.Code != http.StatusOK {
			t.Errorf("%s status = %d", tc.path, rec.Code)
			continue
		}
		body := rec.Body.String()
		for _, want := range tc.contains {
			if !strings.Contains(body, want) {
				t.Errorf("%s missing %q", tc.path, want)
			}
		}
		if tc.ldType != "" && findJSONLD(jsonLDBlocks(t, body), tc.ldType) == nil {
			t.Errorf("%s missing JSON-LD %s", tc.path, tc.ldType)
		}
	}
}

func TestSEOServerNotFoundAndNoIndex(t *testing.T) {
	st, _, h := setupTestServer(t)
	seedSEOSiteConfig(t, st)
	adminToken, _, err := st.CreateAPIToken("seo-test-admin-2", store.TokenRoleAdmin, nil)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	catID := mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/categories",
		`{"name":"SEO 分类","slug":"seo-cat-2","description":"分类描述"}`, adminToken), "create category")
	mustResponseID(t, doRequest(h, http.MethodPost, "/api/v1/admin/articles", mustJSONPayload(t, map[string]any{
		"title":       "草稿文章",
		"body":        "草稿正文",
		"slug":        "seo-draft-2",
		"category_id": catID,
		"is_publish":  false,
	}), adminToken), "create draft")

	notFoundCases := []struct {
		path        string
		titleSubstr string
	}{
		{"/article/missing-slug/", "文章不存在或已删除"},
		{"/article/seo-draft-2/", "文章不存在或已删除"},
		{"/subject/article/missing-slug/", "文章不存在或已删除"},
		{"/category/missing-slug/", "分类不存在或已删除"},
		{"/tag/missing-slug/", "标签不存在或已删除"},
		{"/subject/999999/", "专题不存在或已删除"},
		{"/subject/not-a-number/", "专题不存在或已删除"},
		{"/unknown/path/", "404 - 页面不存在"},
	}
	for _, tc := range notFoundCases {
		rec := doRequest(h, http.MethodGet, tc.path, "", "")
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s status = %d, want 404", tc.path, rec.Code)
			continue
		}
		body := rec.Body.String()
		if !strings.Contains(body, tc.titleSubstr) {
			t.Errorf("%s title missing %q: %s", tc.path, tc.titleSubstr, body[:min(len(body), 400)])
		}
		if !strings.Contains(body, `<meta name="robots" content="noindex,follow" />`) {
			t.Errorf("%s missing noindex robots meta", tc.path)
		}
		if strings.Contains(body, `<link rel="canonical"`) {
			t.Errorf("%s should not include canonical", tc.path)
		}
		if strings.Contains(body, `application/ld+json`) {
			t.Errorf("%s should not include JSON-LD", tc.path)
		}
		if !strings.Contains(body, `<div id="app"></div>`) {
			t.Errorf("%s should still serve SPA shell", tc.path)
		}
	}

	// HEAD 请求遇到不存在文章同样返回 404 且无响应体。
	rec := doRequest(h, http.MethodHead, "/article/missing-slug/", "", "")
	if rec.Code != http.StatusNotFound || rec.Body.Len() != 0 {
		t.Errorf("HEAD missing article = status %d, body len %d (%q); want 404 and empty body", rec.Code, rec.Body.Len(), rec.Body.String())
	}

	// 搜索页、友链申请页默认 noindex。
	for _, path := range []string{"/search/?q=go", "/friend/add/"} {
		rec := doRequest(h, http.MethodGet, path, "", "")
		if rec.Code != http.StatusOK {
			t.Errorf("%s status = %d", path, rec.Code)
			continue
		}
		if !strings.Contains(rec.Body.String(), `<meta name="robots" content="noindex,follow" />`) {
			t.Errorf("%s should be noindex", path)
		}
	}

	// 关闭导航或模型进化史页面开关时，对应页面标记 noindex。
	cfg, err := st.SiteConfig()
	if err != nil {
		t.Fatalf("read site config: %v", err)
	}
	cfg["site_nav_enabled"] = false
	cfg["site_evolution_enabled"] = "false"
	if err := st.SaveSiteConfig(cfg); err != nil {
		t.Fatalf("save site config: %v", err)
	}
	for _, path := range []string{"/nav/", "/evolution/"} {
		rec := doRequest(h, http.MethodGet, path, "", "")
		if rec.Code != http.StatusOK {
			t.Errorf("%s status = %d", path, rec.Code)
			continue
		}
		if !strings.Contains(rec.Body.String(), `<meta name="robots" content="noindex,follow" />`) {
			t.Errorf("%s disabled page should be noindex", path)
		}
	}
}
