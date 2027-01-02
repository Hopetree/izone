package server

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/Hopetree/izone/internal/store"
)

const appVersion = "3.6.2-beta.1"

// ---------- schema helpers ----------

func oaObj(desc string, props map[string]any, required ...string) map[string]any {
	m := map[string]any{"type": "object", "properties": props}
	if desc != "" {
		m["description"] = desc
	}
	if len(required) > 0 {
		m["required"] = required
	}
	return m
}

func oaStr(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

func oaInt(desc string) map[string]any {
	return map[string]any{"type": "integer", "description": desc}
}

func oaBool(desc string) map[string]any {
	return map[string]any{"type": "boolean", "description": desc}
}

func oaNullableStr(desc string) map[string]any {
	return map[string]any{"type": "string", "nullable": true, "description": desc}
}

func oaNullableInt(desc string) map[string]any {
	return map[string]any{"type": "integer", "nullable": true, "description": desc}
}

func oaNullableObj(desc string, props map[string]any) map[string]any {
	m := oaObj(desc, props)
	m["nullable"] = true
	return m
}

func oaRef(name string) map[string]any {
	return map[string]any{"$ref": "#/components/schemas/" + name}
}

func oaArray(items map[string]any, desc string) map[string]any {
	m := map[string]any{"type": "array", "items": items}
	if desc != "" {
		m["description"] = desc
	}
	return m
}

func oaArrayRef(name, desc string) map[string]any {
	return oaArray(oaRef(name), desc)
}

func oaPageSchema(itemRef, desc string) map[string]any {
	return oaObj(desc, map[string]any{
		"items":     oaArrayRef(itemRef, "当前页数据"),
		"total":     oaInt("总记录数"),
		"page":      oaInt("当前页码"),
		"page_size": oaInt("每页数量"),
		"pages":     oaInt("总页数"),
	}, "items", "total", "page", "page_size", "pages")
}

func oaJSONBody(schema map[string]any) map[string]any {
	return map[string]any{
		"required": true,
		"content": map[string]any{
			"application/json": map[string]any{"schema": schema},
		},
	}
}

func oaJSONResp(desc string, schema map[string]any) map[string]any {
	r := map[string]any{"description": desc}
	if schema != nil {
		r["content"] = map[string]any{
			"application/json": map[string]any{"schema": schema},
		}
	}
	return r
}

func oaRawResp(desc, mediaType string, schema map[string]any) map[string]any {
	r := map[string]any{"description": desc}
	if schema != nil {
		r["content"] = map[string]any{
			mediaType: map[string]any{"schema": schema},
		}
	}
	return r
}

func oaErrorResp(desc string) map[string]any {
	return oaJSONResp(desc, oaRef("ErrorResponse"))
}

// ---------- components.schemas ----------

func oaSchemas() map[string]any {
	schemas := map[string]any{}
	set := func(name string, schema map[string]any) { schemas[name] = schema }

	set("ErrorResponse", oaObj("统一错误响应", map[string]any{
		"error": oaStr("错误说明"),
	}, "error"))

	set("User", oaObj("管理员账号信息", map[string]any{
		"id":           oaInt("管理员 ID"),
		"username":     oaStr("用户名"),
		"is_superuser": oaBool("是否超级管理员"),
		"created_at":   oaStr("创建时间（Asia/Shanghai，格式 YYYY-MM-DD HH:mm:ss）"),
	}, "id", "username"))

	set("Category", oaObj("文章分类", map[string]any{
		"id":          oaInt("分类 ID"),
		"name":        oaStr("分类名称"),
		"slug":        oaStr("分类 URL slug"),
		"description": oaStr("分类描述"),
		"total_num":   oaInt("该分类下已发布文章数量（部分接口返回）"),
		"created_at":  oaStr("创建时间"),
		"updated_at":  oaStr("更新时间"),
	}, "id", "name", "slug"))

	set("Tag", oaObj("文章标签", map[string]any{
		"id":          oaInt("标签 ID"),
		"name":        oaStr("标签名称"),
		"slug":        oaStr("标签 URL slug"),
		"description": oaStr("标签描述"),
		"total_num":   oaInt("该标签下已发布文章数量（部分接口返回）"),
		"created_at":  oaStr("创建时间"),
		"updated_at":  oaStr("更新时间"),
	}, "id", "name", "slug"))

	set("CategoryRef", oaObj("文章所属分类摘要", map[string]any{
		"id":   oaInt("分类 ID"),
		"name": oaStr("分类名称"),
		"slug": oaStr("分类 slug"),
	}, "id", "name", "slug"))

	set("Subject", oaObj("专题", map[string]any{
		"id":            oaInt("专题 ID（前台路径 /subject/{id}/）"),
		"name":          oaStr("专题名称"),
		"description":   oaStr("专题简介"),
		"sort_order":    oaInt("排序值，越小越靠前"),
		"cover_image":   oaStr("专题封面图路径"),
		"article_count": oaInt("专题下已发布文章数量"),
		"created_at":    oaStr("创建时间"),
		"updated_at":    oaStr("更新时间"),
	}, "id", "name"))

	set("ArticleCard", oaObj("文章卡片信息", map[string]any{
		"id":                oaInt("文章 ID"),
		"title":             oaStr("文章标题"),
		"summary":           oaStr("文章摘要"),
		"slug":              oaStr("文章 URL slug"),
		"img_link":          oaStr("封面图路径或 URL（约定 5:3 比例，推荐尺寸 500×300）"),
		"created_at":        oaStr("创建/首次发布时间"),
		"updated_at":        oaStr("更新时间"),
		"views":             oaInt("累计阅读量"),
		"is_top":            oaBool("是否置顶"),
		"is_publish":        oaBool("是否已发布"),
		"category":          oaRef("CategoryRef"),
		"tags":              oaArrayRef("Tag", "文章标签"),
		"url":               oaStr("文章前台路径（/article/{slug}/ 或 /subject/article/{slug}/）"),
		"topic_id":          oaNullableInt("所属主题 ID，非专题文章为空"),
		"topic_name":        oaStr("所属主题名称"),
		"topic_short_title": oaStr("专题内短标题"),
		"subject_id":        oaNullableInt("所属专题 ID"),
		"subject_name":      oaStr("所属专题名称"),
		"author_name":       oaStr("作者名称"),
	}, "id", "title", "slug", "category", "tags"))

	set("Topic", oaObj("专题主题", map[string]any{
		"id":           oaInt("主题 ID"),
		"name":         oaStr("主题名称"),
		"subject_id":   oaInt("所属专题 ID"),
		"subject_name": oaStr("所属专题名称"),
		"sort_order":   oaInt("排序值"),
		"created_at":   oaStr("创建时间"),
		"updated_at":   oaStr("更新时间"),
		"articles":     oaArrayRef("ArticleCard", "该主题下已发布文章（专题详情/主题含文章时返回）"),
	}, "id", "name", "subject_id"))

	navSchema := func(desc string) map[string]any {
		return oaNullableObj(desc, map[string]any{
			"id":    oaInt("文章 ID"),
			"title": oaStr("文章标题"),
			"slug":  oaStr("文章 slug"),
			"url":   oaStr("文章前台路径"),
		})
	}
	set("ArticleDetail", map[string]any{
		"description": "文章详情（含渲染后的 HTML、目录、上下篇与专题目录树；raw=1 时含 Markdown 原文）",
		"allOf": []any{
			oaRef("ArticleCard"),
			oaObj("", map[string]any{
				"body":         oaStr("文章 Markdown 原文（仅 raw=1 时返回，用于导出下载）"),
				"body_html":    oaStr("渲染后的文章 HTML"),
				"toc":          oaStr("文章目录 HTML 片段"),
				"has_mermaid":  oaBool("正文是否包含 Mermaid 图表"),
				"prev":         navSchema("上一篇"),
				"next":         navSchema("下一篇"),
				"subject_tree": oaArrayRef("Topic", "专题目录树（仅专题文章返回）"),
			}),
		},
	})

	set("AdminArticleListItem", oaObj("后台文章列表项", map[string]any{
		"id":          oaInt("文章 ID"),
		"title":       oaStr("标题"),
		"slug":        oaStr("slug"),
		"category":    oaStr("分类名称"),
		"category_id": oaInt("分类 ID"),
		"is_top":      oaBool("是否置顶"),
		"is_publish":  oaBool("是否发布"),
		"views":       oaInt("阅读量"),
		"topic_name":  oaStr("所属主题名称"),
		"topic_id":    oaNullableInt("所属主题 ID"),
		"updated_at":  oaStr("更新时间"),
		"created_at":  oaStr("创建时间"),
	}, "id", "title", "slug", "category_id"))

	set("AdminArticle", oaObj("后台文章完整字段", map[string]any{
		"id":                oaInt("文章 ID"),
		"title":             oaStr("标题"),
		"summary":           oaStr("摘要"),
		"body":              oaStr("Markdown 正文原文"),
		"slug":              oaStr("URL slug"),
		"img_link":          oaStr("封面图路径或 URL（约定 5:3，推荐尺寸 500×300）"),
		"is_top":            oaBool("是否置顶"),
		"is_publish":        oaBool("是否发布"),
		"category_id":       oaInt("分类 ID"),
		"topic_id":          oaNullableInt("所属主题 ID"),
		"topic_order":       oaNullableInt("专题内排序"),
		"topic_short_title": oaNullableStr("专题内短标题"),
		"views":             oaInt("累计阅读量"),
		"created_at":        oaStr("创建时间"),
		"updated_at":        oaStr("更新时间"),
		"tag_ids":           oaArray(oaInt("标签 ID"), "关联标签 ID 列表"),
	}, "id", "title", "body", "slug", "category_id"))

	set("AdminArticlesPage", oaPageSchema("AdminArticleListItem", "后台文章分页结果"))
	set("ArticlesPage", oaPageSchema("ArticleCard", "文章分页结果"))
	set("TagsPage", oaPageSchema("Tag", "标签分页结果"))
	set("SubjectsPage", oaPageSchema("Subject", "专题分页结果"))

	set("NotePublic", oaObj("前台便签", map[string]any{
		"id":         oaInt("便签 ID"),
		"title":      oaStr("标题"),
		"content":    oaStr("Markdown 内容"),
		"html":       oaStr("渲染后的 HTML"),
		"tags":       oaArray(oaStr("标签"), "标签列表"),
		"created_at": oaStr("创建时间"),
	}, "id", "title", "content"))

	set("NavCategory", oaObj("导航站点分类", map[string]any{
		"id":          oaInt("导航分类 ID"),
		"name":        oaStr("分类名称"),
		"color":       oaStr("分类标记颜色 #RRGGBB"),
		"description": oaStr("分类描述"),
		"sort_order":  oaInt("排序值，越小越靠前"),
		"is_show":     oaBool("是否在前台展示"),
		"link_count":  oaInt("该分类下的站点数量"),
		"created_at":  oaStr("创建时间"),
		"updated_at":  oaStr("更新时间"),
	}, "id", "name", "color", "sort_order", "is_show"))

	set("NavLink", oaObj("导航站点条目", map[string]any{
		"id":             oaInt("导航站点 ID"),
		"category_id":    oaInt("所属导航分类 ID"),
		"category_name":  oaStr("所属分类名称"),
		"category_color": oaStr("所属分类标记颜色"),
		"name":           oaStr("站点名称"),
		"url":            oaStr("站点链接（http:// 或 https://）"),
		"icon":           oaStr("站点图标 URL 或路径；空时前台按名称生成缩写图标"),
		"description":    oaStr("站点简介"),
		"is_pinned":      oaBool("是否加入常用推荐"),
		"is_show":        oaBool("是否在前台展示"),
		"sort_order":     oaInt("分类内排序值，越小越靠前"),
		"created_at":     oaStr("创建时间"),
		"updated_at":     oaStr("更新时间"),
	}, "id", "category_id", "name", "url", "is_pinned", "is_show", "sort_order"))

	set("NavCategoryWithLinks", oaObj("导航分类及其站点列表", map[string]any{
		"id":          oaInt("导航分类 ID"),
		"name":        oaStr("分类名称"),
		"color":       oaStr("分类标记颜色 #RRGGBB"),
		"description": oaStr("分类描述"),
		"sort_order":  oaInt("排序值，越小越靠前"),
		"is_show":     oaBool("是否在前台展示"),
		"link_count":  oaInt("该分类下当前返回的站点数量"),
		"links":       oaArrayRef("NavLink", "该分类下启用的站点列表（按 sort_order、id 排序）"),
	}, "id", "name", "color", "links"))

	set("NavigationResponse", oaObj("公开导航页面聚合数据", map[string]any{
		"categories": oaArrayRef("NavCategoryWithLinks", "启用的导航分类（仅包含有启用站点的分类）"),
		"total":      oaInt("返回的导航站点总数"),
	}, "categories", "total"))

	set("NavCategoryInput", oaObj("导航分类创建/更新请求体", map[string]any{
		"name":        oaStr("分类名称，必填"),
		"color":       oaStr("分类标记颜色 #RRGGBB，默认 #38bdf8"),
		"description": oaStr("分类描述"),
		"sort_order":  oaInt("排序值，越小越靠前，默认 99"),
		"is_show":     oaBool("是否在前台展示，默认 true"),
	}, "name"))

	set("NavLinkInput", oaObj("导航站点创建/更新请求体", map[string]any{
		"category_id": oaInt("所属导航分类 ID，必填"),
		"name":        oaStr("站点名称，必填"),
		"url":         oaStr("站点链接，必填，必须以 http:// 或 https:// 开头"),
		"icon":        oaStr("站点图标 URL 或路径，可留空"),
		"description": oaStr("站点简介"),
		"is_pinned":   oaBool("是否加入常用推荐，默认 false"),
		"is_show":     oaBool("是否在前台展示，默认 true"),
		"sort_order":  oaInt("分类内排序值，越小越靠前，默认 99"),
	}, "category_id", "name", "url"))

	set("NoteAdmin", oaObj("后台便签", map[string]any{
		"id":         oaInt("便签 ID"),
		"title":      oaStr("标题"),
		"content":    oaStr("Markdown 内容"),
		"tags":       oaStr("标签，英文逗号分隔"),
		"is_publish": oaBool("是否发布"),
		"created_at": oaStr("创建时间"),
		"updated_at": oaStr("更新时间"),
	}, "id", "title", "content"))

	set("FriendLink", oaObj("友情链接", map[string]any{
		"id":              oaInt("友链 ID"),
		"name":            oaStr("站点名称"),
		"description":     oaStr("站点描述"),
		"link":            oaStr("站点链接"),
		"logo":            oaStr("站点 Logo 路径"),
		"created_at":      oaStr("创建时间"),
		"is_active":       oaBool("是否启用"),
		"is_show":         oaBool("是否正常展示"),
		"not_show_reason": oaStr("隐藏/失联原因"),
		"home_url":        oaStr("站点主页 URL（由 link 解析）"),
	}, "id", "name", "link"))

	set("MenuLink", oaObj("导航个人外链", map[string]any{
		"id":         oaInt("外链 ID"),
		"name":       oaStr("名称"),
		"icon":       oaStr("图标键：github/link/global/code/home/book/star/cloud/tool"),
		"link":       oaStr("跳转链接"),
		"title":      oaStr("悬停提示"),
		"active":     oaBool("是否启用"),
		"sort_order": oaInt("排序值"),
	}, "id", "name", "link"))

	set("APIToken", oaObj("访问令牌元数据（不包含明文令牌）", map[string]any{
		"id":           oaInt("令牌 ID"),
		"name":         oaStr("令牌名称"),
		"token_prefix": oaStr("令牌前缀（展示识别用）"),
		"role":         map[string]any{"type": "string", "enum": []string{"readonly", "admin"}, "description": "令牌角色：readonly 只读，admin 管理"},
		"expires_at":   oaNullableStr("过期时间 YYYY-MM-DD HH:mm:ss；为空表示永不过期"),
		"revoked_at":   oaNullableStr("吊销时间 YYYY-MM-DD HH:mm:ss；非空表示已吊销"),
		"created_at":   oaStr("创建时间"),
		"last_used_at": oaNullableStr("最近使用时间"),
	}, "id", "name", "token_prefix", "role"))

	set("TokenCreatedResponse", oaObj("创建或轮换令牌的响应（token 明文仅本次返回）", map[string]any{
		"token": oaStr("令牌明文，格式 izt_...，请立即保存，仅返回一次"),
		"item":  oaRef("APIToken"),
	}, "token", "item"))

	set("TokenRevokedResponse", oaObj("吊销令牌响应", map[string]any{
		"item": oaRef("APIToken"),
	}, "item"))

	set("IDResponse", oaObj("创建或更新成功响应", map[string]any{
		"id": oaInt("记录 ID"),
	}, "id"))

	set("OkResponse", oaObj("操作成功响应", map[string]any{
		"ok": oaBool("固定为 true"),
	}, "ok"))

	set("SiteStats", oaObj("站点内容统计", map[string]any{
		"article":  oaInt("已发布文章数"),
		"subject":  oaInt("专题数"),
		"category": oaInt("分类数"),
		"tag":      oaInt("标签数"),
	}, "article", "subject", "category", "tag"))

	set("SiteConfig", oaObj("站点配置（合并默认值与计算字段）", map[string]any{
		"site_logo_name":           oaStr("站点名称"),
		"site_base_title":          oaStr("首页标题"),
		"site_end_title":           oaStr("标题后缀"),
		"site_description":         oaStr("站点描述"),
		"site_keywords":            oaStr("站点关键词"),
		"site_create_date":         oaStr("建站日期 YYYY-MM-DD"),
		"site_github":              oaStr("GitHub 地址"),
		"site_icp_number":          oaStr("ICP 备案号"),
		"site_http_type":           oaStr("站点协议 http 或 https"),
		"site_article_guidelines":  oaStr("文章写作规范（Agent Prompt），创建/更新文章前供 Agent 参考；仅在用户未明确提出要求时作为默认基础规范，用户明确要求优先"),
		"site_nav_enabled":         oaBool("是否启用前台导航页面（默认 true）：关闭后前台菜单不显示「导航」且 /nav/ 页面显示「当前页面未开放」，不影响导航数据接口与后台管理"),
		"site_evolution_enabled":   oaBool("是否启用前台模型进化史页面（默认 true）：关闭后前台菜单不显示「模型进化史」且 /evolution/ 页面显示「当前页面未开放」，不影响作品数据接口与后台管理"),
		"audit_log_retention_days": oaInt("审计日志自动清理保留天数，默认 90；0 表示关闭自动清理（仍可手动清理）"),
		"site_create_date_info":    oaStr("建站天数描述（只读计算字段）"),
		"site_create_year":         oaInt("建站年份（只读计算字段）"),
		"this_year":                oaInt("当前年份（只读计算字段）"),
		"site_url":                 oaStr("站点完整地址（只读计算字段）"),
	}))
	set("ArticleGuidelines", oaObj("站点文章写作规范（Agent Prompt）及说明", map[string]any{
		"site_article_guidelines": oaStr("站点文章写作规范 Markdown（Agent Prompt）；作为创建/更新文章前的默认参考规范"),
		"purpose":                 oaStr("该规范的用途说明"),
		"precedence":              oaStr("适用优先级：仅在用户未明确给出写作要求时作为默认基础规范，用户针对本次文章的明确要求优先覆盖本规范"),
	}, "site_article_guidelines", "purpose", "precedence"))

	set("SidebarResponse", oaObj("侧边栏聚合数据", map[string]any{
		"stats":      oaRef("SiteStats"),
		"categories": oaArrayRef("Category", "有已发布文章的分类"),
		"tags":       oaArrayRef("Tag", "热门标签（最多 50 个）"),
		"hot":        oaArrayRef("ArticleCard", "昨日热榜文章（最多 10 篇）"),
	}, "stats", "categories", "tags", "hot"))

	set("SearchItem", map[string]any{
		"description": "搜索结果项（文章卡片 + 高亮字段）",
		"allOf": []any{
			oaRef("ArticleCard"),
			oaObj("", map[string]any{
				"title_html":   oaStr("带 <span class=\"highlighted\"> 高亮标记的标题 HTML"),
				"snippet_html": oaStr("带高亮标记的摘要 HTML"),
			}),
		},
	})
	set("SearchResponse", oaObj("站内搜索结果", map[string]any{
		"query":     oaStr("搜索关键词"),
		"items":     oaArrayRef("SearchItem", "搜索结果列表"),
		"total":     oaInt("总记录数"),
		"page":      oaInt("当前页码"),
		"page_size": oaInt("每页数量"),
		"pages":     oaInt("总页数"),
	}, "query", "items", "total", "page", "page_size", "pages"))

	set("CategoryDetailResponse", oaObj("分类详情与文章列表", map[string]any{
		"category": oaRef("Category"),
		"articles": oaRef("ArticlesPage"),
	}, "category", "articles"))
	set("TagDetailResponse", oaObj("标签详情与文章列表", map[string]any{
		"tag":      oaRef("Tag"),
		"articles": oaRef("ArticlesPage"),
	}, "tag", "articles"))
	set("SubjectDetailResponse", oaObj("专题详情与主题文章目录", map[string]any{
		"subject": oaRef("Subject"),
		"topics":  oaArrayRef("Topic", "按主题分组的文章列表（仅返回含文章的主题）"),
	}, "subject", "topics"))

	set("FriendLinksResponse", oaObj("友情链接公开数据", map[string]any{
		"items":  oaArrayRef("FriendLink", "展示中的友链"),
		"hidden": oaArrayRef("FriendLink", "隐藏/失联友链"),
	}, "items", "hidden"))

	set("FriendApplyResponse", oaObj("友链申请提交结果", map[string]any{
		"code": oaInt("业务码，0 表示成功"),
		"data": oaObj("提交数据", map[string]any{
			"id": oaInt("新建的友链记录 ID"),
		}),
		"message": oaStr("提示信息"),
	}, "code", "data", "message"))

	set("PageviewResponse", oaObj("页面访问上报结果", map[string]any{
		"recorded": oaBool("是否已计入统计（重复访问、管理员、爬虫等返回 false）"),
	}, "recorded"))

	set("AboutPublic", oaObj("关于页面公开数据", map[string]any{
		"body_html":  oaStr("渲染后的 HTML"),
		"updated_at": oaStr("更新时间"),
	}, "body_html", "updated_at"))

	set("AboutAdmin", oaObj("关于页面后台数据", map[string]any{
		"body":       oaStr("Markdown 原文"),
		"updated_at": oaStr("更新时间"),
	}, "body", "updated_at"))

	set("DashboardCounts", oaObj("管理总览内容统计", map[string]any{
		"articles":        oaInt("文章总数"),
		"drafts":          oaInt("草稿数量"),
		"categories":      oaInt("分类数量"),
		"tags":            oaInt("标签数量"),
		"subjects":        oaInt("专题数量"),
		"notes":           oaInt("便签数量"),
		"friends":         oaInt("友链数量"),
		"article_prompts": oaInt("写作提示词数量"),
		"feedback":        oaInt("问题反馈数量"),
	}, "articles", "drafts", "categories", "tags", "subjects", "notes", "friends", "article_prompts", "feedback"))

	set("Feedback", oaObj("Agent 问题反馈（管理端完整视图，含提交上下文）", map[string]any{
		"id":                 oaInt("反馈 ID"),
		"category":           map[string]any{"type": "string", "enum": store.FeedbackCategories, "description": "分类：description_mismatch 描述不符、param_ambiguity 参数歧义、error_unclear 错误信息不清、capability_missing 能力缺失、runtime_error 运行时报错、other 其他"},
		"priority":           map[string]any{"type": "string", "enum": store.FeedbackPriorities, "description": "优先级/严重度：low 低、medium 中、high 高"},
		"tool_name":          oaStr("涉及工具名，平台级反馈可为空"),
		"title":              oaStr("反馈标题，最长 80 个字符"),
		"detail":             oaStr("问题详情，最长 2000 个字符"),
		"suggestion":         oaStr("改进建议，最长 1000 个字符"),
		"status":             map[string]any{"type": "string", "enum": store.FeedbackStatuses, "description": "处理状态：open 待处理、in_progress 处理中、resolved 已解决、ignored 已忽略"},
		"resolution_note":    oaStr("处理备注/回复，最长 2000 个字符"),
		"submitter_user_id":  oaInt("提交人用户 ID 快照"),
		"submitter_username": oaStr("提交人用户名快照"),
		"submitter_role":     oaStr("提交时的角色快照"),
		"token_id":           oaInt("提交令牌 ID 快照（非令牌调用为 0）"),
		"token_name":         oaStr("提交令牌名称快照"),
		"token_prefix":       oaStr("提交令牌前缀快照"),
		"token_role":         oaStr("提交令牌角色快照"),
		"client_name":        oaStr("客户端名称快照"),
		"client_version":     oaStr("客户端版本快照"),
		"client_user_agent":  oaStr("客户端 User-Agent 快照"),
		"client_ip":          oaStr("提交请求 IP 快照"),
		"platform_version":   oaStr("提交时平台版本快照"),
		"idempotency_key":    oaStr("可选幂等键（为空则未提供）"),
		"created_at":         oaStr("创建时间（Asia/Shanghai，格式 YYYY-MM-DD HH:mm:ss）"),
		"updated_at":         oaStr("更新时间"),
	}, "id", "category", "priority", "tool_name", "title", "detail", "suggestion", "status", "resolution_note", "submitter_user_id", "submitter_username", "submitter_role", "token_id", "token_name", "token_prefix", "token_role", "client_name", "client_version", "client_user_agent", "client_ip", "platform_version", "created_at", "updated_at"))
	set("FeedbackAgent", oaObj("Agent 问题反馈安全视图（不包含提交上下文）", map[string]any{
		"id":              oaInt("反馈 ID"),
		"category":        oaStr("分类"),
		"priority":        oaStr("优先级/严重度"),
		"tool_name":       oaStr("涉及工具名"),
		"title":           oaStr("反馈标题"),
		"detail":          oaStr("问题详情"),
		"suggestion":      oaStr("改进建议"),
		"status":          oaStr("处理状态"),
		"resolution_note": oaStr("处理备注/回复"),
		"is_mine":         oaBool("是否由当前访问令牌提交"),
		"created_at":      oaStr("创建时间"),
		"updated_at":      oaStr("更新时间"),
	}, "id", "category", "priority", "tool_name", "title", "detail", "suggestion", "status", "resolution_note", "is_mine", "created_at", "updated_at"))
	set("FeedbackPage", oaPageSchema("Feedback", "问题反馈后台分页列表"))
	set("FeedbackUpdateRequest", oaObj("更新问题反馈处理状态请求体（省略字段保持原值）", map[string]any{
		"status":          map[string]any{"type": "string", "enum": store.FeedbackStatuses, "description": "处理状态：open 待处理、in_progress 处理中、resolved 已解决、ignored 已忽略"},
		"resolution_note": oaStr("处理备注/回复，最长 2000 个字符；传空字符串清空，省略保持原值"),
	}))
	set("FeedbackBatchDeleteRequest", oaObj("批量删除问题反馈请求体（服务端去重，单次最多 100 条）", map[string]any{
		"ids": oaArray(oaInt("问题反馈 ID"), "问题反馈 ID 数组，服务端去重，去重后最多 100 条"),
	}, "ids"))
	set("FeedbackBatchDeleteResponse", oaObj("批量删除问题反馈响应", map[string]any{
		"deleted":     oaInt("成功删除数量"),
		"deleted_ids": oaArray(oaInt("已删除反馈 ID"), "成功删除的反馈 ID（按传入顺序去重）"),
		"missing_ids": oaArray(oaInt("不存在的反馈 ID"), "未找到的反馈 ID"),
	}, "deleted", "deleted_ids", "missing_ids"))

	set("StatsSummary", oaObj("访问统计摘要", map[string]any{
		"pv":            oaInt("浏览量（文章阅读 + 页面浏览）"),
		"uv":            oaInt("独立访客数"),
		"article_views": oaInt("文章阅读量"),
		"page_views":    oaInt("非文章页面浏览量"),
	}, "pv", "uv", "article_views", "page_views"))
	set("DailyStat", oaObj("每日访问统计", map[string]any{
		"date":          oaStr("日期 YYYY-MM-DD"),
		"pv":            oaInt("浏览量"),
		"uv":            oaInt("独立访客数"),
		"article_views": oaInt("文章阅读量"),
		"page_views":    oaInt("页面浏览量"),
	}, "date", "pv", "uv", "article_views", "page_views"))
	set("PageStat", oaObj("页面浏览量统计", map[string]any{
		"page":  oaStr("页面键：home/archive/subjects/subject/notes/evolution/friend/friend_add/about/tags/search/category/tag"),
		"views": oaInt("区间内浏览量"),
	}, "page", "views"))
	set("TopArticleStat", oaObj("热门文章统计", map[string]any{
		"id":          oaInt("文章 ID"),
		"title":       oaStr("标题"),
		"category":    oaStr("分类名称"),
		"range_views": oaInt("区间内阅读量"),
		"total_views": oaInt("累计阅读量"),
	}, "id", "title", "category", "range_views", "total_views"))
	set("WeekCompareDay", oaObj("两周访问对比单日数据（周一至周日）", map[string]any{
		"weekday":       oaStr("星期（周一至周日）"),
		"date":          oaStr("本周对应日期 YYYY-MM-DD"),
		"previous_date": oaStr("上周对应日期 YYYY-MM-DD"),
		"current_pv":    oaInt("本周当日浏览量 PV"),
		"previous_pv":   oaInt("上周当日浏览量 PV"),
		"current_uv":    oaInt("本周当日独立访客 UV"),
		"previous_uv":   oaInt("上周当日独立访客 UV"),
	}, "weekday", "date", "previous_date", "current_pv", "previous_pv", "current_uv", "previous_uv"))
	set("WeekCompare", oaObj("本周与上周访问对比（每周一为一周开始；elapsed_* 为本周已过完整日与上周同期口径）", map[string]any{
		"current_start":       oaStr("本周开始日期（周一）"),
		"current_end":         oaStr("本周结束日期（周日）"),
		"previous_start":      oaStr("上周开始日期（周一）"),
		"previous_end":        oaStr("上周结束日期（周日）"),
		"current_pv":          oaInt("本周合计浏览量 PV"),
		"previous_pv":         oaInt("上周合计浏览量 PV"),
		"current_uv":          oaInt("本周去重独立访客 UV（整周口径）"),
		"previous_uv":         oaInt("上周去重独立访客 UV"),
		"elapsed_days":        oaInt("本周已过完整天数（周一至昨日，不含今日实时数据，0-6）"),
		"elapsed_current_pv":  oaInt("本周已过完整天数累计 PV"),
		"elapsed_previous_pv": oaInt("上周同期（与本周已过完整天数对应的周一至同星期）累计 PV"),
		"elapsed_current_uv":  oaInt("本周已过完整天数去重 UV"),
		"elapsed_previous_uv": oaInt("上周同期去重 UV"),
		"days":                oaArrayRef("WeekCompareDay", "周一至周日 7 天对比明细"),
	}, "current_start", "current_end", "previous_start", "previous_end", "current_pv", "previous_pv", "current_uv", "previous_uv", "elapsed_days", "elapsed_current_pv", "elapsed_previous_pv", "elapsed_current_uv", "elapsed_previous_uv", "days"))
	set("StatsOverview", oaObj("访问统计概览", map[string]any{
		"days":                        oaInt("统计天数"),
		"today":                       oaRef("StatsSummary"),
		"yesterday":                   oaRef("StatsSummary"),
		"range":                       oaRef("StatsSummary"),
		"total_article_views":         oaInt("累计文章阅读量"),
		"total_page_views":            oaInt("累计页面浏览量"),
		"total_visitors":              oaInt("累计去重访客数"),
		"total_articles":              oaInt("文章总数"),
		"daily":                       oaArrayRef("DailyStat", "每日统计明细（按日期升序）"),
		"pages":                       oaArrayRef("PageStat", "页面浏览量排行（最多 10 项）"),
		"top_articles":                oaArrayRef("TopArticleStat", "热门文章排行（最多 10 篇）"),
		"week_compare":                oaRef("WeekCompare"),
		"hourly_today":                oaArray(oaInt("次数"), "今日 0-23 时浏览量"),
		"hourly_yesterday":            oaArray(oaInt("次数"), "昨日 0-23 时浏览量"),
		"hourly_elapsed_hours":        oaInt("今日已过完整小时数（0 点至当前小时的前一小时，不含当前进行中小时，0-23）"),
		"hourly_elapsed_today_pv":     oaInt("今日已过完整小时累计 PV"),
		"hourly_elapsed_yesterday_pv": oaInt("昨日同时段（与今日已过完整小时相同小时范围）累计 PV"),
	}, "days", "today", "yesterday", "range", "daily", "pages", "top_articles", "week_compare", "hourly_today", "hourly_yesterday", "hourly_elapsed_hours", "hourly_elapsed_today_pv", "hourly_elapsed_yesterday_pv"))

	set("MarkdownPreview", oaObj("Markdown 渲染结果", map[string]any{
		"html":        oaStr("渲染后的 HTML"),
		"toc":         oaStr("目录 HTML 片段"),
		"has_mermaid": oaBool("是否包含 Mermaid 图表"),
	}, "html", "toc", "has_mermaid"))
	set("UploadResponse", oaObj("图片上传到图床成功响应", map[string]any{
		"url":      oaStr("图片直接访问 URL"),
		"markdown": oaStr("Markdown 图片链接，如 ![alt](url)"),
		"provider": map[string]any{"type": "string", "enum": []string{"local", "s3", "github", "custom"}, "description": "实际使用的图床提供商"},
		"path":     oaStr("图床对象路径或本地相对路径"),
		"filename": oaStr("上传图片的原始文件名"),
	}, "url", "markdown", "provider"))
	set("APIDocsResponse", oaObj("接口能力清单元数据（供管理后台人读文档页）", map[string]any{
		"base_url":         oaStr("REST API Base URL"),
		"site_url":         oaStr("站点完整地址"),
		"auth":             oaStr("认证方式说明（仅访问令牌）"),
		"openapi_spec_url": oaStr("面向 Agent 的 OpenAPI JSON 地址"),
		"total_endpoints":  oaInt("接口总数"),
		"categories":       oaArray(oaObj("接口分类", map[string]any{"key": oaStr("分类键"), "name": oaStr("分类名称"), "description": oaStr("分类描述"), "endpoints": oaArray(oaObj("接口项", map[string]any{}, "method", "path"), "接口列表")}), "接口分类列表"),
	}, "base_url", "total_endpoints", "categories"))
	set("McpDocsResponse", oaObj("MCP 能力清单元数据（供管理后台人读文档页）", map[string]any{
		"endpoint":         oaStr("MCP 服务地址"),
		"method":           oaStr("HTTP 方法，固定 POST"),
		"transport":        oaStr("传输协议说明"),
		"protocol_version": oaStr("当前支持的协议版本"),
		"auth_methods":     oaArray(oaStr("认证方式"), "认证方式说明"),
		"methods":          oaArray(oaStr("JSON-RPC 方法"), "支持的 JSON-RPC 方法"),
		"total_tools":      oaInt("工具总数"),
		"read_only_tools":  oaInt("只读工具数"),
		"write_tools":      oaInt("写入工具数"),
		"categories":       oaArray(oaObj("工具分类", map[string]any{"key": oaStr("分类键"), "name": oaStr("分类名称"), "tools": oaArray(oaObj("工具项", map[string]any{}, "name"), "工具列表")}), "工具分类列表"),
	}, "endpoint", "total_tools", "categories"))

	// ---------- Request schemas ----------

	set("FriendApplyRequest", oaObj("友情链接申请请求", map[string]any{
		"name":        oaStr("站点名称，最长 30 字"),
		"description": oaStr("站点描述，最长 100 字"),
		"link":        oaStr("站点链接，必须以 http:// 或 https:// 开头"),
	}, "name", "description", "link"))

	set("PageviewRequest", oaObj("页面访问上报请求", map[string]any{
		"path": oaStr("前台路由路径，如 /、/archive/、/evolution/；文章路径由详情接口统计"),
	}, "path"))

	set("ArticleInput", oaObj("文章创建/更新请求体（创建或更新前建议先调用 GET /site/article-guidelines 读取站点文章写作规范；用户明确要求优先）", map[string]any{
		"title":             oaStr("文章标题，必填"),
		"summary":           oaStr("文章摘要，留空自动从正文提取"),
		"body":              oaStr("Markdown 正文，必填"),
		"slug":              oaStr("URL slug，留空自动生成；不能包含空格 / ? #"),
		"img_link":          oaStr("封面图路径或 URL（约定 5:3，推荐尺寸 500×300），留空时前台显示样式化占位"),
		"is_top":            oaBool("是否置顶，默认 false"),
		"is_publish":        oaBool("是否发布，默认 true；草稿为 false"),
		"category_id":       oaInt("分类 ID，必填"),
		"tag_ids":           oaArray(oaInt("标签 ID"), "关联标签 ID 列表"),
		"topic_id":          oaNullableInt("所属主题 ID；传 null 或不传表示普通文章"),
		"topic_order":       oaNullableInt("专题内排序"),
		"topic_short_title": oaNullableStr("专题内短标题"),
	}, "title", "body", "category_id"))

	set("CategoryInput", oaObj("分类创建/更新请求体", map[string]any{
		"name":        oaStr("分类名称，必填"),
		"slug":        oaStr("URL slug，留空自动生成"),
		"description": oaStr("分类描述"),
	}, "name"))

	set("TagInput", oaObj("标签创建/更新请求体", map[string]any{
		"name":        oaStr("标签名称，必填"),
		"slug":        oaStr("URL slug，留空自动生成"),
		"description": oaStr("标签描述"),
	}, "name"))

	set("SubjectInput", oaObj("专题创建/更新请求体", map[string]any{
		"name":        oaStr("专题名称，必填"),
		"description": oaStr("专题简介"),
		"sort_order":  oaInt("排序值，越小越靠前，默认 99"),
		"cover_image": oaStr("封面图路径，留空时前台显示样式化占位"),
	}, "name"))

	set("TopicInput", oaObj("主题创建/更新请求体", map[string]any{
		"name":       oaStr("主题名称，必填"),
		"subject_id": oaInt("所属专题 ID，必填"),
		"sort_order": oaInt("排序值，默认 99"),
	}, "name", "subject_id"))

	set("NoteInput", oaObj("便签创建/更新请求体", map[string]any{
		"title":      oaStr("便签标题，必填"),
		"content":    oaStr("Markdown 内容"),
		"tags":       oaStr("标签，英文逗号分隔"),
		"is_publish": oaBool("是否发布，默认 true"),
	}, "title"))

	set("FriendLinkInput", oaObj("友链创建/更新请求体", map[string]any{
		"name":            oaStr("站点名称，必填"),
		"description":     oaStr("站点描述"),
		"link":            oaStr("站点链接，必填，必须以 http:// 或 https:// 开头"),
		"logo":            oaStr("站点 Logo 路径或 URL"),
		"is_active":       oaBool("是否启用"),
		"is_show":         oaBool("是否正常展示"),
		"not_show_reason": oaStr("隐藏/失联原因"),
	}, "name", "link"))

	set("MenuLinkInput", oaObj("个人外链创建/更新请求体", map[string]any{
		"name":       oaStr("名称，必填"),
		"icon":       oaStr("图标键：github/link/global/code/home/book/star/cloud/tool"),
		"link":       oaStr("跳转链接，必填"),
		"title":      oaStr("悬停提示"),
		"active":     oaBool("是否启用"),
		"sort_order": oaInt("排序值，默认 99"),
	}, "name", "link"))

	set("AboutInput", oaObj("更新关于页面请求体", map[string]any{
		"body": oaStr("关于页面 Markdown 原文"),
	}, "body"))

	set("SiteConfigInput", oaObj("更新站点配置请求体（键值对象，计算字段会被忽略）", map[string]any{
		"site_logo_name":           oaStr("站点名称"),
		"site_base_title":          oaStr("首页标题"),
		"site_end_title":           oaStr("标题后缀"),
		"site_description":         oaStr("站点描述"),
		"site_keywords":            oaStr("站点关键词"),
		"site_create_date":         oaStr("建站日期 YYYY-MM-DD"),
		"site_github":              oaStr("GitHub 地址"),
		"site_icp_number":          oaStr("ICP 备案号"),
		"site_http_type":           oaStr("站点协议 http 或 https"),
		"site_article_guidelines":  oaStr("文章写作规范（Agent Prompt），创建/更新文章前供 Agent 参考；属于公开配置，请勿写入密钥或内部敏感信息"),
		"site_nav_enabled":         oaBool("是否启用前台导航页面，默认 true：关闭后前台菜单不显示「导航」且 /nav/ 页面显示「当前页面未开放」，不影响导航数据接口与后台管理"),
		"site_evolution_enabled":   oaBool("是否启用前台模型进化史页面，默认 true：关闭后前台菜单不显示「模型进化史」且 /evolution/ 页面显示「当前页面未开放」，不影响作品数据接口与后台管理"),
		"audit_log_retention_days": oaInt("审计日志自动清理保留天数，默认 90，范围 0-3650；0 表示关闭自动清理，仍可手动清理"),
	}))

	set("TokenCreateRequest", oaObj("创建访问令牌请求体", map[string]any{
		"name":            oaStr("令牌名称，必填"),
		"role":            map[string]any{"type": "string", "enum": []string{"readonly", "admin"}, "default": "readonly", "description": "令牌角色：readonly 只读，admin 管理"},
		"expires_in_days": oaInt("有效天数 1-3650；0 表示永不过期（省略且不传 expires_at 时也永不过期）"),
		"expires_at":      oaStr("自定义过期时间 YYYY-MM-DD HH:mm:ss，优先级高于 expires_in_days，必须晚于当前时间"),
	}, "name"))

	set("MarkdownPreviewRequest", oaObj("Markdown 渲染预览请求", map[string]any{
		"body": oaStr("Markdown 文本"),
	}, "body"))

	set("ChangePasswordRequest", oaObj("修改管理员密码请求", map[string]any{
		"current_password": oaStr("当前登录密码，用于身份校验"),
		"new_password":     oaStr("新密码，至少 8 个字符且不超过 72 字节，不能与当前密码相同"),
	}, "current_password", "new_password"))

	set("EvolutionWork", oaObj("模型进化史作品元数据", map[string]any{
		"id":                oaInt("作品记录 ID（后台管理用；前台访问使用 slug）"),
		"slug":              oaStr("前台访问 slug，对应 /evolution/{slug}/；建议使用作品 HTML 原文件名去掉扩展名，仅小写字母、数字、点、横线、下划线，全局唯一"),
		"title":             oaStr("作品标题，最多 10 个中文长度（英文字母按 0.5 计）"),
		"work_date":         oaStr("作品日期 YYYY-MM-DD"),
		"platform":          oaStr("输出平台，如 OpenCode、ZCode"),
		"model":             oaStr("输出模型，如 deepseek-v4.1-flash"),
		"description":       oaStr("创作背景：说明为什么创建这个作品（如为验证本次模型能力而创建的同题测试），不是对作品画面的描述，最多 80 个中文长度；前台展示在事件下方"),
		"event_title":       oaStr("关联事件标题（可选），最多 20 个中文长度（英文字母按 0.5 计）"),
		"event_date":        oaStr("关联事件日期（可选）YYYY-MM-DD"),
		"cover_image":       oaStr("作品封面图 URL/路径（作品首屏 SVG 一屏截图，列表按 16:10 完整展示）"),
		"artifact_filename": oaStr("上传的作品 HTML 原文件名"),
		"created_at":        oaStr("创建时间"),
		"updated_at":        oaStr("更新时间"),
	}, "id", "slug", "title", "work_date", "platform", "model", "description", "cover_image"))
	set("EvolutionWorkListResponse", oaObj("模型进化史作品列表响应", map[string]any{
		"items": oaArrayRef("EvolutionWork", "按作品日期倒序排列的作品元数据"),
		"total": oaInt("作品总数"),
	}, "items", "total"))
	set("EvolutionWorkInput", oaObj("模型进化史作品创建/更新字段（JSON 请求体）", map[string]any{
		"slug":              oaStr("前台访问 slug（可选）：建议直接使用作品 HTML 原文件名去掉扩展名，如 pelican-riding-bicycle-2026-12-15.html → pelican-riding-bicycle-2026-12-15；仅允许小写字母、数字、点、横线、下划线且全局唯一；创建时留空自动按 artifact_filename 生成，更新时留空保留原值"),
		"title":             oaStr("作品标题，必填，最多 10 个中文长度（英文字母按 0.5 计）"),
		"work_date":         oaStr("作品日期，必填，格式 YYYY-MM-DD，列表按此日期倒序"),
		"platform":          oaStr("输出平台，必填，如 OpenCode、ZCode"),
		"model":             oaStr("输出模型，必填，如 deepseek-v4.1-flash"),
		"description":       oaStr("创作背景，必填：说明为什么创建这个作品（如为验证本次模型能力而创建的同题测试），不是对作品画面的描述，最多 80 个中文长度（英文字母按 0.5 计）；前台展示在事件下方"),
		"event_title":       oaStr("事件标题（可选，最多 20 个中文长度）；填写时需与 event_date 成对"),
		"event_date":        oaStr("事件日期（可选，YYYY-MM-DD）；填写时需与 event_title 成对"),
		"cover_image":       oaStr("作品封面图 URL/路径，必填（可先调用 /api/v1/admin/upload 上传作品首屏 SVG 封面图）；更新时留空保留原封面"),
		"artifact_filename": oaStr("作品 HTML 原文件名，默认 work.html；slug 留空时用于生成访问 slug"),
		"artifact_html":     oaStr("作品单文件 HTML 完整内容，最大 5MB；JSON 创建时必填（或改用 multipart 上传 file）"),
	}, "title", "work_date", "platform", "model", "description", "cover_image"))
	set("EvolutionWorkMultipart", oaObj("模型进化史作品 multipart/form-data 字段（file 与 JSON artifact_html 二选一）", map[string]any{
		"slug":        oaStr("前台访问 slug（可选）：建议直接使用 HTML 原文件名去掉扩展名；仅允许小写字母、数字、点、横线、下划线且全局唯一；创建时留空按上传文件名生成，更新时留空保留原值"),
		"title":       oaStr("作品标题，最多 10 个中文长度"),
		"work_date":   oaStr("作品日期 YYYY-MM-DD"),
		"platform":    oaStr("输出平台，如 OpenCode、ZCode"),
		"model":       oaStr("输出模型，如 deepseek-v4.1-flash"),
		"description": oaStr("创作背景：说明为什么创建该作品（不是画面描述），最多 80 个中文长度；前台展示在事件下方"),
		"event_title": oaStr("事件标题（可选），最多 20 个中文长度；需与 event_date 成对"),
		"event_date":  oaStr("事件日期（可选）YYYY-MM-DD；需与 event_title 成对"),
		"cover_image": oaStr("作品封面图 URL/路径，必填（可先通过 /api/v1/admin/upload 上传）；更新时留空保留原封面"),
		"file":        map[string]any{"type": "string", "format": "binary", "description": "作品单文件 HTML 文件（.html/.htm，≤5MB）；更新时不上传则保留原文件"},
	}, "title", "work_date", "platform", "model", "description", "cover_image"))
	set("ImageHostS3Config", oaObj("S3 兼容对象存储配置（provider=s3）", map[string]any{
		"endpoint":         oaStr("S3 Endpoint，如 https://s3.us-east-1.amazonaws.com 或 R2/MinIO 地址"),
		"region":           oaStr("区域，默认 us-east-1，Cloudflare R2 可用 auto"),
		"bucket":           oaStr("Bucket 名称"),
		"access_key":       oaStr("Access Key"),
		"secret_key":       oaStr("Secret Key（GET 配置不返回明文；更新时留空保持已保存值）"),
		"public_base_url":  oaStr("公开访问域名或 CDN 前缀，可选；为空则使用 Endpoint/Bucket 地址"),
		"path_prefix":      oaStr("对象路径前缀，默认 images"),
		"force_path_style": oaBool("是否使用 path-style URL，默认 true（MinIO/R2 推荐 true）"),
	}, "endpoint", "bucket", "access_key", "secret_key"))
	set("ImageHostGitHubConfig", oaObj("GitHub 仓库图床配置（provider=github）", map[string]any{
		"owner":       oaStr("仓库 owner"),
		"repo":        oaStr("仓库名称"),
		"branch":      oaStr("分支，默认 main"),
		"path_prefix": oaStr("仓库内路径前缀，默认 images"),
		"token":       oaStr("GitHub Personal Access Token（GET 配置不返回明文；更新时留空保持已保存值）"),
		"custom_url":  oaStr("自定义公开访问域名，可作为 CDN/raw 代理，可选"),
		"api_base":    oaStr("GitHub API 地址，默认 https://api.github.com"),
	}, "owner", "repo", "token"))
	set("ImageHostCustomConfig", oaObj("自定义上传接口配置（provider=custom，multipart 表单上传）", map[string]any{
		"upload_url":        oaStr("上传接口 URL，POST multipart/form-data"),
		"file_field":        oaStr("文件表单字段名，默认 file"),
		"headers":           map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "自定义请求头，如 {\"Authorization\":\"Bearer xxx\"}"},
		"response_url_path": oaStr("响应 JSON 中图片 URL 的点路径，默认 url，如 data.url"),
		"public_url_prefix": oaStr("返回 URL 为相对路径时拼接的前缀，可选"),
		"extra_fields":      map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "额外表单字段（可选）"},
	}, "upload_url"))
	set("ImageHostConfigUpdateRequest", oaObj("更新图床配置请求体", map[string]any{
		"provider": map[string]any{"type": "string", "enum": []string{"local", "s3", "github", "custom"}, "description": "图床提供商：local 本地存储、s3 S3 兼容存储、github GitHub 仓库、custom 自定义上传接口"},
		"config":   map[string]any{"type": "object", "description": "提供商配置对象；local 传空对象；s3 见 ImageHostS3Config，github 见 ImageHostGitHubConfig，custom 见 ImageHostCustomConfig"},
	}, "provider", "config"))
	set("ImageHostConfigView", oaObj("图床配置（敏感字段已脱敏）", map[string]any{
		"provider":   map[string]any{"type": "string", "enum": []string{"local", "s3", "github", "custom"}, "description": "当前图床提供商"},
		"config":     map[string]any{"type": "object", "description": "非敏感配置；S3 secret_key 与 GitHub token 不会返回"},
		"has_secret": oaBool("是否已配置敏感密钥（S3 secret_key / GitHub token / custom headers）"),
		"updated_at": oaStr("最后更新时间"),
	}, "provider", "config", "has_secret"))

	set("ArticlePromptSummary", oaObj("写作提示词摘要（列表项，不含正文）", map[string]any{
		"id":          oaInt("提示词 ID"),
		"name":        oaStr("提示词名称"),
		"slug":        oaStr("唯一 slug，用于 Agent 精确读取"),
		"description": oaStr("用途与适用场景说明"),
		"is_enabled":  oaBool("是否启用"),
		"sort_order":  oaInt("排序值，越小越靠前"),
		"created_at":  oaStr("创建时间"),
		"updated_at":  oaStr("更新时间"),
	}, "id", "name", "slug", "description", "is_enabled", "sort_order", "created_at", "updated_at"))
	set("ArticlePrompt", oaObj("写作提示词完整内容", map[string]any{
		"id":          oaInt("提示词 ID"),
		"name":        oaStr("提示词名称（≤80 个 Unicode 字符）"),
		"slug":        oaStr("唯一 slug（小写字母/数字/连字符，≤120 字符）"),
		"description": oaStr("用途与适用场景说明（≤500 个 Unicode 字符）"),
		"content":     oaStr("完整创作提示词正文（≤100000 个 Unicode 字符）"),
		"is_enabled":  oaBool("是否启用"),
		"sort_order":  oaInt("排序值，默认 99"),
		"created_at":  oaStr("创建时间"),
		"updated_at":  oaStr("更新时间"),
	}, "id", "name", "slug", "description", "content", "is_enabled", "sort_order", "created_at", "updated_at"))
	set("ArticlePromptPage", oaPageSchema("ArticlePromptSummary", "写作提示词分页列表（摘要，不含完整正文）"))
	set("ArticlePromptInput", oaObj("创建写作提示词请求体", map[string]any{
		"name":        oaStr("提示词名称，必填，≤80 个 Unicode 字符"),
		"slug":        oaStr("唯一 slug，必填，仅小写字母/数字/连字符，≤120 字符，如 github-weekly"),
		"description": oaStr("用途与适用场景说明，可选，≤500 个 Unicode 字符"),
		"content":     oaStr("完整创作提示词正文，必填，≤100000 个 Unicode 字符"),
		"is_enabled":  oaBool("是否启用，默认 true"),
		"sort_order":  oaInt("排序值，默认 99"),
	}, "name", "slug", "content"))
	set("ArticlePromptUpdateRequest", oaObj("更新写作提示词请求体（省略字段保持原值）", map[string]any{
		"name":        oaStr("新名称，≤80 个 Unicode 字符"),
		"slug":        oaStr("新 slug，全局唯一，≤120 字符"),
		"description": oaStr("新用途说明，≤500 个 Unicode 字符；可传空字符串清空"),
		"content":     oaStr("新完整提示词正文，≤100000 个 Unicode 字符"),
		"is_enabled":  oaBool("是否启用"),
		"sort_order":  oaInt("排序值，最小 0"),
	}))
	set("AuditLog", oaObj("操作审计日志", map[string]any{
		"id":             oaInt("审计日志 ID"),
		"resource_type":  map[string]any{"type": "string", "enum": store.AuditResourceTypes, "description": "资源类型：article/category/tag/subject/topic/note/friend_link/menu_link/nav_category/nav_link/evolution_work/article_prompt/feedback/about/site_config/image_host/image/token/auth/audit"},
		"resource_id":    oaInt("资源 ID（审计清理为 0）"),
		"action":         map[string]any{"type": "string", "enum": store.AuditActions, "description": "动作：create/update/delete/rotate/revoke/upload/change_password/cleanup"},
		"summary":        oaStr("可读操作摘要（不含敏感值）"),
		"actor_user_id":  oaInt("操作者用户 ID"),
		"actor_username": oaStr("操作者用户名（自动清理为 system）"),
		"actor_role":     oaStr("操作者角色（admin/system）"),
		"token_id":       oaInt("操作凭据 ID（后台会话/系统为 0）"),
		"token_name":     oaStr("操作凭据名称"),
		"token_prefix":   oaStr("操作凭据前缀"),
		"created_at":     oaStr("操作时间"),
	}, "id", "resource_type", "resource_id", "action", "summary", "actor_user_id", "actor_username", "actor_role", "token_id", "token_name", "token_prefix", "created_at"))
	set("AuditLogPage", oaPageSchema("AuditLog", "审计日志分页列表"))
	set("AuditCleanupRequest", oaObj("清理审计日志请求体（keep_days 与 before 二选一）", map[string]any{
		"keep_days": oaInt("保留最近 N 天，清理 N 天前日志，范围 1-3650；与 before 二选一"),
		"before":    oaStr("清理截止时间（严格早于该时间），YYYY-MM-DD 或 YYYY-MM-DD HH:mm:ss，不能晚于当前时间；与 keep_days 二选一"),
		"dry_run":   oaBool("true 只预览匹配数量不删除，默认 false"),
	}))
	set("AuditCleanupResponse", oaObj("审计日志清理结果", map[string]any{
		"matched": oaInt("截止时间之前匹配的日志条数"),
		"deleted": oaInt("实际删除条数（dry_run=true 时为 0）"),
		"cutoff":  oaStr("实际使用的清理截止时间 YYYY-MM-DD HH:mm:ss"),
		"dry_run": oaBool("是否为预览请求"),
	}, "matched", "deleted", "cutoff", "dry_run"))

	return schemas
}

