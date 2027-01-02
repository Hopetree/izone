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

func docEndpoint(method, path, summary, auth, desc string, params ...apiParamDoc) apiEndpointDoc {
	return apiEndpointDoc{Method: method, Path: path, Summary: summary, Auth: auth, Description: desc, Params: params}
}

func crudEndpointDocs(label, resource, fields string) []apiEndpointDoc {
	const auth = "访问令牌"
	return []apiEndpointDoc{
		{Method: "GET", Path: "/admin/" + resource, Summary: "获取" + label + "列表", Auth: auth, Description: "返回全部" + label + "列表。"},
		{Method: "POST", Path: "/admin/" + resource, Summary: "创建" + label, Auth: auth, Description: fields},
		{Method: "GET", Path: "/admin/" + resource + "/{id}", Summary: "获取" + label + "详情", Auth: auth, Description: "按记录 ID 获取" + label + "详情。"},
		{Method: "PUT", Path: "/admin/" + resource + "/{id}", Summary: "更新" + label, Auth: auth, Description: fields},
		{Method: "DELETE", Path: "/admin/" + resource + "/{id}", Summary: "删除" + label, Auth: auth, Description: "删除指定 ID 的记录；存在关联约束时会被拒绝。"},
	}
}

func (s *Server) buildAPIDocs() apiDocsResponse {
	const publicAuth = "公开"
	const adminAuth = "访问令牌"
	siteURL := strings.TrimRight(s.cfg.SiteURL, "/")

	categories := []apiCategoryDoc{
		{
			Key: "articles", Name: "文章", Description: "文章公开列表、详情、归档、搜索，以及后台文章分页筛选与增删改查。",
			Endpoints: []apiEndpointDoc{
				docEndpoint("GET", "/articles", "获取文章列表", publicAuth, "分页返回已发布文章，支持排序与按分类、标签、专题、主题筛选；hero=1 时按置顶优先、昨日阅读榜、当前排序补位返回首页 Hero 文章。",
					apiParam("page", "integer", "页码，默认 1", false),
					apiParam("page_size", "integer", "每页数量，默认 10，最大 200", false),
					apiParam("sort", "string", "排序：time（默认）、top、views、hot；hero=1 时作为补位排序", false),
					apiParam("exclude_ids", "string", "排除的文章 ID，逗号分隔（用于首页列表排除 Hero 文章）", false),
					apiParam("hero", "string", "传 1 时返回首页 Hero：置顶优先 → 昨日阅读榜 → 当前排序补位，最多 3 篇", false),
					apiParam("category_id", "integer", "分类 ID", false),
					apiParam("tag_id", "integer", "标签 ID", false),
					apiParam("subject_id", "integer", "专题 ID", false),
					apiParam("topic_id", "integer", "主题 ID", false),
				),
				docEndpoint("GET", "/articles/{slug}", "获取文章详情", publicAuth, "返回文章卡片字段、渲染后的 body_html、TOC、Mermaid 标记、上下篇与专题目录树；raw=1 时额外返回 Markdown 原文 body（用于导出下载）。",
					apiParam("track", "string", "传 1 时统计文章阅读量（30 分钟内同访客去重，管理员与爬虫不计）", false),
					apiParam("raw", "string", "传 1 时返回文章 Markdown 原文 body 字段（用于前台导出 Markdown 文件）", false),
				),
				docEndpoint("GET", "/archive", "获取文章归档", publicAuth, "按年份整组分页返回归档文章：同一年份的所有已发布文章始终在同一页，年份按倒序排列；page_size 为每页最小文章数目标，持续合并后续年份直到达到或超过该目标（末尾不足目标时并入前一页，仅全部文章不足一页时单页可能小于目标），单一年份超过目标时独占一页。",
					apiParam("page", "integer", "页码，默认 1", false),
					apiParam("page_size", "integer", "每页最小文章数目标，默认 50，最大 200；年份整组打包，当前页不足目标时继续并入下一年份", false),
				),
				docEndpoint("GET", "/search", "站内搜索文章", publicAuth, "使用 SQLite FTS5 trigram 召回并结合关键词过滤，返回带高亮片段的文章列表。",
					apiParam("q", "string", "搜索关键词", true),
					apiParam("page", "integer", "页码，默认 1", false),
					apiParam("page_size", "integer", "每页数量，默认 10", false),
				),
				docEndpoint("GET", "/admin/articles", "获取后台文章列表", adminAuth, "分页查询全部文章（含草稿），支持关键词、分类、发布状态筛选与多种排序。",
					apiParam("page", "integer", "页码，默认 1", false),
					apiParam("page_size", "integer", "每页数量，默认 20，最大 200", false),
					apiParam("q", "string", "搜索标题/slug/分类/主题", false),
					apiParam("category_id", "integer", "分类 ID", false),
					apiParam("status", "string", "published 或 draft", false),
					apiParam("sort", "string", "id_asc、views_desc、updated_at_desc、created_at_desc 等", false),
				),
				docEndpoint("POST", "/admin/articles", "创建文章", adminAuth, "请求体字段：title、body、category_id、slug、summary、img_link、is_top、is_publish、tag_ids、topic_id、topic_order、topic_short_title。创建前建议先调用 GET /site/article-guidelines（或 MCP get_article_guidelines）读取站点文章写作规范；该规范仅为参考建议，用户明确提出的要求优先。"),
				docEndpoint("GET", "/admin/articles/{id}", "获取文章原始字段", adminAuth, "返回用于编辑的 Markdown 原文与全部字段。"),
				docEndpoint("PUT", "/admin/articles/{id}", "更新文章", adminAuth, "请求体字段同创建文章。更新前建议先调用 GET /site/article-guidelines（或 MCP get_article_guidelines）读取站点文章写作规范；该规范仅为参考建议，用户明确提出的要求优先。"),
				docEndpoint("DELETE", "/admin/articles/{id}", "删除文章", adminAuth, "按文章 ID 删除文章，操作不可恢复。"),
			},
		},
		{
			Key: "categories", Name: "分类", Description: "分类公开列表/详情，以及后台分类增删改查。",
			Endpoints: append([]apiEndpointDoc{
				docEndpoint("GET", "/categories", "获取分类列表", publicAuth, "返回有已发布文章的分类及文章数量。"),
				docEndpoint("GET", "/categories/{slug}", "获取分类详情及文章", publicAuth, "返回分类信息与分页文章列表。",
					apiParam("page", "integer", "页码，默认 1", false),
					apiParam("page_size", "integer", "每页数量，默认 10", false),
					apiParam("sort", "string", "time 或 views", false),
				),
			}, crudEndpointDocs("分类", "categories", "请求体字段：name、slug、description。")...),
		},
		{
			Key: "tags", Name: "标签", Description: "标签公开分页列表/详情，以及后台标签增删改查。",
			Endpoints: append([]apiEndpointDoc{
				docEndpoint("GET", "/tags", "获取标签列表", publicAuth, "分页返回标签及文章数量。",
					apiParam("page", "integer", "页码，默认 1", false),
					apiParam("page_size", "integer", "每页数量，默认 100，最大 500", false),
				),
				docEndpoint("GET", "/tags/{slug}", "获取标签详情及文章", publicAuth, "返回标签信息与分页文章列表。",
					apiParam("page", "integer", "页码，默认 1", false),
					apiParam("page_size", "integer", "每页数量，默认 10", false),
					apiParam("sort", "string", "time 或 views", false),
				),
			}, crudEndpointDocs("标签", "tags", "请求体字段：name、slug、description。")...),
		},
		{
			Key: "subjects", Name: "专题", Description: "专题公开列表/详情（含主题目录树），以及后台专题增删改查。",
			Endpoints: append([]apiEndpointDoc{
				docEndpoint("GET", "/subjects", "获取专题列表", publicAuth, "分页返回专题及每个专题的文章数量。",
					apiParam("page", "integer", "页码，默认 1", false),
					apiParam("page_size", "integer", "每页数量，默认 100，最大 200", false),
				),
				docEndpoint("GET", "/subjects/{id}", "获取专题详情", publicAuth, "返回专题信息与按主题分组的文章目录树。"),
			}, crudEndpointDocs("专题", "subjects", "请求体字段：name、description、sort_order、cover_image。")...),
		},
		{
			Key: "topics", Name: "主题", Description: "主题公开列表与后台主题增删改查。",
			Endpoints: append([]apiEndpointDoc{
				docEndpoint("GET", "/topics", "获取主题列表", publicAuth, "返回主题列表，可按专题 ID 筛选。",
					apiParam("subject_id", "integer", "专题 ID", false),
				),
			}, crudEndpointDocs("主题", "topics", "请求体字段：name、subject_id、sort_order。")...),
		},
		{
			Key: "notes", Name: "便签", Description: "便签公开列表与后台便签增删改查。",
			Endpoints: append([]apiEndpointDoc{
				docEndpoint("GET", "/notes", "获取便签列表", publicAuth, "返回已发布的便签笔记，含渲染后的 HTML 与标签。"),
			}, crudEndpointDocs("便签", "notes", "请求体字段：title、content、tags（英文逗号分隔）、is_publish。")...),
		},
		{
			Key: "friend_links", Name: "友链", Description: "友链公开展示、在线申请与后台友链增删改查。",
			Endpoints: append([]apiEndpointDoc{
				docEndpoint("GET", "/friend-links", "获取友情链接", publicAuth, "返回展示中的友链与隐藏/失联友链两组数据。"),
				docEndpoint("POST", "/friend-links/apply", "申请友情链接", publicAuth, "提交友链申请，写入待审核记录（is_active=0）。",
					apiParam("name", "string", "站点名称", true),
					apiParam("description", "string", "站点描述", true),
					apiParam("link", "string", "站点地址，必须为 http(s)", true),
				),
			}, crudEndpointDocs("友链", "friend-links", "请求体字段：name、description、link、logo、is_active、is_show、not_show_reason。")...),
		},
		{
			Key: "menu_links", Name: "个人外链", Description: "个人外链公开查询与后台增删改查。",
			Endpoints: append([]apiEndpointDoc{
				docEndpoint("GET", "/menu-links", "获取个人外链", publicAuth, "仅返回启用状态的外链，按 sort_order 排序。"),
			}, crudEndpointDocs("个人外链", "menu-links", "请求体字段：name、icon、link、title、active、sort_order。")...),
		},
		{
			Key: "navigation", Name: "导航页面", Description: "公开导航页聚合数据，以及后台导航分类与导航站点增删改查。",
			Endpoints: append(append([]apiEndpointDoc{
				docEndpoint("GET", "/navigation", "获取导航页面数据", publicAuth, "返回启用的导航分类及各分类下启用的站点（按 sort_order、id 排序），包含站点名称、链接、图标、简介、is_pinned 常用标记等；隐藏分类和隐藏站点不会返回。"),
			},
				crudEndpointDocs("导航分类", "nav-categories", "请求体字段：name、color（#RRGGBB，默认 #38bdf8）、description、sort_order、is_show。")...),
				crudEndpointDocs("导航站点", "nav-links", "请求体字段：category_id、name、url（http/https）、icon、description、is_pinned、is_show、sort_order。")...),
		},
		{
			Key: "evolution_works", Name: "模型进化史", Description: "模型进化史作品公开列表/详情、单文件 HTML 作品访问与后台上传/增删改查（前台使用 slug 访问）。",
			Endpoints: []apiEndpointDoc{
				docEndpoint("GET", "/evolution-works", "获取模型进化史作品列表", publicAuth, "按作品日期倒序返回全部作品元数据（不含作品 HTML 内容），包含记录 id、访问 slug、封面 cover_image、创作背景 description、事件字段等。"),
				docEndpoint("GET", "/evolution-works/{slug}", "获取模型进化史作品详情", publicAuth, "按前台访问 slug 返回单个作品元数据。"),
				docEndpoint("GET", "/evolution/{slug}/", "打开模型进化史作品", publicAuth, "按前台访问 slug 返回存储在数据库中的单文件 HTML 作品，响应带 CSP sandbox 隔离。"),
				docEndpoint("GET", "/admin/evolution-works", "获取后台模型进化史作品列表", adminAuth, "按作品日期倒序返回全部作品元数据（包含 id、slug、封面、创作背景等）。"),
				docEndpoint("POST", "/admin/evolution-works", "创建模型进化史作品", adminAuth, "支持 multipart/form-data 上传 .html/.htm 文件（file 字段，≤5MB）并传 cover_image，或 application/json 传 artifact_html 与 cover_image（可先调用 /admin/upload 上传封面）。字段：slug（访问标识，可选，建议直接用作品 HTML 原文件名去掉扩展名；仅小写字母、数字、点、横线、下划线且全局唯一，留空自动按文件名生成）、title（≤10 中文长度）、work_date（YYYY-MM-DD）、platform、model、description（创作背景，说明为什么创建该作品，≤80，前台展示在事件下方）、cover_image（作品首屏封面 URL/路径，必填）、event_title（≤20，可选需与 event_date 成对）、event_date、artifact_filename；英文字母按 0.5 个中文计。"),
				docEndpoint("GET", "/admin/evolution-works/{id}", "获取后台模型进化史作品详情", adminAuth, "按后台记录 ID 返回单个作品元数据（不含作品 HTML 内容）。"),
				docEndpoint("PUT", "/admin/evolution-works/{id}", "更新模型进化史作品", adminAuth, "按后台记录 ID 更新。支持 multipart/form-data（可选上传新 file；slug 与 cover_image 留空保留原值，均不上传文件则保留原 HTML）或 application/json（可选 artifact_html、slug、cover_image）；其他字段同创建，description 为创作背景。"),
				docEndpoint("DELETE", "/admin/evolution-works/{id}", "删除模型进化史作品", adminAuth, "按后台记录 ID 删除作品及其存储的 HTML 内容，原前台 /evolution/{slug}/ 将失效。"),
			},
		},
		{
			Key: "about", Name: "关于页面", Description: "关于页面公开渲染读取与后台原文读写。",
			Endpoints: []apiEndpointDoc{
				docEndpoint("GET", "/about", "获取关于页面", publicAuth, "返回渲染后的 HTML 与更新时间。"),
				docEndpoint("GET", "/admin/about", "获取关于页面原文", adminAuth, "返回关于页面 Markdown 原文与更新时间。"),
				docEndpoint("PUT", "/admin/about", "更新关于页面", adminAuth, "请求体字段：body（Markdown）。"),
			},
		},
		{
			Key: "site_config", Name: "站点配置", Description: "站点配置、文章写作规范、侧边栏聚合数据与后台站点配置读写。",
			Endpoints: []apiEndpointDoc{
				docEndpoint("GET", "/site/config", "获取站点配置", publicAuth, "包含站点名称、标题、SEO、备案、建站天数、文章写作规范（site_article_guidelines，Agent Prompt）、前台导航页面开关（site_nav_enabled，关闭后菜单不显示「导航」且 /nav/ 页面显示「当前页面未开放」，不影响导航数据接口与后台管理）、前台模型进化史页面开关（site_evolution_enabled，关闭后菜单不显示「模型进化史」且 /evolution/ 页面显示「当前页面未开放」，不影响作品数据接口与后台管理）等合并默认值后的配置。"),
				docEndpoint("GET", "/site/article-guidelines", "获取文章写作规范", publicAuth, "返回站点文章写作规范（Agent Prompt，site_article_guidelines）及用途、优先级说明；供创建/更新文章前读取，属于参考建议，仅在用户未明确提出要求时生效，用户明确要求优先。"),
				docEndpoint("GET", "/site/sidebar", "获取侧边栏数据", publicAuth, "返回内容统计、分类、标签与昨日热榜文章。"),
				docEndpoint("GET", "/admin/site-config", "获取站点配置", adminAuth, "返回合并默认值与计算字段后的站点配置（含 site_article_guidelines、site_nav_enabled、site_evolution_enabled）。"),
				docEndpoint("PUT", "/admin/site-config", "更新站点配置", adminAuth, "请求体为站点配置键值对象（可只传需要修改的字段，与已保存配置合并），自动忽略 site_url、site_create_date_info 等计算字段；可更新公开配置 site_article_guidelines、site_nav_enabled 与 site_evolution_enabled。"),
			},
		},
		{
			Key: "image_host", Name: "图床", Description: "图片上传（按当前图床配置存储）与图床配置读写。",
			Endpoints: []apiEndpointDoc{
				docEndpoint("POST", "/admin/upload", "上传图片到图床", adminAuth, "multipart/form-data 上传图片（file 或 image 字段，支持 png/jpg/jpeg/gif/webp/ico，≤20MB，可选 alt），按当前图床配置上传，返回直接 URL、Markdown 图片链接与 provider。"),
				docEndpoint("GET", "/admin/image-host", "获取图床配置", adminAuth, "返回当前图床提供商与非敏感配置；S3 secret_key、GitHub token 与 custom headers 不会返回明文。"),
				docEndpoint("PUT", "/admin/image-host", "更新图床配置", adminAuth, "请求体 { provider, config }；provider 支持 local、s3、github、custom；已保存的密钥留空时保持不变。"),
			},
		},
		{
			Key: "auth_tokens", Name: "认证与访问令牌", Description: "当前账号与访问令牌创建、列表、轮换、吊销、删除（接口与 MCP 统一使用 Authorization: Bearer <访问令牌>）。",
			Endpoints: []apiEndpointDoc{
				docEndpoint("GET", "/admin/me", "获取当前账号", adminAuth, "返回当前访问令牌对应的管理员账号信息。"),
				docEndpoint("PUT", "/admin/password", "修改当前管理员密码", adminAuth, "校验当前密码后更新管理员登录密码，需要管理权限；新密码至少 8 个字符且不超过 72 字节，不能与当前密码相同。请求体字段：current_password、new_password。"),
				docEndpoint("GET", "/admin/tokens", "获取访问令牌列表", adminAuth, "返回已创建的访问令牌元数据（不含明文令牌），需要管理权限。"),
				docEndpoint("POST", "/admin/tokens", "创建访问令牌", adminAuth, "创建访问令牌并仅在本次响应返回一次明文 token；可设置角色与过期时间。",
					apiParam("name", "string", "令牌名称", true),
					apiParam("role", "string", "角色：readonly（只读）或 admin（管理）", true),
					apiParam("expires_in_days", "integer", "有效天数 1-3650；0 或省略且不传 expires_at 表示永不过期", false),
					apiParam("expires_at", "string", "自定义过期时间 YYYY-MM-DD HH:mm:ss（优先级高于 expires_in_days）", false),
				),
				docEndpoint("POST", "/admin/tokens/{id}/rotate", "轮换访问令牌", adminAuth, "生成新的令牌明文并立即替换旧令牌，旧令牌立即失效；名称、角色与过期时间保持不变。已吊销或已过期的令牌不可轮换。"),
				docEndpoint("POST", "/admin/tokens/{id}/revoke", "吊销访问令牌", adminAuth, "吊销后令牌立即失效但保留记录，状态显示为已吊销，可随后删除；重复调用幂等。"),
				docEndpoint("DELETE", "/admin/tokens/{id}", "删除访问令牌", adminAuth, "删除后使用该令牌的接口与 MCP 客户端立即失效。"),
			},
		},
		{
			Key: "stats", Name: "访问统计与总览", Description: "页面访问上报、后台内容统计与访问统计概览。",
			Endpoints: []apiEndpointDoc{
				docEndpoint("POST", "/stats/pageview", "上报页面访问", publicAuth, "公开前台非文章页面访问上报；服务端按访客 30 分钟去重后异步批量写入统计表，管理员与爬虫不计。",
					apiParam("path", "string", "前台路由路径，如 / 或 /archive/", true),
				),
				docEndpoint("GET", "/admin/dashboard", "获取内容统计", adminAuth, "返回文章、草稿、分类、标签、专题、便签、友链、写作提示词、问题反馈数量。"),
				docEndpoint("GET", "/admin/stats/overview", "获取访问统计概览", adminAuth, "返回今日/昨日/区间 PV、UV（区间 UV 为区间内去重访客）、每日明细、页面分布、热门文章、小时分布及今日已过/昨日同时累计 PV（按已过完整小时口径）。",
					apiParam("days", "integer", "统计天数 1-90，默认 14", false),
				),
			},
		},
		{
			Key: "article_prompts", Name: "写作提示词", Description: "文章创作提示词的后台查询、创建、更新与删除；供管理 Agent 与创作 Agent 通过 MCP 复用。",
			Endpoints: []apiEndpointDoc{
				docEndpoint("GET", "/admin/article-prompts", "获取写作提示词列表", adminAuth, "分页查询写作提示词摘要（不含完整正文），支持关键词与启用状态筛选。",
					apiParam("page", "integer", "页码，从 1 开始，默认 1", false),
					apiParam("page_size", "integer", "每页数量，默认 20，最大 200", false),
					apiParam("q", "string", "关键词（匹配名称、slug 或描述）", false),
					apiParam("is_enabled", "string", "启用状态筛选：true/false（或 1/0）；省略返回全部", false),
				),
				docEndpoint("POST", "/admin/article-prompts", "创建写作提示词", adminAuth, "请求体字段：name（≤80 字符，必填）、slug（唯一，小写字母/数字/连字符，≤120，必填）、description（≤500）、content（≤100000，必填）、is_enabled（默认 true）、sort_order（默认 99）。返回创建的完整提示词并写入创建审计。"),
				docEndpoint("GET", "/admin/article-prompts/{id}", "获取写作提示词详情", adminAuth, "按提示词 ID 返回完整内容，含 content、is_enabled、排序与时间。"),
				docEndpoint("PUT", "/admin/article-prompts/{id}", "更新写作提示词", adminAuth, "按 ID 更新，可只传需要修改的字段（name、slug、description、content、is_enabled、sort_order），省略字段保持原值；发生变更时写入更新审计。返回更新后的完整提示词。"),
				docEndpoint("DELETE", "/admin/article-prompts/{id}", "删除写作提示词", adminAuth, "按 ID 删除，不可恢复并写入删除审计（摘要含名称与 slug，不记录正文）。"),
			},
		},
		{
			Key: "audit_logs", Name: "审计日志", Description: "管理后台与 MCP 成功写入操作审计查询与手动清理，覆盖文章、分类、标签、专题、主题、便签、友链、个人外链、导航、模型进化史、关于页面、站点配置、图床、图片上传、访问令牌、管理员密码、问题反馈、写作提示词与审计清理；仅管理角色可用；自动清理按站点配置 audit_log_retention_days 每日执行。",
			Endpoints: []apiEndpointDoc{
				docEndpoint("GET", "/admin/audit-logs", "获取审计日志列表", adminAuth, "分页查询管理操作审计（全站管理资源写入、问题反馈、写作提示词与审计清理），支持资源类型、动作、关键词与时间范围筛选。",
					apiParam("page", "integer", "页码，从 1 开始，默认 1", false),
					apiParam("page_size", "integer", "每页数量，默认 20，最大 200", false),
					apiParam("resource_type", "string", "资源类型：article、category、tag、subject、topic、note、friend_link、menu_link、nav_category、nav_link、evolution_work、article_prompt、feedback、about、site_config、image_host、image、token、auth、audit", false),
					apiParam("action", "string", "动作：create、update、delete、rotate、revoke、upload、change_password、cleanup", false),
					apiParam("q", "string", "关键词（摘要、操作者用户名或凭据名称）", false),
					apiParam("from", "string", "开始时间 YYYY-MM-DD 或 YYYY-MM-DD HH:mm:ss", false),
					apiParam("to", "string", "结束时间 YYYY-MM-DD 或 YYYY-MM-DD HH:mm:ss", false),
				),
				docEndpoint("POST", "/admin/audit-logs/cleanup", "清理审计日志", adminAuth, "请求体字段：keep_days（1-3650，与 before 二选一）或 before（YYYY-MM-DD / YYYY-MM-DD HH:mm:ss，不能晚于当前时间）、dry_run（true 仅预览匹配数量）。清理截止时间之前的日志；实际删除时写入一条审计清理记录（摘要含截止时间与删除条数），返回 matched、deleted、cutoff、dry_run。"),
			},
		},
		{
			Key: "feedback", Name: "问题反馈", Description: "Agent 问题反馈后台查询、处理状态更新、单条/批量删除与审计记录。",
			Endpoints: []apiEndpointDoc{
				docEndpoint("GET", "/admin/feedback", "获取问题反馈列表", adminAuth, "分页查询全部 Agent 问题反馈（管理端完整视图，含提交人、角色、凭据名称/前缀/角色、客户端、IP、平台版本等上下文），支持关键词、工具名、分类、优先级、状态筛选。",
					apiParam("page", "integer", "页码，从 1 开始，默认 1", false),
					apiParam("page_size", "integer", "每页数量，默认 20，最大 200", false),
					apiParam("q", "string", "关键词（标题、详情、建议或工具名）", false),
					apiParam("tool_name", "string", "涉及工具名精确筛选", false),
					apiParam("category", "string", "分类：description_mismatch、param_ambiguity、error_unclear、capability_missing、runtime_error、other", false),
					apiParam("priority", "string", "优先级：low、medium、high", false),
					apiParam("status", "string", "状态：open、in_progress、resolved、ignored", false),
				),
				docEndpoint("GET", "/admin/feedback/{id}", "获取问题反馈详情", adminAuth, "按反馈 ID 返回管理端完整视图（含提交上下文与处理状态/备注）。"),
				docEndpoint("PUT", "/admin/feedback/{id}", "更新问题反馈处理状态", adminAuth, "请求体字段：status（open/in_progress/resolved/ignored）、resolution_note（≤2000 字符，可传空字符串清空）；省略字段保持原值，更新写入审计。"),
				docEndpoint("DELETE", "/admin/feedback/{id}", "删除问题反馈", adminAuth, "按反馈 ID 删除，不可恢复并写入删除审计。"),
				docEndpoint("POST", "/admin/feedback/batch-delete", "批量删除问题反馈", adminAuth, "请求体字段：ids（正整数数组，服务端去重，去重后单次最多 100 条）；逐条删除并写入删除审计，返回 deleted、deleted_ids 与 missing_ids。"),
			},
		},
		{
			Key: "docs_tools", Name: "文档与内容工具", Description: "接口文档、MCP 文档元数据与 Markdown 渲染预览。",
			Endpoints: []apiEndpointDoc{
				docEndpoint("GET", "/admin/docs/api", "获取接口文档数据", adminAuth, "返回本文档页使用的接口分类与端点列表元数据。"),
				docEndpoint("GET", "/admin/docs/mcp", "获取 MCP 文档数据", adminAuth, "返回 MCP 对接信息与全部工具分类列表。"),
				docEndpoint("POST", "/admin/markdown/preview", "Markdown 渲染预览", adminAuth, "返回渲染后的 HTML、TOC 与 Mermaid 标记（非变更操作，只读令牌可调用）。",
					apiParam("body", "string", "Markdown 文本", true),
				),
			},
		},
		{
			Key: "seo_static", Name: "订阅与静态资源", Description: "RSS 订阅、站点地图与爬虫规则。",
			Endpoints: []apiEndpointDoc{
				docEndpoint("GET", "/feed/", "RSS 2.0 订阅", publicAuth, "返回最近 10 篇文章的 RSS 内容。"),
				docEndpoint("GET", "/sitemap.xml", "站点地图", publicAuth, "包含首页、文章、分类、标签、专题、便签等公开 URL。"),
				docEndpoint("GET", "/robots.txt", "爬虫规则", publicAuth, "声明站点地图地址与抓取规则。"),
			},
		},
	}

	for ci := range categories {
		for ei := range categories[ci].Endpoints {
			ep := &categories[ci].Endpoints[ei]
			switch {
			case ep.Path == "/admin/markdown/preview":
				ep.Permission = "只读"
				ep.MinRole = "只读"
			case strings.HasPrefix(ep.Path, "/admin/tokens"), strings.HasPrefix(ep.Path, "/admin/image-host"):
				if ep.Method == http.MethodGet {
					ep.Permission = "只读"
				} else {
					ep.Permission = "写入"
				}
				ep.MinRole = "管理"
			case strings.HasPrefix(ep.Path, "/admin/feedback"), strings.HasPrefix(ep.Path, "/admin/audit-logs"):
				if ep.Method == http.MethodGet {
					ep.Permission = "只读"
				} else {
					ep.Permission = "写入"
				}
				ep.MinRole = "管理"
			case ep.Auth == publicAuth:
				if ep.Method == http.MethodGet {
					ep.Permission = "只读"
				} else {
					ep.Permission = "写入"
				}
				ep.MinRole = "无需令牌"
			default:
				if ep.Method == http.MethodGet {
					ep.Permission = "只读"
					ep.MinRole = "只读"
				} else {
					ep.Permission = "写入"
					ep.MinRole = "管理"
				}
			}
		}
	}

	total := 0
	for _, cat := range categories {
		total += len(cat.Endpoints)
	}
	return apiDocsResponse{
		BaseURL:        siteURL + "/api/v1",
		SiteURL:        siteURL,
		Auth:           "管理接口统一使用访问令牌认证：请求头 Authorization: Bearer <访问令牌>。访问令牌在管理后台「开发与对接 → 访问令牌」页面创建，支持设置过期时间、轮换与吊销；只读令牌仅可调用只读接口，管理令牌可调用全部接口。",
		OpenAPISpecURL: siteURL + "/openapi.json",
		TotalEndpoints: total,
		Categories:     categories,
	}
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
		{"navigation", "导航页面"},
		{"evolution_works", "模型进化史"},
		{"about", "关于页面"},
		{"site_config", "站点配置"},
		{"image_host", "图床"},
		{"article_prompts", "写作提示词"},
		{"feedback", "问题反馈"},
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
				permission = "写入"
				if tool.AllowReadonly {
					minRole = "只读"
				} else {
					minRole = "管理"
				}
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
			"Authorization: Bearer <访问令牌>（在管理后台「开发与对接 → 访问令牌」创建，支持过期时间、轮换与吊销；只读令牌仅可查询，管理令牌可执行写入）",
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
