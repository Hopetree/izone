package server

import (
	"net/http"
	"strings"
)

type apiParamDoc struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	Required    bool   `json:"required,omitempty"`
}

type apiEndpointDoc struct {
	Method      string        `json:"method"`
	Path        string        `json:"path"`
	Summary     string        `json:"summary"`
	Auth        string        `json:"auth"`
	Permission  string        `json:"permission"`
	MinRole     string        `json:"min_role"`
	Description string        `json:"description,omitempty"`
	Params      []apiParamDoc `json:"params,omitempty"`
}

type apiCategoryDoc struct {
	Key         string           `json:"key"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Endpoints   []apiEndpointDoc `json:"endpoints"`
}

type apiDocsResponse struct {
	BaseURL        string           `json:"base_url"`
	SiteURL        string           `json:"site_url"`
	Auth           string           `json:"auth"`
	LoginEndpoint  string           `json:"login_endpoint"`
	CookieName     string           `json:"cookie_name"`
	OpenAPISpecURL string           `json:"openapi_spec_url"`
	TotalEndpoints int              `json:"total_endpoints"`
	Categories     []apiCategoryDoc `json:"categories"`
}

type mcpDocsResponse struct {
	Endpoint        string           `json:"endpoint"`
	Method          string           `json:"method"`
	Transport       string           `json:"transport"`
	ProtocolVersion string           `json:"protocol_version"`
	AuthMethods     []string         `json:"auth_methods"`
	Methods         []string         `json:"methods"`
	TotalTools      int              `json:"total_tools"`
	ReadOnlyTools   int              `json:"read_only_tools"`
	WriteTools      int              `json:"write_tools"`
	Categories      []mcpCategoryDoc `json:"categories"`
}

func apiParam(name, typ, desc string, required bool) apiParamDoc {
	return apiParamDoc{Name: name, Type: typ, Description: desc, Required: required}
}

func crudEndpointDocs(label, resource, fields string) []apiEndpointDoc {
	auth := "管理员 Cookie"
	return []apiEndpointDoc{
		{Method: "GET", Path: "/admin/" + resource, Summary: "获取" + label + "列表", Auth: auth, Description: "返回全部" + label + "，部分资源支持按父级 ID 筛选。"},
		{Method: "POST", Path: "/admin/" + resource, Summary: "创建" + label, Auth: auth, Description: fields},
		{Method: "GET", Path: "/admin/" + resource + "/{id}", Summary: "获取" + label + "详情", Auth: auth},
		{Method: "PUT", Path: "/admin/" + resource + "/{id}", Summary: "更新" + label, Auth: auth, Description: fields},
		{Method: "DELETE", Path: "/admin/" + resource + "/{id}", Summary: "删除" + label, Auth: auth, Description: "删除指定 ID 的记录；存在关联约束时会被拒绝。"},
	}
}

func (s *Server) buildAPIDocs() apiDocsResponse {
	const publicAuth = "公开"
	const adminAuth = "管理员 Cookie"
	siteURL := strings.TrimRight(s.cfg.SiteURL, "/")

	categories := []apiCategoryDoc{
		{
			Key: "site", Name: "站点信息", Description: "站点配置、侧边栏聚合数据、导航外链与关于页面。",
			Endpoints: []apiEndpointDoc{
				{Method: "GET", Path: "/site/config", Summary: "获取站点配置", Auth: publicAuth, Description: "包含站点名称、标题、SEO、备案、建站天数等合并默认值后的配置。"},
				{Method: "GET", Path: "/site/sidebar", Summary: "获取侧边栏数据", Auth: publicAuth, Description: "返回内容统计、分类、标签与昨日热榜文章。"},
				{Method: "GET", Path: "/menu-links", Summary: "获取个人外链", Auth: publicAuth, Description: "仅返回启用状态的外链，按 sort_order 排序。"},
				{Method: "GET", Path: "/about", Summary: "获取关于页面", Auth: publicAuth, Description: "返回渲染后的 HTML 与更新时间。"},
			},
		},
		{
			Key: "articles", Name: "文章与搜索", Description: "文章列表、详情、归档与全文搜索。",
			Endpoints: []apiEndpointDoc{
				{
					Method: "GET", Path: "/articles", Summary: "获取文章列表", Auth: publicAuth,
					Description: "分页返回已发布文章，支持排序与按分类、标签、专题、主题筛选。",
					Params: []apiParamDoc{
						apiParam("page", "integer", "页码，默认 1", false),
						apiParam("page_size", "integer", "每页数量，默认 10，最大 200", false),
						apiParam("sort", "string", "排序：top（默认，置顶+时间）、time、views、hot", false),
						apiParam("category_id", "integer", "分类 ID", false),
						apiParam("tag_id", "integer", "标签 ID", false),
						apiParam("subject_id", "integer", "专题 ID", false),
						apiParam("topic_id", "integer", "主题 ID", false),
					},
				},
				{
					Method: "GET", Path: "/articles/{slug}", Summary: "获取文章详情", Auth: publicAuth,
					Description: "返回文章卡片字段、渲染后的 body_html、TOC、Mermaid 标记、上下篇与专题目录树。",
					Params: []apiParamDoc{
						apiParam("track", "string", "传 1 时统计文章阅读量（30 分钟内同访客去重，管理员与爬虫不计）", false),
					},
				},
				{
					Method: "GET", Path: "/archive", Summary: "获取文章归档", Auth: publicAuth,
					Description: "按时间倒序分页返回用于归档页的文章列表。",
					Params: []apiParamDoc{
						apiParam("page", "integer", "页码，默认 1", false),
						apiParam("page_size", "integer", "每页数量，默认 50", false),
					},
				},
				{
					Method: "GET", Path: "/search", Summary: "站内搜索文章", Auth: publicAuth,
					Description: "使用 SQLite FTS5 trigram 召回并结合关键词过滤，返回带高亮片段的文章列表。",
					Params: []apiParamDoc{
						apiParam("q", "string", "搜索关键词", true),
						apiParam("page", "integer", "页码，默认 1", false),
						apiParam("page_size", "integer", "每页数量，默认 10", false),
					},
				},
			},
		},
		{
			Key: "taxonomy", Name: "分类、标签与专题", Description: "分类、标签、专题与主题的公开查询接口。",
			Endpoints: []apiEndpointDoc{
				{Method: "GET", Path: "/categories", Summary: "获取分类列表", Auth: publicAuth, Description: "返回有已发布文章的分类及文章数量。"},
				{Method: "GET", Path: "/categories/{slug}", Summary: "获取分类详情及文章", Auth: publicAuth, Description: "返回分类信息与分页文章列表。", Params: []apiParamDoc{apiParam("page", "integer", "页码", false), apiParam("page_size", "integer", "每页数量", false), apiParam("sort", "string", "time 或 views", false)}},
				{Method: "GET", Path: "/tags", Summary: "获取标签列表", Auth: publicAuth, Description: "返回标签及文章数量，支持分页。", Params: []apiParamDoc{apiParam("page", "integer", "页码", false), apiParam("page_size", "integer", "每页数量，最大 500", false)}},
				{Method: "GET", Path: "/tags/{slug}", Summary: "获取标签详情及文章", Auth: publicAuth, Description: "返回标签信息与分页文章列表。", Params: []apiParamDoc{apiParam("page", "integer", "页码", false), apiParam("page_size", "integer", "每页数量", false), apiParam("sort", "string", "time 或 views", false)}},
				{Method: "GET", Path: "/subjects", Summary: "获取专题列表", Auth: publicAuth, Description: "分页返回专题及每个专题的文章数量。", Params: []apiParamDoc{apiParam("page", "integer", "页码", false), apiParam("page_size", "integer", "每页数量", false)}},
				{Method: "GET", Path: "/subjects/{id}", Summary: "获取专题详情", Auth: publicAuth, Description: "返回专题信息与按主题分组的文章目录树。"},
				{Method: "GET", Path: "/topics", Summary: "获取主题列表", Auth: publicAuth, Description: "返回主题列表，可按专题 ID 筛选。", Params: []apiParamDoc{apiParam("subject_id", "integer", "专题 ID", false)}},
			},
		},
		{
			Key: "content", Name: "便签、友链与访问统计", Description: "便签笔记、友情链接申请与页面访问上报。",
			Endpoints: []apiEndpointDoc{
				{Method: "GET", Path: "/notes", Summary: "获取便签列表", Auth: publicAuth, Description: "返回已发布的便签笔记，含渲染后的 HTML 与标签。"},
				{Method: "GET", Path: "/friend-links", Summary: "获取友情链接", Auth: publicAuth, Description: "返回展示中的友链与隐藏/失联友链两组数据。"},
				{
					Method: "POST", Path: "/friend-links/apply", Summary: "申请友情链接", Auth: publicAuth,
					Description: "提交友链申请，写入待审核记录（is_active=0）。",
					Params:      []apiParamDoc{apiParam("name", "string", "站点名称", true), apiParam("link", "string", "站点地址，必须为 http(s)", true), apiParam("description", "string", "站点描述", false)},
				},
				{
					Method: "POST", Path: "/stats/pageview", Summary: "上报页面访问", Auth: publicAuth,
					Description: "公开前台非文章页面访问上报；服务端按访客 30 分钟去重后异步批量写入统计表，管理员与爬虫不计。",
					Params:      []apiParamDoc{apiParam("path", "string", "前台路由路径，如 / 或 /archive/", true)},
				},
			},
		},
		{
			Key: "seo", Name: "订阅、站点地图与静态作品", Description: "由 Go 直接提供的非 /api 路由。",
			Endpoints: []apiEndpointDoc{
				{Method: "GET", Path: "/feed/", Summary: "RSS 2.0 订阅", Auth: publicAuth, Description: "返回最近 10 篇文章的 RSS 内容。"},
				{Method: "GET", Path: "/sitemap.xml", Summary: "站点地图", Auth: publicAuth, Description: "包含首页、文章、分类、标签、专题、便签等公开 URL。"},
				{Method: "GET", Path: "/robots.txt", Summary: "爬虫规则", Auth: publicAuth, Description: "声明站点地图地址与抓取规则。"},
				{Method: "GET", Path: "/evolution/{slug}/", Summary: "打开模型进化史作品", Auth: publicAuth, Description: "按作品 slug 返回单文件 HTML，响应带 CSP sandbox 隔离。"},
			},
		},
		{
			Key: "admin-auth", Name: "管理认证与访问令牌", Description: "管理员登录、访问令牌管理、当前账号、内容统计与访问统计。",
			Endpoints: []apiEndpointDoc{
				{
					Method: "POST", Path: "/admin/login", Summary: "管理员登录", Auth: publicAuth,
					Description: "校验用户名密码并写入 HttpOnly 签名 Cookie（izone_admin）。",
					Params:      []apiParamDoc{apiParam("username", "string", "管理员用户名", true), apiParam("password", "string", "管理员密码", true)},
				},
				{Method: "POST", Path: "/admin/logout", Summary: "退出登录", Auth: adminAuth},
				{Method: "GET", Path: "/admin/me", Summary: "获取当前管理员", Auth: adminAuth},
				{Method: "GET", Path: "/admin/dashboard", Summary: "获取内容统计", Auth: adminAuth, Description: "返回文章、草稿、分类、标签、专题、专题主题、便签、友链数量。"},
				{Method: "GET", Path: "/admin/stats/overview", Summary: "获取访问统计概览", Auth: adminAuth, Description: "返回今日/昨日/区间 PV、UV（区间 UV 为区间内去重访客）、每日明细、页面分布、热门文章与小时分布。", Params: []apiParamDoc{apiParam("days", "integer", "统计天数 1-90，默认 14", false)}},
				{Method: "GET", Path: "/admin/tokens", Summary: "获取访问令牌列表", Auth: adminAuth, Description: "返回已创建的访问令牌元数据（不含明文令牌），需要管理权限。"},
				{
					Method: "POST", Path: "/admin/tokens", Summary: "创建访问令牌", Auth: adminAuth,
					Description: "创建访问令牌并仅在本次响应返回一次明文 token；可设置角色与过期时间。",
					Params: []apiParamDoc{
						apiParam("name", "string", "令牌名称", true),
						apiParam("role", "string", "角色：readonly（只读）或 admin（管理）", true),
						apiParam("expires_in_days", "integer", "有效天数 1-3650；0 或省略且不传 expires_at 表示永不过期", false),
						apiParam("expires_at", "string", "自定义过期时间 YYYY-MM-DD HH:mm:ss（优先级高于 expires_in_days）", false),
					},
				},
				{Method: "POST", Path: "/admin/tokens/{id}/rotate", Summary: "轮换访问令牌", Auth: adminAuth, Description: "生成新的令牌明文并立即替换旧令牌，旧令牌立即失效；名称、角色与过期时间保持不变。已吊销或已过期的令牌不可轮换。"},
				{Method: "POST", Path: "/admin/tokens/{id}/revoke", Summary: "吊销访问令牌", Auth: adminAuth, Description: "吊销后令牌立即失效但保留记录，状态显示为已吊销，可随后删除；重复调用幂等。"},
				{Method: "DELETE", Path: "/admin/tokens/{id}", Summary: "删除访问令牌", Auth: adminAuth, Description: "删除后使用该令牌的接口与 MCP 客户端立即失效。"},
			},
		},
		{
			Key: "admin-tools", Name: "文档与内容工具", Description: "接口文档元数据、MCP 文档元数据、Markdown 预览与图片上传。",
			Endpoints: []apiEndpointDoc{
				{Method: "GET", Path: "/admin/docs/api", Summary: "获取接口文档数据", Auth: adminAuth, Description: "返回本文档页使用的接口分类与端点列表元数据。"},
				{Method: "GET", Path: "/admin/docs/mcp", Summary: "获取 MCP 文档数据", Auth: adminAuth, Description: "返回 MCP 对接信息与全部工具分类列表。"},
				{Method: "POST", Path: "/admin/markdown/preview", Summary: "Markdown 渲染预览", Auth: adminAuth, Description: "返回渲染后的 HTML、TOC 与 Mermaid 标记。", Params: []apiParamDoc{apiParam("body", "string", "Markdown 文本", true)}},
				{Method: "POST", Path: "/admin/upload", Summary: "上传图片", Auth: adminAuth, Description: "multipart/form-data 上传，支持 file 或 image 字段，类型 png/jpg/jpeg/gif/webp/ico，最大 20MB。返回 url 与 path。"},
			},
		},
		{
			Key: "admin-articles", Name: "文章管理", Description: "后台文章的分页筛选、详情读取与增删改。",
			Endpoints: []apiEndpointDoc{
				{
					Method: "GET", Path: "/admin/articles", Summary: "获取后台文章列表", Auth: adminAuth,
					Description: "支持关键词、分类、发布状态筛选与多种排序。",
					Params: []apiParamDoc{
						apiParam("page", "integer", "页码", false), apiParam("page_size", "integer", "每页数量", false),
						apiParam("q", "string", "搜索标题/slug/分类/主题", false), apiParam("category_id", "integer", "分类 ID", false),
						apiParam("status", "string", "published 或 draft", false), apiParam("sort", "string", "id_asc、views_desc、updated_at_desc、created_at_desc 等", false),
					},
				},
				{Method: "POST", Path: "/admin/articles", Summary: "创建文章", Auth: adminAuth, Description: "请求体字段：title、body、category_id、slug、summary、img_link、is_top、is_publish、tag_ids、topic_id、topic_order、topic_short_title。"},
				{Method: "GET", Path: "/admin/articles/{id}", Summary: "获取文章原始字段", Auth: adminAuth, Description: "返回用于编辑的 Markdown 原文与全部字段。"},
				{Method: "PUT", Path: "/admin/articles/{id}", Summary: "更新文章", Auth: adminAuth, Description: "请求体同创建文章。"},
				{Method: "DELETE", Path: "/admin/articles/{id}", Summary: "删除文章", Auth: adminAuth},
			},
		},
		{
			Key: "admin-taxonomy", Name: "分类与标签管理", Description: "分类、标签的完整 CRUD。",
			Endpoints: append(
				crudEndpointDocs("分类", "categories", "请求体字段：name、slug、description。"),
				crudEndpointDocs("标签", "tags", "请求体字段：name、slug、description。")...,
			),
		},
		{
			Key: "admin-subjects", Name: "专题与主题管理", Description: "专题、主题的完整 CRUD。",
			Endpoints: append(
				crudEndpointDocs("专题", "subjects", "请求体字段：name、description、sort_order、cover_image。"),
				crudEndpointDocs("主题", "topics", "请求体字段：name、subject_id、sort_order。")...,
			),
		},
		{
			Key: "admin-content", Name: "便签与链接管理", Description: "便签笔记、友链、个人外链的完整 CRUD。",
			Endpoints: append(
				append(
					crudEndpointDocs("便签", "notes", "请求体字段：title、content、tags（英文逗号分隔）、is_publish。"),
					crudEndpointDocs("友链", "friend-links", "请求体字段：name、description、link、logo、is_active、is_show、not_show_reason。")...,
				),
				crudEndpointDocs("个人外链", "menu-links", "请求体字段：name、icon、link、title、active、sort_order。")...,
			),
		},
		{
			Key: "admin-site", Name: "站点设置", Description: "关于页面与站点配置单例读写。",
			Endpoints: []apiEndpointDoc{
				{Method: "GET", Path: "/admin/about", Summary: "获取关于页面原文", Auth: adminAuth},
				{Method: "PUT", Path: "/admin/about", Summary: "更新关于页面", Auth: adminAuth, Description: "请求体字段：body（Markdown）。"},
				{Method: "GET", Path: "/admin/site-config", Summary: "获取站点配置", Auth: adminAuth},
				{Method: "PUT", Path: "/admin/site-config", Summary: "更新站点配置", Auth: adminAuth, Description: "请求体为站点配置键值对象，自动忽略 site_url、site_create_date_info 等计算字段。"},
			},
		},
	}

	for ci := range categories {
		for ei := range categories[ci].Endpoints {
			ep := &categories[ci].Endpoints[ei]
			switch {
			case ep.Path == "/admin/login" || ep.Path == "/admin/logout":
				ep.Permission = "写入"
				ep.MinRole = "无需令牌"
			case ep.Path == "/admin/markdown/preview":
				ep.Permission = "只读"
				ep.MinRole = "只读"
			case strings.HasPrefix(ep.Path, "/admin/tokens"):
				if ep.Method == "GET" {
					ep.Permission = "只读"
				} else {
					ep.Permission = "写入"
				}
				ep.MinRole = "管理"
			case ep.Auth == publicAuth:
				if ep.Method == "GET" {
					ep.Permission = "只读"
				} else {
					ep.Permission = "写入"
				}
				ep.MinRole = "无需令牌"
			default:
				if ep.Method == "GET" {
					ep.Permission = "只读"
					ep.MinRole = "只读"
				} else {
					ep.Permission = "写入"
					ep.MinRole = "管理"
				}
			}
		}
	}

	categories = regroupAPIDocsByResource(categories)
	total := 0
	for _, cat := range categories {
		total += len(cat.Endpoints)
	}
	return apiDocsResponse{
		BaseURL:        siteURL + "/api/v1",
		SiteURL:        siteURL,
		Auth:           "管理接口支持管理员登录 Cookie（POST /api/v1/admin/login 后携带 HttpOnly Cookie izone_admin，30 天有效），或使用访问令牌：Authorization: Bearer <token>。访问令牌在管理后台「访问令牌」页面创建，支持设置过期时间；只读令牌仅可调用只读接口，管理令牌可调用全部接口。",
		LoginEndpoint:  "/api/v1/admin/login",
		CookieName:     adminCookieName,
		OpenAPISpecURL: siteURL + "/openapi.json",
		TotalEndpoints: total,
		Categories:     categories,
	}
}

func apiResourceKey(path string) string {
	switch path {
	case "/site/config", "/site/sidebar", "/admin/site-config":
		return "site_config"
	case "/about", "/admin/about":
		return "about"
	case "/articles", "/articles/{slug}", "/archive", "/search":
		return "articles"
	case "/categories", "/categories/{slug}":
		return "categories"
	case "/tags", "/tags/{slug}":
		return "tags"
	case "/subjects", "/subjects/{id}":
		return "subjects"
	case "/topics":
		return "topics"
	case "/notes":
		return "notes"
	case "/friend-links", "/friend-links/apply":
		return "friend_links"
	case "/menu-links":
		return "menu_links"
	case "/admin/login", "/admin/logout", "/admin/me":
		return "auth_tokens"
	case "/admin/dashboard", "/admin/stats/overview", "/stats/pageview":
		return "stats"
	case "/admin/docs/api", "/admin/docs/mcp", "/admin/markdown/preview", "/admin/upload":
		return "docs_tools"
	case "/feed/", "/sitemap.xml", "/robots.txt", "/evolution/{slug}/":
		return "seo_static"
	}
	switch {
	case strings.HasPrefix(path, "/admin/tokens"):
		return "auth_tokens"
	case strings.HasPrefix(path, "/admin/articles"):
		return "articles"
	case strings.HasPrefix(path, "/admin/categories"):
		return "categories"
	case strings.HasPrefix(path, "/admin/tags"):
		return "tags"
	case strings.HasPrefix(path, "/admin/subjects"):
		return "subjects"
	case strings.HasPrefix(path, "/admin/topics"):
		return "topics"
	case strings.HasPrefix(path, "/admin/notes"):
		return "notes"
	case strings.HasPrefix(path, "/admin/friend-links"):
		return "friend_links"
	case strings.HasPrefix(path, "/admin/menu-links"):
		return "menu_links"
	}
	return ""
}

// regroupAPIDocsByResource flattens public + admin endpoints into resource-level
// categories so every resource (articles/categories/tags/subjects/topics/
// notes/friend links/menu links) appears as its own category in the capability
// list.
func regroupAPIDocsByResource(categories []apiCategoryDoc) []apiCategoryDoc {
	grouped := []apiCategoryDoc{
		{Key: "articles", Name: "文章", Description: "文章公开列表、详情、归档、搜索，以及后台文章分页筛选与增删改查。"},
		{Key: "categories", Name: "分类", Description: "分类公开列表/详情，以及后台分类增删改查。"},
		{Key: "tags", Name: "标签", Description: "标签公开分页列表/详情，以及后台标签增删改查。"},
		{Key: "subjects", Name: "专题", Description: "专题公开列表/详情（含主题目录树），以及后台专题增删改查。"},
		{Key: "topics", Name: "主题", Description: "主题公开列表与后台主题增删改查。"},
		{Key: "notes", Name: "便签", Description: "便签公开列表与后台便签增删改查。"},
		{Key: "friend_links", Name: "友链", Description: "友链公开展示、在线申请与后台友链增删改查。"},
		{Key: "menu_links", Name: "个人外链", Description: "个人外链公开查询与后台增删改查。"},
		{Key: "about", Name: "关于页面", Description: "关于页面公开渲染读取与后台原文读写。"},
		{Key: "site_config", Name: "站点配置", Description: "站点配置、侧边栏聚合数据与后台站点配置读写。"},
		{Key: "auth_tokens", Name: "认证与访问令牌", Description: "管理员登录/退出/当前账号与访问令牌创建、列表、轮换、吊销、删除。"},
		{Key: "stats", Name: "访问统计与总览", Description: "页面访问上报、后台内容统计与访问统计概览。"},
		{Key: "docs_tools", Name: "文档与内容工具", Description: "接口文档、MCP 文档元数据、Markdown 渲染预览与图片上传。"},
		{Key: "seo_static", Name: "订阅与静态资源", Description: "RSS 订阅、Sitemap、robots.txt 与模型进化史单文件作品访问。"},
	}
	index := make(map[string]int, len(grouped))
	for i := range grouped {
		grouped[i].Endpoints = []apiEndpointDoc{}
		index[grouped[i].Key] = i
	}
	for _, cat := range categories {
		for _, ep := range cat.Endpoints {
			if idx, ok := index[apiResourceKey(ep.Path)]; ok {
				grouped[idx].Endpoints = append(grouped[idx].Endpoints, ep)
			}
		}
	}
	out := make([]apiCategoryDoc, 0, len(grouped))
	for _, cat := range grouped {
		if len(cat.Endpoints) > 0 {
			out = append(out, cat)
		}
	}
	return out
}

func (s *Server) buildMCPDocs() mcpDocsResponse {
	siteURL := strings.TrimRight(s.cfg.SiteURL, "/")
	categoryOrder := []struct{ Key, Name string }{
		{"articles", "文章"},
		{"categories", "分类"},
		{"tags", "标签"},
		{"subjects", "专题"},
		{"topics", "主题"},
		{"notes", "便签"},
		{"friend_links", "友链"},
		{"menu_links", "个人外链"},
		{"about", "关于页面"},
		{"site_config", "站点配置"},
		{"system", "系统与统计"},
	}
	categories := make([]mcpCategoryDoc, 0, len(categoryOrder))
	readOnly, writeCount := 0, 0
	for _, cat := range categoryOrder {
		doc := mcpCategoryDoc{Key: cat.Key, Name: cat.Name, Tools: []mcpToolDoc{}}
		for _, tool := range mcpTools {
			if tool.Category != cat.Key {
				continue
			}
			if tool.ReadOnly {
				readOnly++
			} else {
				writeCount++
			}
			permission, minRole := "只读", "只读"
			if !tool.ReadOnly {
				permission, minRole = "写入", "管理"
			}
			doc.Tools = append(doc.Tools, mcpToolDoc{
				Name: tool.Name, Title: tool.Title, Description: tool.Description,
				Permission: permission, MinRole: minRole,
				ReadOnly: tool.ReadOnly, InputSchema: tool.InputSchema,
			})
		}
		categories = append(categories, doc)
	}
	return mcpDocsResponse{
		Endpoint:        siteURL + "/mcp",
		Method:          "POST",
		Transport:       "HTTP JSON-RPC 2.0",
		ProtocolVersion: mcpLatestProtocolVersion,
		AuthMethods: []string{
			"Authorization: Bearer <访问令牌>（在管理后台「开发与对接 → 访问令牌」创建，支持过期时间；只读令牌仅可查询，管理令牌可执行写入）",
			"Cookie: izone_admin=<管理员登录 Cookie>（管理后台登录态，等价于管理令牌）",
		},
		Methods:       []string{"initialize", "notifications/initialized", "ping", "tools/list", "tools/call"},
		TotalTools:    len(mcpTools),
		ReadOnlyTools: readOnly,
		WriteTools:    writeCount,
		Categories:    categories,
	}
}

func (s *Server) handleAdminAPIDocs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.buildAPIDocs())
}

func (s *Server) handleAdminMCPDocs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.buildMCPDocs())
}