// ---------- operations ----------

type oaOpDetails struct {
	Parameters  []map[string]any
	RequestBody map[string]any
	Responses   map[string]any
}

func oaQueryParam(name, typ, desc string, required bool, extra map[string]any) map[string]any {
	schema := map[string]any{"type": typ}
	for k, v := range extra {
		schema[k] = v
	}
	return map[string]any{
		"name": name, "in": "query", "required": required, "description": desc, "schema": schema,
	}
}

func oaEnumQuery(name, desc string, values []string, def string) map[string]any {
	extra := map[string]any{"enum": values}
	if def != "" {
		extra["default"] = def
	}
	return oaQueryParam(name, "string", desc, false, extra)
}

func oaAdminArticleListParams() []map[string]any {
	return []map[string]any{
		oaQueryParam("page", "integer", "页码，从 1 开始，默认 1", false, map[string]any{"default": 1, "minimum": 1}),
		oaQueryParam("page_size", "integer", "每页数量，默认 20，最大 200", false, map[string]any{"default": 20, "minimum": 1, "maximum": 200}),
		oaQueryParam("q", "string", "按标题、slug、分类名、主题名搜索", false, nil),
		oaQueryParam("category_id", "integer", "按分类 ID 筛选", false, nil),
		oaEnumQuery("status", "按发布状态筛选", []string{"published", "draft"}, ""),
		oaEnumQuery("sort", "排序方式，默认按 ID 倒序", []string{"id_asc", "views_desc", "views_asc", "updated_at_asc", "updated_at_desc", "created_at_asc", "created_at_desc"}, "id_desc"),
	}
}

func oaAdminResourceOperation(method, path string) *oaOpDetails {
	const prefix = "/api/v1/admin/"
	if !strings.HasPrefix(path, prefix) {
		return nil
	}
	rest := strings.TrimPrefix(path, prefix)
	parts := strings.Split(rest, "/")
	type resDef struct {
		item       string
		input      string
		list       map[string]any
		listParams []map[string]any
		listDesc   string
	}
	defs := map[string]resDef{
		"articles": {
			item: "AdminArticle", input: "ArticleInput", list: oaRef("AdminArticlesPage"), listParams: oaAdminArticleListParams(),
			listDesc: "分页查询后台文章列表（含草稿），支持搜索、分类/状态筛选与排序",
		},
		"categories": {
			item: "Category", input: "CategoryInput", list: oaArrayRef("Category", "分类列表"), listDesc: "获取全部分类（后台）",
		},
		"tags": {
			item: "Tag", input: "TagInput", list: oaArrayRef("Tag", "标签列表"), listDesc: "获取全部标签（后台）",
		},
		"subjects": {
			item: "Subject", input: "SubjectInput", list: oaArrayRef("Subject", "专题列表"), listDesc: "获取全部专题（后台）",
		},
		"topics": {
			item: "Topic", input: "TopicInput", list: oaArrayRef("Topic", "主题列表"), listDesc: "获取全部主题（后台），可按专题筛选",
			listParams: []map[string]any{oaQueryParam("subject_id", "integer", "按专题 ID 筛选，不传返回全部", false, nil)},
		},
		"notes": {
			item: "NoteAdmin", input: "NoteInput", list: oaArrayRef("NoteAdmin", "便签列表"), listDesc: "获取全部便签（后台，含草稿）",
		},
		"friend-links": {
			item: "FriendLink", input: "FriendLinkInput", list: oaArrayRef("FriendLink", "友链列表"), listDesc: "获取全部友链（后台，含待审核与隐藏项）",
		},
		"menu-links": {
			item: "MenuLink", input: "MenuLinkInput", list: oaArrayRef("MenuLink", "个人外链列表"), listDesc: "获取全部个人外链（后台，含停用项）",
		},
		"nav-categories": {
			item: "NavCategory", input: "NavCategoryInput", list: oaArrayRef("NavCategory", "导航分类列表"), listDesc: "获取全部导航分类（后台，含隐藏分类）",
		},
		"nav-links": {
			item: "NavLink", input: "NavLinkInput", list: oaArrayRef("NavLink", "导航站点列表"), listDesc: "获取全部导航站点（后台，含隐藏站点）",
		},
	}
	def, ok := defs[parts[0]]
	if !ok {
		return nil
	}
	if len(parts) == 1 {
		switch method {
		case http.MethodGet:
			return &oaOpDetails{
				Parameters: def.listParams,
				Responses:  map[string]any{"200": oaJSONResp(def.listDesc, def.list)},
			}
		case http.MethodPost:
			return &oaOpDetails{
				RequestBody: oaJSONBody(oaRef(def.input)),
				Responses:   map[string]any{"200": oaJSONResp("创建成功，返回新记录 ID", oaRef("IDResponse"))},
			}
		}
	}
	if len(parts) == 2 && parts[1] == "{id}" {
		switch method {
		case http.MethodGet:
			return &oaOpDetails{
				Responses: map[string]any{"200": oaJSONResp("获取记录详情", oaRef(def.item))},
			}
		case http.MethodPut:
			return &oaOpDetails{
				RequestBody: oaJSONBody(oaRef(def.input)),
				Responses:   map[string]any{"200": oaJSONResp("更新成功，返回记录 ID", oaRef("IDResponse"))},
			}
		case http.MethodDelete:
			return &oaOpDetails{
				Responses: map[string]any{"200": oaJSONResp("删除成功", oaRef("OkResponse"))},
			}
		}
	}
	return nil
}

func openAPIOperationDetails(method, path string) *oaOpDetails {
	key := method + " " + path
	switch key {
	// ---------- public ----------
	case "GET /api/v1/site/config":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("站点配置（含默认值与计算字段）", oaRef("SiteConfig"))}}
	case "GET /api/v1/navigation":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("公开导航页面数据（启用的分类与站点）", oaRef("NavigationResponse"))}}
	case "GET /api/v1/site/article-guidelines":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("站点文章写作规范（Agent Prompt）及用途、优先级说明", oaRef("ArticleGuidelines"))}}
	case "GET /api/v1/site/sidebar":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("侧边栏统计、分类、标签与昨日热榜", oaRef("SidebarResponse"))}}
	case "GET /api/v1/menu-links":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("启用的个人外链列表", oaArrayRef("MenuLink", "个人外链列表"))}}
	case "GET /api/v1/about":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("关于页面渲染结果", oaRef("AboutPublic"))}}
	case "GET /api/v1/articles":
		return &oaOpDetails{
			Parameters: []map[string]any{
				oaQueryParam("page", "integer", "页码，默认 1", false, map[string]any{"default": 1, "minimum": 1}),
				oaQueryParam("page_size", "integer", "每页数量，默认 10，最大 200", false, map[string]any{"default": 10, "minimum": 1, "maximum": 200}),
				oaEnumQuery("sort", "排序方式，默认 time；hero=1 时作为补位排序", []string{"top", "time", "views", "hot"}, "time"),
				oaQueryParam("exclude_ids", "string", "排除的文章 ID，逗号分隔（用于首页列表排除 Hero 文章）", false, nil),
				oaQueryParam("hero", "string", "传 1 时按置顶优先 → 昨日阅读榜 → 当前排序补位返回首页 Hero（最多 3 篇）", false, nil),
				oaQueryParam("category_id", "integer", "分类 ID 筛选", false, nil),
				oaQueryParam("tag_id", "integer", "标签 ID 筛选", false, nil),
				oaQueryParam("subject_id", "integer", "专题 ID 筛选", false, nil),
				oaQueryParam("topic_id", "integer", "主题 ID 筛选", false, nil),
			},
			Responses: map[string]any{"200": oaJSONResp("已发布文章分页列表", oaRef("ArticlesPage"))},
		}
	case "GET /api/v1/articles/{slug}":
		return &oaOpDetails{
			Parameters: []map[string]any{
				oaEnumQuery("track", "传 1 时统计文章阅读量（30 分钟内同访客去重，管理员与爬虫不计）", []string{"1"}, ""),
				oaEnumQuery("raw", "传 1 时返回文章 Markdown 原文 body 字段（用于前台导出 Markdown 文件）", []string{"1"}, ""),
			},
			Responses: map[string]any{"200": oaJSONResp("文章详情（含渲染 HTML、目录、上下篇与专题目录树；raw=1 时含 Markdown 原文）", oaRef("ArticleDetail"))},
		}
	case "GET /api/v1/archive":
		return &oaOpDetails{
			Parameters: []map[string]any{
				oaQueryParam("page", "integer", "页码，默认 1", false, map[string]any{"default": 1, "minimum": 1}),
				oaQueryParam("page_size", "integer", "每页最小文章数目标，默认 50，最大 200；年份整组打包，当前页不足目标时继续并入下一年份，末尾不足目标时并入前一页", false, map[string]any{"default": 50, "minimum": 1, "maximum": 200}),
			},
			Responses: map[string]any{"200": oaJSONResp("按年份整组分页的归档文章列表（同一年份的文章始终在同一页；每页年份持续合并直到达到/超过 page_size）", oaRef("ArticlesPage"))},
		}
	case "GET /api/v1/search":
		return &oaOpDetails{
			Parameters: []map[string]any{
				oaQueryParam("q", "string", "搜索关键词，必填", true, nil),
				oaQueryParam("page", "integer", "页码，默认 1", false, map[string]any{"default": 1, "minimum": 1}),
				oaQueryParam("page_size", "integer", "每页数量，默认 10，最大 200", false, map[string]any{"default": 10, "minimum": 1, "maximum": 200}),
			},
			Responses: map[string]any{"200": oaJSONResp("搜索结果（含高亮字段）", oaRef("SearchResponse"))},
		}
	case "GET /api/v1/categories":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("有已发布文章的分类列表", oaArrayRef("Category", "分类列表"))}}
	case "GET /api/v1/categories/{slug}":
		return &oaOpDetails{
			Parameters: []map[string]any{
				oaQueryParam("page", "integer", "页码，默认 1", false, map[string]any{"default": 1}),
				oaQueryParam("page_size", "integer", "每页数量，默认 10", false, map[string]any{"default": 10}),
				oaEnumQuery("sort", "排序方式：time 或 views", []string{"time", "views"}, "time"),
			},
			Responses: map[string]any{"200": oaJSONResp("分类信息与分页文章", oaRef("CategoryDetailResponse"))},
		}
	case "GET /api/v1/tags":
		return &oaOpDetails{
			Parameters: []map[string]any{
				oaQueryParam("page", "integer", "页码，默认 1", false, map[string]any{"default": 1}),
				oaQueryParam("page_size", "integer", "每页数量，默认 100，最大 500", false, map[string]any{"default": 100, "maximum": 500}),
			},
			Responses: map[string]any{"200": oaJSONResp("标签分页列表", oaRef("TagsPage"))},
		}
	case "GET /api/v1/tags/{slug}":
		return &oaOpDetails{
			Parameters: []map[string]any{
				oaQueryParam("page", "integer", "页码，默认 1", false, map[string]any{"default": 1}),
				oaQueryParam("page_size", "integer", "每页数量，默认 10", false, map[string]any{"default": 10}),
				oaEnumQuery("sort", "排序方式：time 或 views", []string{"time", "views"}, "time"),
			},
			Responses: map[string]any{"200": oaJSONResp("标签信息与分页文章", oaRef("TagDetailResponse"))},
		}
	case "GET /api/v1/subjects":
		return &oaOpDetails{
			Parameters: []map[string]any{
				oaQueryParam("page", "integer", "页码，默认 1", false, map[string]any{"default": 1}),
				oaQueryParam("page_size", "integer", "每页数量，默认 100，最大 200", false, map[string]any{"default": 100, "maximum": 200}),
			},
			Responses: map[string]any{"200": oaJSONResp("专题分页列表", oaRef("SubjectsPage"))},
		}
	case "GET /api/v1/subjects/{id}":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("专题信息与按主题分组的文章目录", oaRef("SubjectDetailResponse"))}}
	case "GET /api/v1/topics":
		return &oaOpDetails{
			Parameters: []map[string]any{oaQueryParam("subject_id", "integer", "专题 ID，不传返回全部主题", false, nil)},
			Responses:  map[string]any{"200": oaJSONResp("主题列表", oaArrayRef("Topic", "主题列表"))},
		}
	case "GET /api/v1/notes":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("已发布便签列表", oaArrayRef("NotePublic", "便签列表"))}}
	case "GET /api/v1/friend-links":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("友链公开数据", oaRef("FriendLinksResponse"))}}
	case "POST /api/v1/friend-links/apply":
		return &oaOpDetails{
			RequestBody: oaJSONBody(oaRef("FriendApplyRequest")),
			Responses:   map[string]any{"200": oaJSONResp("提交成功，等待管理员审核", oaRef("FriendApplyResponse"))},
		}
	case "POST /api/v1/stats/pageview":
		return &oaOpDetails{
			RequestBody: oaJSONBody(oaRef("PageviewRequest")),
			Responses:   map[string]any{"200": oaJSONResp("上报结果（异步批量写入统计表）", oaRef("PageviewResponse"))},
		}
	// ---------- static / seo ----------
	case "GET /feed/":
		return &oaOpDetails{Responses: map[string]any{"200": oaRawResp("RSS 2.0 订阅内容", "application/rss+xml", oaStr("RSS XML"))}}
	case "GET /sitemap.xml":
		return &oaOpDetails{Responses: map[string]any{"200": oaRawResp("站点地图 XML", "application/xml", oaStr("Sitemap XML"))}}
	case "GET /robots.txt":
		return &oaOpDetails{Responses: map[string]any{"200": oaRawResp("爬虫规则纯文本", "text/plain", oaStr("robots.txt 文本"))}}
	// ---------- admin auth / tokens ----------
	case "GET /api/v1/admin/me":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("当前管理员信息", oaRef("User"))}}
	case "PUT /api/v1/admin/password":
		return &oaOpDetails{
			RequestBody: oaJSONBody(oaRef("ChangePasswordRequest")),
			Responses:   map[string]any{"200": oaJSONResp("修改成功", oaRef("OkResponse"))},
		}
	case "GET /api/v1/admin/tokens":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("访问令牌元数据列表（不含明文）", oaArrayRef("APIToken", "访问令牌列表"))}}
	case "POST /api/v1/admin/tokens":
		return &oaOpDetails{
			RequestBody: oaJSONBody(oaRef("TokenCreateRequest")),
			Responses:   map[string]any{"200": oaJSONResp("创建成功；token 明文字段仅本次返回", oaRef("TokenCreatedResponse"))},
		}
	case "POST /api/v1/admin/tokens/{id}/rotate":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("轮换成功；旧令牌立即失效，返回新 token 明文", oaRef("TokenCreatedResponse"))}}
	case "POST /api/v1/admin/tokens/{id}/revoke":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("吊销成功；令牌立即失效但保留吊销记录", oaRef("TokenRevokedResponse"))}}
	case "DELETE /api/v1/admin/tokens/{id}":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("删除成功", oaRef("OkResponse"))}}
	// ---------- admin stats / docs / tools ----------
	case "GET /api/v1/admin/dashboard":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("内容统计总览", oaRef("DashboardCounts"))}}
	case "GET /api/v1/admin/stats/overview":
		return &oaOpDetails{
			Parameters: []map[string]any{oaQueryParam("days", "integer", "统计天数 1-90，默认 14", false, map[string]any{"default": 14, "minimum": 1, "maximum": 90})},
			Responses:  map[string]any{"200": oaJSONResp("访问统计概览", oaRef("StatsOverview"))},
		}
	case "GET /api/v1/admin/docs/api":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("接口能力清单元数据", oaRef("APIDocsResponse"))}}
	case "GET /api/v1/admin/docs/mcp":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("MCP 能力清单元数据", oaRef("McpDocsResponse"))}}
	case "POST /api/v1/admin/markdown/preview":
		return &oaOpDetails{
			RequestBody: oaJSONBody(oaRef("MarkdownPreviewRequest")),
			Responses:   map[string]any{"200": oaJSONResp("Markdown 渲染结果（只读操作，只读令牌可调用）", oaRef("MarkdownPreview"))},
		}
	case "POST /api/v1/admin/upload":
		uploadBody := map[string]any{
			"required": true,
			"content": map[string]any{
				"multipart/form-data": map[string]any{
					"schema": oaObj("图片上传表单（file 与 image 二选一）", map[string]any{
						"file":  map[string]any{"type": "string", "format": "binary", "description": "图片文件（png/jpg/jpeg/gif/webp/ico，≤20MB）"},
						"image": map[string]any{"type": "string", "format": "binary", "description": "图片文件别名，与 file 二选一"},
						"alt":   oaStr("Markdown 图片链接的 alt 文本，可选"),
					}),
				},
			},
		}
		return &oaOpDetails{
			RequestBody: uploadBody,
			Responses:   map[string]any{"200": oaJSONResp("上传成功，按当前图床配置返回直接 URL、Markdown 链接与 provider", oaRef("UploadResponse"))},
		}
	case "GET /api/v1/evolution-works":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("模型进化史作品元数据列表（按作品日期倒序）", oaRef("EvolutionWorkListResponse"))}}
	case "GET /api/v1/evolution-works/{slug}":
		return &oaOpDetails{
			Parameters: []map[string]any{{"name": "slug", "in": "path", "required": true, "description": "作品访问 slug（建议使用作品 HTML 原文件名去掉扩展名）", "schema": map[string]any{"type": "string"}}},
			Responses:  map[string]any{"200": oaJSONResp("模型进化史作品元数据（含访问 slug、封面与创作背景）", oaRef("EvolutionWork"))},
		}
	case "GET /evolution/{slug}/":
		return &oaOpDetails{
			Parameters: []map[string]any{{"name": "slug", "in": "path", "required": true, "description": "作品访问 slug（/evolution/{slug}/ 的稳定访问标识）", "schema": map[string]any{"type": "string"}}},
			Responses:  map[string]any{"200": oaRawResp("模型进化史单文件 HTML 作品（CSP sandbox 隔离）", "text/html", oaStr("HTML 文档"))},
		}
	case "GET /api/v1/admin/evolution-works":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("模型进化史作品元数据列表（按作品日期倒序）", oaRef("EvolutionWorkListResponse"))}}
	case "POST /api/v1/admin/evolution-works":
		evoCreateBody := map[string]any{
			"required": true,
			"content": map[string]any{
				"application/json":    map[string]any{"schema": oaRef("EvolutionWorkInput")},
				"multipart/form-data": map[string]any{"schema": oaRef("EvolutionWorkMultipart")},
			},
		}
		return &oaOpDetails{
			RequestBody: evoCreateBody,
			Responses:   map[string]any{"200": oaJSONResp("创建成功，返回新作品 ID", oaRef("IDResponse"))},
		}
	case "GET /api/v1/admin/evolution-works/{id}":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("模型进化史作品元数据", oaRef("EvolutionWork"))}}
	case "PUT /api/v1/admin/evolution-works/{id}":
		evoUpdateBody := map[string]any{
			"required": true,
			"content": map[string]any{
				"application/json":    map[string]any{"schema": oaRef("EvolutionWorkInput")},
				"multipart/form-data": map[string]any{"schema": oaRef("EvolutionWorkMultipart")},
			},
		}
		return &oaOpDetails{
			RequestBody: evoUpdateBody,
			Responses:   map[string]any{"200": oaJSONResp("更新成功，返回作品 ID", oaRef("IDResponse"))},
		}
	case "DELETE /api/v1/admin/evolution-works/{id}":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("删除成功", oaRef("OkResponse"))}}
	case "GET /api/v1/admin/image-host":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("当前图床配置（敏感字段已脱敏）", oaRef("ImageHostConfigView"))}}
	case "PUT /api/v1/admin/image-host":
		return &oaOpDetails{
			RequestBody: oaJSONBody(oaRef("ImageHostConfigUpdateRequest")),
			Responses:   map[string]any{"200": oaJSONResp("图床配置更新成功，返回脱敏后的配置", oaRef("ImageHostConfigView"))},
		}
	case "GET /api/v1/admin/about":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("关于页面 Markdown 原文", oaRef("AboutAdmin"))}}
	case "PUT /api/v1/admin/about":
		return &oaOpDetails{
			RequestBody: oaJSONBody(oaRef("AboutInput")),
			Responses:   map[string]any{"200": oaJSONResp("更新成功", oaRef("OkResponse"))},
		}
	case "GET /api/v1/admin/site-config":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("站点配置（含默认值与计算字段）", oaRef("SiteConfig"))}}
	case "PUT /api/v1/admin/site-config":
		return &oaOpDetails{
			RequestBody: oaJSONBody(oaRef("SiteConfigInput")),
			Responses:   map[string]any{"200": oaJSONResp("更新成功（自动忽略计算字段）", oaRef("OkResponse"))},
		}
	case "GET /api/v1/admin/article-prompts":
		return &oaOpDetails{
			Parameters: []map[string]any{
				oaQueryParam("page", "integer", "页码，从 1 开始，默认 1", false, map[string]any{"default": 1, "minimum": 1}),
				oaQueryParam("page_size", "integer", "每页数量，默认 20，最大 200", false, map[string]any{"default": 20, "minimum": 1, "maximum": 200}),
				oaQueryParam("q", "string", "关键词，匹配名称、slug 或描述", false, nil),
				oaQueryParam("is_enabled", "string", "启用状态筛选：true/false 或 1/0；省略返回全部", false, nil),
			},
			Responses: map[string]any{"200": oaJSONResp("写作提示词分页列表（摘要，不含正文）", oaRef("ArticlePromptPage"))},
		}
	case "POST /api/v1/admin/article-prompts":
		return &oaOpDetails{
			RequestBody: oaJSONBody(oaRef("ArticlePromptInput")),
			Responses:   map[string]any{"200": oaJSONResp("创建成功，返回完整写作提示词", oaRef("ArticlePrompt"))},
		}
	case "GET /api/v1/admin/article-prompts/{id}":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("写作提示词完整详情", oaRef("ArticlePrompt"))}}
	case "PUT /api/v1/admin/article-prompts/{id}":
		return &oaOpDetails{
			RequestBody: oaJSONBody(oaRef("ArticlePromptUpdateRequest")),
			Responses:   map[string]any{"200": oaJSONResp("更新成功，返回更新后的完整提示词", oaRef("ArticlePrompt"))},
		}
	case "DELETE /api/v1/admin/article-prompts/{id}":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("删除成功（写入删除审计）", oaRef("OkResponse"))}}
	case "GET /api/v1/admin/audit-logs":
		return &oaOpDetails{
			Parameters: []map[string]any{
				oaQueryParam("page", "integer", "页码，从 1 开始，默认 1", false, map[string]any{"default": 1, "minimum": 1}),
				oaQueryParam("page_size", "integer", "每页数量，默认 20，最大 200", false, map[string]any{"default": 20, "minimum": 1, "maximum": 200}),
				oaEnumQuery("resource_type", "按资源类型筛选", store.AuditResourceTypes, ""),
				oaEnumQuery("action", "按动作筛选", store.AuditActions, ""),
				oaQueryParam("q", "string", "关键词（摘要、操作者用户名或凭据名称）", false, nil),
				oaQueryParam("from", "string", "开始时间 YYYY-MM-DD 或 YYYY-MM-DD HH:mm:ss", false, nil),
				oaQueryParam("to", "string", "结束时间 YYYY-MM-DD 或 YYYY-MM-DD HH:mm:ss", false, nil),
			},
			Responses: map[string]any{"200": oaJSONResp("审计日志分页列表", oaRef("AuditLogPage"))},
		}
	case "POST /api/v1/admin/audit-logs/cleanup":
		return &oaOpDetails{
			RequestBody: oaJSONBody(oaRef("AuditCleanupRequest")),
			Responses:   map[string]any{"200": oaJSONResp("审计日志清理结果", oaRef("AuditCleanupResponse"))},
		}
	case "GET /api/v1/admin/feedback":
		return &oaOpDetails{
			Parameters: []map[string]any{
				oaQueryParam("page", "integer", "页码，从 1 开始，默认 1", false, map[string]any{"default": 1, "minimum": 1}),
				oaQueryParam("page_size", "integer", "每页数量，默认 20，最大 200", false, map[string]any{"default": 20, "minimum": 1, "maximum": 200}),
				oaQueryParam("q", "string", "关键词，匹配标题、详情、建议或工具名", false, nil),
				oaQueryParam("tool_name", "string", "按涉及工具名精确筛选", false, nil),
				oaEnumQuery("category", "按反馈分类筛选", store.FeedbackCategories, ""),
				oaEnumQuery("priority", "按优先级筛选", store.FeedbackPriorities, ""),
				oaEnumQuery("status", "按处理状态筛选", store.FeedbackStatuses, ""),
			},
			Responses: map[string]any{"200": oaJSONResp("问题反馈分页列表（管理端完整上下文）", oaRef("FeedbackPage"))},
		}
	case "GET /api/v1/admin/feedback/{id}":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("问题反馈详情（管理端完整上下文）", oaRef("Feedback"))}}
	case "PUT /api/v1/admin/feedback/{id}":
		return &oaOpDetails{
			RequestBody: oaJSONBody(oaRef("FeedbackUpdateRequest")),
			Responses:   map[string]any{"200": oaJSONResp("更新成功，返回更新后的反馈详情", oaRef("Feedback"))},
		}
	case "DELETE /api/v1/admin/feedback/{id}":
		return &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("删除成功（写入删除审计）", oaRef("OkResponse"))}}
	case "POST /api/v1/admin/feedback/batch-delete":
		return &oaOpDetails{
			RequestBody: oaJSONBody(oaRef("FeedbackBatchDeleteRequest")),
			Responses:   map[string]any{"200": oaJSONResp("批量删除结果（逐条写入删除审计）", oaRef("FeedbackBatchDeleteResponse"))},
		}
	}
	return oaAdminResourceOperation(method, path)
}

var oaPathParamRe = regexp.MustCompile(`\{([^}]+)\}`)

func ensureOpenAPIPathParams(path string, params []map[string]any) []map[string]any {
	existing := map[string]bool{}
	for _, p := range params {
		if name, _ := p["name"].(string); name != "" {
			existing[name] = true
		}
	}
	for _, match := range oaPathParamRe.FindAllStringSubmatch(path, -1) {
		name := match[1]
		if existing[name] {
			continue
		}
		typ := "string"
		desc := "路径参数 " + name
		switch name {
		case "id":
			typ, desc = "integer", "资源 ID（正整数）"
		case "slug":
			typ, desc = "string", "资源 slug 标识"
		}
		params = append(params, map[string]any{
			"name": name, "in": "path", "required": true, "description": desc,
			"schema": map[string]any{"type": typ},
		})
	}
	return params
}

var oaNonAlnumRe = regexp.MustCompile(`[^a-zA-Z0-9]+`)

func openAPIOperationID(method, path string) string {
	parts := strings.Split(strings.Trim(oaNonAlnumRe.ReplaceAllString(path, "_"), "_"), "_")
	out := strings.ToLower(method)
	for _, part := range parts {
		if part == "" {
			continue
		}
		out += strings.ToUpper(part[:1]) + part[1:]
	}
	return out
}

func openAPIFullPath(path string) string {
	if strings.HasPrefix(path, "/feed/") || path == "/sitemap.xml" || path == "/robots.txt" || strings.HasPrefix(path, "/evolution/") {
		return path
	}
	return "/api/v1" + path
}

func (s *Server) buildOpenAPISpec() map[string]any {
	docs := s.buildAPIDocs()
	paths := map[string]any{}
	tags := make([]map[string]any, 0, len(docs.Categories))
	const publicAuth = "公开"
	for _, cat := range docs.Categories {
		tags = append(tags, map[string]any{"name": cat.Name, "description": cat.Description})
		for _, ep := range cat.Endpoints {
			fullPath := openAPIFullPath(ep.Path)
			method := strings.ToUpper(ep.Method)
			details := openAPIOperationDetails(method, fullPath)
			if details == nil {
				details = &oaOpDetails{Responses: map[string]any{"200": oaJSONResp("成功", oaObj("通用成功响应", map[string]any{}))}}
			}
			if details.Responses == nil {
				details.Responses = map[string]any{}
			}
			if _, ok := details.Responses["200"]; !ok {
				details.Responses["200"] = oaJSONResp("成功", oaObj("通用成功响应", map[string]any{}))
			}
			isAdminAuth := ep.Auth != publicAuth
			if isAdminAuth {
				if _, ok := details.Responses["401"]; !ok {
					details.Responses["401"] = oaErrorResp("未认证：缺少或无效的访问令牌（Authorization: Bearer <token>）")
				}
				if method != http.MethodGet {
					if _, ok := details.Responses["403"]; !ok {
						details.Responses["403"] = oaErrorResp("权限不足：只读访问令牌无权执行该操作")
					}
				}
				if strings.HasPrefix(fullPath, "/api/v1/admin/tokens") || strings.HasPrefix(fullPath, "/api/v1/admin/image-host") || strings.HasPrefix(fullPath, "/api/v1/admin/feedback") || strings.HasPrefix(fullPath, "/api/v1/admin/audit-logs") {
					if _, ok := details.Responses["403"]; !ok {
						details.Responses["403"] = oaErrorResp("权限不足：访问令牌或图床配置管理需要管理角色")
					}
				}
			}
			if strings.Contains(fullPath, "{") {
				if _, ok := details.Responses["400"]; !ok {
					details.Responses["400"] = oaErrorResp("请求参数无效（如 ID 格式错误）")
				}
				if _, ok := details.Responses["404"]; !ok {
					details.Responses["404"] = oaErrorResp("资源不存在")
				}
			}
			if details.RequestBody != nil || method == http.MethodPost || method == http.MethodPut {
				if _, ok := details.Responses["400"]; !ok {
					details.Responses["400"] = oaErrorResp("请求参数或请求体格式错误")
				}
			}
			op := map[string]any{
				"tags":         []string{cat.Name},
				"summary":      ep.Summary,
				"description":  firstNonEmpty(ep.Description, ep.Summary),
				"operationId":  openAPIOperationID(method, fullPath),
				"x-permission": ep.Permission,
				"x-min-role":   ep.MinRole,
				"parameters":   ensureOpenAPIPathParams(fullPath, details.Parameters),
				"responses":    details.Responses,
			}
			if details.RequestBody != nil {
				op["requestBody"] = details.RequestBody
			}
			if isAdminAuth {
				op["security"] = []map[string][]string{{"BearerToken": {}}}
			} else {
				op["security"] = []any{}
			}
			item, ok := paths[fullPath].(map[string]any)
			if !ok {
				item = map[string]any{}
				paths[fullPath] = item
			}
			item[strings.ToLower(method)] = op
		}
	}
	return map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":       "izone REST API",
			"version":     appVersion,
			"description": "izone 个人博客（Go + SQLite）REST API 的机器可读 OpenAPI 3.0.3 描述，面向 AI Agent：包含全部接口的路径、查询/路径参数、请求体字段、响应结构与认证方式。管理接口统一使用访问令牌认证：Authorization: Bearer <访问令牌>；操作扩展 x-permission（只读/写入）与 x-min-role（无需令牌/只读/管理）说明令牌角色要求。人类可读的能力清单位于管理后台 /admin/api-docs，MCP 工具清单可通过 POST /mcp 的 tools/list 获取。",
		},
		"servers": []map[string]any{{"url": strings.TrimRight(s.cfg.SiteURL, "/")}},
		"tags":    tags,
		"paths":   paths,
		"components": map[string]any{
			"securitySchemes": map[string]any{
				"BearerToken": map[string]any{
					"type": "http", "scheme": "bearer", "bearerFormat": "izone access token",
					"description": "平台访问令牌：Authorization: Bearer <token>（管理后台「访问令牌」页面创建，支持过期时间与只读/管理角色）",
				},
			},
			"schemas": oaSchemas(),
		},
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func (s *Server) handleOpenAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, s.buildOpenAPISpec())
}
