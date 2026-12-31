package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"

	"github.com/Hopetree/izone/internal/markdown"
	"github.com/Hopetree/izone/internal/store"
)

const (
	mcpLatestProtocolVersion = "2025-06-18"
	mcpServerName            = "izone-mcp"
	mcpServerVersion         = "1.0.0"
)

var mcpSupportedProtocolVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

const mcpInstructions = `izone 个人博客管理 MCP 服务（HTTP JSON-RPC 2.0，无状态，无 SSE，不发送 tools/list_changed 通知）。

推荐工作流：
1. 先调用 get_overview 查看平台版本、当前身份与角色、资源数量、当前凭据可用工具与问题反馈入口。
2. 用对应的 list_* 工具获取资源 ID（分类/标签默认返回全量，with_counts=true 时附带已发布文章数量，无已发布文章为 0），再用 get_* 读取详情。
3. 执行写入或执行类工具前确认所需权限与参数来源；执行后用返回结果或 list_*/get_* 核对。
4. 遇到工具问题按下方问题反馈闭环处理，不要重复提交已有反馈。

权限与安全：
- 访问令牌分只读（readonly）与管理（admin）角色；只读令牌仅可调用只读工具，以及所有有效令牌可用的 get_overview、list_feedback、get_feedback、submit_feedback；写入、处理和删除工具需要管理令牌。
- 认证仅使用访问令牌 Authorization: Bearer <访问令牌> 或 X-API-Token；禁止在反馈或日志中填写访问令牌、密码、私钥等敏感值。
- Agent 查询视图不返回提交人、凭据 ID、IP、客户端 User-Agent 等内部上下文。

工具目录刷新：服务端无状态，不建立 MCP 会话、不推送 tools/list_changed；如客户端缓存了 tools/list，服务端升级后请重新调用 tools/list 或重连客户端。

问题反馈闭环（所有有效令牌可用）：
- 提交前必须先调用 list_feedback（可按 tool_name、query 查重）；已解决（resolved）或已忽略（ignored）的相似问题不要重复提交。
- 确认是新问题后调用 submit_feedback：category 必填（description_mismatch 描述不符、param_ambiguity 参数歧义、error_unclear 错误信息不清、capability_missing 能力缺失、runtime_error 运行时报错、other 其他且需在 detail 说明）；priority 默认 medium（low 仅文案/示例/易用性且不影响正确调用、medium 容易误解或需额外试错但能完成、high 阻断任务/频繁失败或可能造成错误结果）；title ≤80、detail ≤2000、suggestion ≤1000 个字符；不要包含敏感值；可选 idempotency_key 用于重试幂等。
- 普通工具失败时会提示先查重再提交反馈；使用 get_feedback 查看处理状态与 resolution_note；管理角色可用 update_feedback 更新状态/处理备注、delete_feedback 删除反馈。`

type mcpTool struct {
	Name           string                                                                  `json:"name"`
	Title          string                                                                  `json:"title,omitempty"`
	Description    string                                                                  `json:"description"`
	InputSchema    map[string]any                                                          `json:"inputSchema"`
	Category       string                                                                  `json:"-"`
	CategoryLabel  string                                                                  `json:"-"`
	ReadOnly       bool                                                                    `json:"-"`
	AllowReadonly  bool                                                                    `json:"-"`
	Annotations    map[string]any                                                          `json:"-"`
	Run            func(s *Server, args map[string]any) (any, error)                       `json:"-"`
	RunWithContext func(s *Server, args map[string]any, call *mcpCallContext) (any, error) `json:"-"`
}

type mcpCallContext struct {
	Principal       *AuthPrincipal
	ClientName      string
	ClientVersion   string
	UserAgent       string
	ClientIP        string
	PlatformVersion string
}

type mcpToolDoc struct {
	Name        string         `json:"name"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Permission  string         `json:"permission"`
	MinRole     string         `json:"min_role"`
	ReadOnly    bool           `json:"read_only"`
	InputSchema map[string]any `json:"input_schema"`
}

type mcpCategoryDoc struct {
	Key   string       `json:"key"`
	Name  string       `json:"name"`
	Tools []mcpToolDoc `json:"tools"`
}

var (
	mcpTools     []*mcpTool
	mcpToolIndex map[string]*mcpTool
)

func init() {
	mcpTools = buildMCPTools()
	mcpToolIndex = indexMCPTools(mcpTools)
}

func indexMCPTools(tools []*mcpTool) map[string]*mcpTool {
	out := make(map[string]*mcpTool, len(tools))
	for _, tool := range tools {
		out[tool.Name] = tool
	}
	return out
}

func mcpObjectSchema(props map[string]any, required ...string) map[string]any {
	schema := map[string]any{
		"type":                 "object",
		"properties":           props,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func mcpStringProp(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

func mcpIntProp(desc string) map[string]any {
	return map[string]any{"type": "integer", "description": desc}
}

func mcpNullableIntProp(desc string) map[string]any {
	return map[string]any{"type": []string{"integer", "null"}, "description": desc}
}

func mcpBoolProp(desc string) map[string]any {
	return map[string]any{"type": "boolean", "description": desc}
}

func mcpIntArrayProp(desc string) map[string]any {
	return map[string]any{
		"type":        "array",
		"description": desc,
		"items":       map[string]any{"type": "integer"},
	}
}

func mcpToolAllowed(principal *AuthPrincipal, tool *mcpTool) bool {
	if principal == nil {
		return false
	}
	if principal.IsAdmin() {
		return true
	}
	return tool.ReadOnly || tool.AllowReadonly
}

func mcpToolAnnotations(tool *mcpTool) map[string]any {
	if tool.Annotations != nil {
		return tool.Annotations
	}
	return map[string]any{"readOnlyHint": tool.ReadOnly}
}

func buildMCPTools() []*mcpTool {
	tools := make([]*mcpTool, 0, 48)
	add := func(tool *mcpTool) { tools = append(tools, tool) }

	// ---------- articles ----------
	add(&mcpTool{
		Name: "list_articles", Title: "获取文章列表", Category: "articles", CategoryLabel: "文章", ReadOnly: true,
		Description: "分页查询文章，可按关键词（标题、摘要、正文或 slug）、slug 精确筛选、分类、标签、专题、主题筛选，并按时间、置顶、阅读量排序。默认包含草稿。",
		InputSchema: mcpObjectSchema(map[string]any{
			"page":          mcpIntProp("页码，从 1 开始，默认 1"),
			"page_size":     mcpIntProp("每页数量，默认 20，最大 200"),
			"query":         mcpStringProp("按标题、摘要、正文或 slug 关键词搜索"),
			"slug":          mcpStringProp("按 slug 精确筛选（判重时直接传目标 slug）"),
			"category_id":   mcpIntProp("分类 ID 筛选"),
			"tag_id":        mcpIntProp("标签 ID 筛选"),
			"subject_id":    mcpIntProp("专题 ID 筛选"),
			"topic_id":      mcpIntProp("主题 ID 筛选"),
			"sort":          mcpStringProp("排序方式：time（时间）、top（置顶优先）、views（阅读量）、hot（热度）"),
			"include_draft": mcpBoolProp("是否包含草稿，默认 true"),
		}),
		Run: mcpToolListArticles,
	})
	add(&mcpTool{
		Name: "get_article", Title: "获取文章详情", Category: "articles", CategoryLabel: "文章", ReadOnly: true,
		Description: "按文章 ID 获取完整后台文章字段（含 Markdown 正文、标签 ID、专题字段等）。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id": mcpIntProp("文章 ID"),
		}, "id"),
		Run: mcpToolGetArticle,
	})
	add(&mcpTool{
		Name: "create_article", Title: "创建文章", Category: "articles", CategoryLabel: "文章",
		Description: "创建文章，支持 Markdown 正文、分类、标签、专题、置顶与发布状态；slug 留空时自动生成，摘要留空时自动提取。创建前请先调用 get_article_guidelines 读取站点文章写作规范（参考建议）；若用户对本次文章提出了明确要求，以用户要求为准。",
		InputSchema: mcpObjectSchema(map[string]any{
			"title":             mcpStringProp("文章标题"),
			"body":              mcpStringProp("Markdown 正文"),
			"category_id":       mcpIntProp("分类 ID"),
			"slug":              mcpStringProp("URL slug，留空自动生成"),
			"summary":           mcpStringProp("文章摘要，留空自动提取"),
			"img_link":          mcpStringProp("封面图路径或 URL；文章封面统一 5:3 比例，推荐尺寸 500×300"),
			"is_top":            mcpBoolProp("是否置顶，默认 false"),
			"is_publish":        mcpBoolProp("是否发布，默认 true"),
			"tag_ids":           mcpIntArrayProp("标签 ID 列表"),
			"topic_id":          mcpNullableIntProp("所属主题 ID，传 null 表示不属于专题"),
			"topic_order":       mcpIntProp("专题内排序"),
			"topic_short_title": mcpStringProp("专题内短标题"),
		}, "title", "body", "category_id"),
		Run: mcpToolCreateArticle,
	})
	add(&mcpTool{
		Name: "update_article", Title: "更新文章", Category: "articles", CategoryLabel: "文章",
		Description: "按文章 ID 更新文章，只需传入需要修改的字段。更新前请先调用 get_article_guidelines 读取站点文章写作规范（参考建议）；若用户对本次文章提出了明确要求，以用户要求为准。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id":                mcpIntProp("文章 ID"),
			"title":             mcpStringProp("文章标题"),
			"body":              mcpStringProp("Markdown 正文"),
			"category_id":       mcpIntProp("分类 ID"),
			"slug":              mcpStringProp("URL slug"),
			"summary":           mcpStringProp("文章摘要"),
			"img_link":          mcpStringProp("封面图路径或 URL；文章封面统一 5:3 比例，推荐尺寸 500×300"),
			"is_top":            mcpBoolProp("是否置顶"),
			"is_publish":        mcpBoolProp("是否发布"),
			"tag_ids":           mcpIntArrayProp("标签 ID 列表"),
			"topic_id":          mcpNullableIntProp("所属主题 ID，传 null 可清除专题关联"),
			"topic_order":       mcpIntProp("专题内排序"),
			"topic_short_title": mcpStringProp("专题内短标题"),
		}, "id"),
		Run: mcpToolUpdateArticle,
	})
	add(&mcpTool{
		Name: "delete_article", Title: "删除文章", Category: "articles", CategoryLabel: "文章",
		Description: "按文章 ID 删除文章，操作不可恢复。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id": mcpIntProp("文章 ID"),
		}, "id"),
		Run: mcpToolDeleteArticle,
	})

	// ---------- categories ----------
	add(&mcpTool{
		Name: "list_categories", Title: "获取分类列表", Category: "categories", CategoryLabel: "分类", ReadOnly: true,
		Description: "获取全部分类（包含暂无已发布文章的分类）；默认 with_counts=true 时返回每个分类下已发布文章数量（没有已发布文章返回 0），with_counts=false 时不统计数量。",
		InputSchema: mcpObjectSchema(map[string]any{
			"with_counts": mcpBoolProp("是否统计已发布文章数量，默认 true；返回全部分类，无已发布文章时 total_num 为 0"),
		}),
		Run: mcpToolListCategories,
	})
	add(&mcpTool{
		Name: "get_category", Title: "获取分类详情", Category: "categories", CategoryLabel: "分类", ReadOnly: true,
		Description: "按分类 ID 获取分类信息。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("分类 ID")}, "id"),
		Run:         mcpToolGetCategory,
	})
	add(&mcpTool{
		Name: "create_category", Title: "创建分类", Category: "categories", CategoryLabel: "分类",
		Description: "创建文章分类，slug 留空时自动生成。",
		InputSchema: mcpObjectSchema(map[string]any{
			"name":        mcpStringProp("分类名称"),
			"slug":        mcpStringProp("URL slug，留空自动生成"),
			"description": mcpStringProp("分类描述"),
		}, "name"),
		Run: mcpToolCreateCategory,
	})
	add(&mcpTool{
		Name: "update_category", Title: "更新分类", Category: "categories", CategoryLabel: "分类",
		Description: "按分类 ID 更新名称、slug 或描述。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id":          mcpIntProp("分类 ID"),
			"name":        mcpStringProp("分类名称"),
			"slug":        mcpStringProp("URL slug"),
			"description": mcpStringProp("分类描述"),
		}, "id"),
		Run: mcpToolUpdateCategory,
	})
	add(&mcpTool{
		Name: "delete_category", Title: "删除分类", Category: "categories", CategoryLabel: "分类",
		Description: "按分类 ID 删除分类；分类下仍有文章时会被拒绝。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("分类 ID")}, "id"),
		Run:         mcpToolDeleteCategory,
	})

	// ---------- tags ----------
	add(&mcpTool{
		Name: "list_tags", Title: "获取标签列表", Category: "tags", CategoryLabel: "标签", ReadOnly: true,
		Description: "获取全部标签（包含暂无已发布文章的标签）；默认 with_counts=true 时返回每个标签下已发布文章数量（没有已发布文章返回 0），with_counts=false 时不统计数量。",
		InputSchema: mcpObjectSchema(map[string]any{
			"with_counts": mcpBoolProp("是否统计已发布文章数量，默认 true；返回全部标签，无已发布文章时 total_num 为 0"),
		}),
		Run: mcpToolListTags,
	})
	add(&mcpTool{
		Name: "get_tag", Title: "获取标签详情", Category: "tags", CategoryLabel: "标签", ReadOnly: true,
		Description: "按标签 ID 获取标签信息。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("标签 ID")}, "id"),
		Run:         mcpToolGetTag,
	})
	add(&mcpTool{
		Name: "create_tag", Title: "创建标签", Category: "tags", CategoryLabel: "标签",
		Description: "创建文章标签，slug 留空时自动生成；description 可为空字符串。仅创建新标签：slug 已存在会返回错误且不会修改已有标签的描述。查找已有标签请用 list_tags（默认返回全量含零文章标签），修改已有标签请用 update_tag。",
		InputSchema: mcpObjectSchema(map[string]any{
			"name":        mcpStringProp("标签名称"),
			"slug":        mcpStringProp("URL slug，留空自动生成"),
			"description": mcpStringProp("标签描述，可为空字符串"),
		}, "name"),
		Run: mcpToolCreateTag,
	})
	add(&mcpTool{
		Name: "update_tag", Title: "更新标签", Category: "tags", CategoryLabel: "标签",
		Description: "按标签 ID 更新名称、slug 或描述；未传的字段保持原值，description 传空字符串可清空描述。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id":          mcpIntProp("标签 ID"),
			"name":        mcpStringProp("标签名称"),
			"slug":        mcpStringProp("URL slug"),
			"description": mcpStringProp("标签描述（不传则保留原值）"),
		}, "id"),
		Run: mcpToolUpdateTag,
	})
	add(&mcpTool{
		Name: "delete_tag", Title: "删除标签", Category: "tags", CategoryLabel: "标签",
		Description: "按标签 ID 删除标签。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("标签 ID")}, "id"),
		Run:         mcpToolDeleteTag,
	})

	// ---------- subjects ----------
	add(&mcpTool{
		Name: "list_subjects", Title: "获取专题列表", Category: "subjects", CategoryLabel: "专题", ReadOnly: true,
		Description: "获取全部专题，可选统计每个专题下已发布文章数量。",
		InputSchema: mcpObjectSchema(map[string]any{
			"with_count": mcpBoolProp("是否统计文章数量，默认 true"),
		}),
		Run: mcpToolListSubjects,
	})
	add(&mcpTool{
		Name: "get_subject", Title: "获取专题详情", Category: "subjects", CategoryLabel: "专题", ReadOnly: true,
		Description: "按专题 ID 获取专题信息。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("专题 ID")}, "id"),
		Run:         mcpToolGetSubject,
	})
	add(&mcpTool{
		Name: "create_subject", Title: "创建专题", Category: "subjects", CategoryLabel: "专题",
		Description: "创建专题，可设置排序、封面图和简介。",
		InputSchema: mcpObjectSchema(map[string]any{
			"name":        mcpStringProp("专题名称"),
			"description": mcpStringProp("专题简介"),
			"sort_order":  mcpIntProp("排序值，越小越靠前，默认 99"),
			"cover_image": mcpStringProp("封面图路径"),
		}, "name"),
		Run: mcpToolCreateSubject,
	})
	add(&mcpTool{
		Name: "update_subject", Title: "更新专题", Category: "subjects", CategoryLabel: "专题",
		Description: "按专题 ID 更新专题信息，只需传入需要修改的字段。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id":          mcpIntProp("专题 ID"),
			"name":        mcpStringProp("专题名称"),
			"description": mcpStringProp("专题简介"),
			"sort_order":  mcpIntProp("排序值"),
			"cover_image": mcpStringProp("封面图路径"),
		}, "id"),
		Run: mcpToolUpdateSubject,
	})
	add(&mcpTool{
		Name: "delete_subject", Title: "删除专题", Category: "subjects", CategoryLabel: "专题",
		Description: "按专题 ID 删除专题；专题下仍有主题时会被拒绝。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("专题 ID")}, "id"),
		Run:         mcpToolDeleteSubject,
	})

	// ---------- topics ----------
	add(&mcpTool{
		Name: "list_topics", Title: "获取主题列表", Category: "topics", CategoryLabel: "主题", ReadOnly: true,
		Description: "获取专题下的主题列表，可按专题 ID 筛选。",
		InputSchema: mcpObjectSchema(map[string]any{
			"subject_id": mcpIntProp("专题 ID，不传则返回全部主题"),
		}),
		Run: mcpToolListTopics,
	})
	add(&mcpTool{
		Name: "get_topic", Title: "获取主题详情", Category: "topics", CategoryLabel: "主题", ReadOnly: true,
		Description: "按主题 ID 获取主题信息。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("主题 ID")}, "id"),
		Run:         mcpToolGetTopic,
	})
	add(&mcpTool{
		Name: "create_topic", Title: "创建主题", Category: "topics", CategoryLabel: "主题",
		Description: "在指定专题下创建主题。",
		InputSchema: mcpObjectSchema(map[string]any{
			"name":       mcpStringProp("主题名称"),
			"subject_id": mcpIntProp("所属专题 ID"),
			"sort_order": mcpIntProp("排序值，默认 99"),
		}, "name", "subject_id"),
		Run: mcpToolCreateTopic,
	})
	add(&mcpTool{
		Name: "update_topic", Title: "更新主题", Category: "topics", CategoryLabel: "主题",
		Description: "按主题 ID 更新主题信息，只需传入需要修改的字段。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id":         mcpIntProp("主题 ID"),
			"name":       mcpStringProp("主题名称"),
			"subject_id": mcpIntProp("所属专题 ID"),
			"sort_order": mcpIntProp("排序值"),
		}, "id"),
		Run: mcpToolUpdateTopic,
	})
	add(&mcpTool{
		Name: "delete_topic", Title: "删除主题", Category: "topics", CategoryLabel: "主题",
		Description: "按主题 ID 删除主题；主题下仍有文章时会被拒绝。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("主题 ID")}, "id"),
		Run:         mcpToolDeleteTopic,
	})

	// ---------- notes ----------
	add(&mcpTool{
		Name: "list_notes", Title: "获取便签列表", Category: "notes", CategoryLabel: "便签", ReadOnly: true,
		Description: "获取便签笔记列表，默认包含草稿。",
		InputSchema: mcpObjectSchema(map[string]any{
			"include_draft": mcpBoolProp("是否包含草稿，默认 true"),
		}),
		Run: mcpToolListNotes,
	})
	add(&mcpTool{
		Name: "get_note", Title: "获取便签详情", Category: "notes", CategoryLabel: "便签", ReadOnly: true,
		Description: "按便签 ID 获取便签内容。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("便签 ID")}, "id"),
		Run:         mcpToolGetNote,
	})
	add(&mcpTool{
		Name: "create_note", Title: "创建便签", Category: "notes", CategoryLabel: "便签",
		Description: "创建便签笔记，tags 使用英文逗号分隔。",
		InputSchema: mcpObjectSchema(map[string]any{
			"title":      mcpStringProp("便签标题"),
			"content":    mcpStringProp("便签内容（Markdown）"),
			"tags":       mcpStringProp("标签，英文逗号分隔"),
			"is_publish": mcpBoolProp("是否发布，默认 true"),
		}, "title"),
		Run: mcpToolCreateNote,
	})
	add(&mcpTool{
		Name: "update_note", Title: "更新便签", Category: "notes", CategoryLabel: "便签",
		Description: "按便签 ID 更新内容，只需传入需要修改的字段。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id":         mcpIntProp("便签 ID"),
			"title":      mcpStringProp("便签标题"),
			"content":    mcpStringProp("便签内容（Markdown）"),
			"tags":       mcpStringProp("标签，英文逗号分隔"),
			"is_publish": mcpBoolProp("是否发布"),
		}, "id"),
		Run: mcpToolUpdateNote,
	})
	add(&mcpTool{
		Name: "delete_note", Title: "删除便签", Category: "notes", CategoryLabel: "便签",
		Description: "按便签 ID 删除便签笔记。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("便签 ID")}, "id"),
		Run:         mcpToolDeleteNote,
	})

	// ---------- friend links ----------
	add(&mcpTool{
		Name: "list_friend_links", Title: "获取友链列表", Category: "friend_links", CategoryLabel: "友链", ReadOnly: true,
		Description: "获取全部友情链接（含未启用、隐藏与待审核记录）。",
		InputSchema: mcpObjectSchema(map[string]any{}),
		Run:         mcpToolListFriendLinks,
	})
	add(&mcpTool{
		Name: "get_friend_link", Title: "获取友链详情", Category: "friend_links", CategoryLabel: "友链", ReadOnly: true,
		Description: "按友链 ID 获取友链信息。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("友链 ID")}, "id"),
		Run:         mcpToolGetFriendLink,
	})
	add(&mcpTool{
		Name: "create_friend_link", Title: "创建友链", Category: "friend_links", CategoryLabel: "友链",
		Description: "创建友情链接，链接必须以 http:// 或 https:// 开头。",
		InputSchema: mcpObjectSchema(map[string]any{
			"name":            mcpStringProp("站点名称"),
			"description":     mcpStringProp("站点描述"),
			"link":            mcpStringProp("站点链接"),
			"logo":            mcpStringProp("站点 Logo 路径或 URL"),
			"is_active":       mcpBoolProp("是否启用，默认 true"),
			"is_show":         mcpBoolProp("是否展示，默认 true"),
			"not_show_reason": mcpStringProp("隐藏原因"),
		}, "name", "link"),
		Run: mcpToolCreateFriendLink,
	})
	add(&mcpTool{
		Name: "update_friend_link", Title: "更新友链", Category: "friend_links", CategoryLabel: "友链",
		Description: "按友链 ID 更新友链信息，只需传入需要修改的字段。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id":              mcpIntProp("友链 ID"),
			"name":            mcpStringProp("站点名称"),
			"description":     mcpStringProp("站点描述"),
			"link":            mcpStringProp("站点链接"),
			"logo":            mcpStringProp("站点 Logo 路径或 URL"),
			"is_active":       mcpBoolProp("是否启用"),
			"is_show":         mcpBoolProp("是否展示"),
			"not_show_reason": mcpStringProp("隐藏原因"),
		}, "id"),
		Run: mcpToolUpdateFriendLink,
	})
	add(&mcpTool{
		Name: "delete_friend_link", Title: "删除友链", Category: "friend_links", CategoryLabel: "友链",
		Description: "按友链 ID 删除友链。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("友链 ID")}, "id"),
		Run:         mcpToolDeleteFriendLink,
	})

	// ---------- menu links ----------
	add(&mcpTool{
		Name: "list_menu_links", Title: "获取个人外链列表", Category: "menu_links", CategoryLabel: "个人外链", ReadOnly: true,
		Description: "获取全部导航个人外链（含停用项）。",
		InputSchema: mcpObjectSchema(map[string]any{}),
		Run:         mcpToolListMenuLinks,
	})
	add(&mcpTool{
		Name: "get_menu_link", Title: "获取个人外链详情", Category: "menu_links", CategoryLabel: "个人外链", ReadOnly: true,
		Description: "按外链 ID 获取个人外链信息。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("外链 ID")}, "id"),
		Run:         mcpToolGetMenuLink,
	})
	add(&mcpTool{
		Name: "create_menu_link", Title: "创建个人外链", Category: "menu_links", CategoryLabel: "个人外链",
		Description: "创建导航个人外链。",
		InputSchema: mcpObjectSchema(map[string]any{
			"name":       mcpStringProp("名称"),
			"icon":       mcpStringProp("图标名称：github/link/global/code/home/book/star/cloud/tool"),
			"link":       mcpStringProp("跳转链接"),
			"title":      mcpStringProp("悬停提示"),
			"active":     mcpBoolProp("是否启用，默认 true"),
			"sort_order": mcpIntProp("排序值，默认 99"),
		}, "name", "link"),
		Run: mcpToolCreateMenuLink,
	})
	add(&mcpTool{
		Name: "update_menu_link", Title: "更新个人外链", Category: "menu_links", CategoryLabel: "个人外链",
		Description: "按外链 ID 更新个人外链，只需传入需要修改的字段。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id":         mcpIntProp("外链 ID"),
			"name":       mcpStringProp("名称"),
			"icon":       mcpStringProp("图标名称"),
			"link":       mcpStringProp("跳转链接"),
			"title":      mcpStringProp("悬停提示"),
			"active":     mcpBoolProp("是否启用"),
			"sort_order": mcpIntProp("排序值"),
		}, "id"),
		Run: mcpToolUpdateMenuLink,
	})
	add(&mcpTool{
		Name: "delete_menu_link", Title: "删除个人外链", Category: "menu_links", CategoryLabel: "个人外链",
		Description: "按外链 ID 删除个人外链。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("外链 ID")}, "id"),
		Run:         mcpToolDeleteMenuLink,
	})

	// ---------- navigation ----------
	add(&mcpTool{
		Name: "list_nav_categories", Title: "获取导航分类列表", Category: "navigation", CategoryLabel: "导航页面", ReadOnly: true,
		Description: "获取全部导航站点分类（含隐藏分类）及每个分类下的站点数量。",
		InputSchema: mcpObjectSchema(map[string]any{}),
		Run:         mcpToolListNavCategories,
	})
	add(&mcpTool{
		Name: "get_nav_category", Title: "获取导航分类详情", Category: "navigation", CategoryLabel: "导航页面", ReadOnly: true,
		Description: "按分类 ID 获取导航分类信息。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("导航分类 ID")}, "id"),
		Run:         mcpToolGetNavCategory,
	})
	add(&mcpTool{
		Name: "create_nav_category", Title: "创建导航分类", Category: "navigation", CategoryLabel: "导航页面",
		Description: "创建导航站点分类。color 为分类标记颜色（#RRGGBB，默认 #38bdf8），is_show 控制前台是否展示该分类。",
		InputSchema: mcpObjectSchema(map[string]any{
			"name":        mcpStringProp("分类名称"),
			"color":       mcpStringProp("分类标记颜色 #RRGGBB，默认 #38bdf8"),
			"description": mcpStringProp("分类描述"),
			"sort_order":  mcpIntProp("排序值，越小越靠前，默认 99"),
			"is_show":     mcpBoolProp("是否在前台展示，默认 true"),
		}, "name"),
		Run: mcpToolCreateNavCategory,
	})
	add(&mcpTool{
		Name: "update_nav_category", Title: "更新导航分类", Category: "navigation", CategoryLabel: "导航页面",
		Description: "按分类 ID 更新导航分类信息，只需传入需要修改的字段。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id":          mcpIntProp("导航分类 ID"),
			"name":        mcpStringProp("分类名称"),
			"color":       mcpStringProp("分类标记颜色 #RRGGBB"),
			"description": mcpStringProp("分类描述"),
			"sort_order":  mcpIntProp("排序值"),
			"is_show":     mcpBoolProp("是否在前台展示"),
		}, "id"),
		Run: mcpToolUpdateNavCategory,
	})
	add(&mcpTool{
		Name: "delete_nav_category", Title: "删除导航分类", Category: "navigation", CategoryLabel: "导航页面",
		Description: "按分类 ID 删除导航分类；分类下仍有站点时会被拒绝。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("导航分类 ID")}, "id"),
		Run:         mcpToolDeleteNavCategory,
	})
	add(&mcpTool{
		Name: "list_nav_links", Title: "获取导航站点列表", Category: "navigation", CategoryLabel: "导航页面", ReadOnly: true,
		Description: "获取全部导航站点（含隐藏与未置顶站点），可按分类 ID 筛选，结果按分类与排序值排序。",
		InputSchema: mcpObjectSchema(map[string]any{
			"category_id": mcpIntProp("分类 ID 筛选，不传返回全部"),
		}),
		Run: mcpToolListNavLinks,
	})
	add(&mcpTool{
		Name: "get_nav_link", Title: "获取导航站点详情", Category: "navigation", CategoryLabel: "导航页面", ReadOnly: true,
		Description: "按站点 ID 获取导航站点信息。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("导航站点 ID")}, "id"),
		Run:         mcpToolGetNavLink,
	})
	add(&mcpTool{
		Name: "create_nav_link", Title: "创建导航站点", Category: "navigation", CategoryLabel: "导航页面",
		Description: "创建导航站点条目。链接必须以 http:// 或 https:// 开头，必须指定已有分类；is_pinned 为常用推荐标记，is_show 控制前台展示。",
		InputSchema: mcpObjectSchema(map[string]any{
			"category_id": mcpIntProp("所属导航分类 ID"),
			"name":        mcpStringProp("站点名称"),
			"url":         mcpStringProp("站点链接，必须以 http:// 或 https:// 开头"),
			"icon":        mcpStringProp("站点图标 URL 或路径，留空时前台使用名称缩写图标"),
			"description": mcpStringProp("站点简介"),
			"is_pinned":   mcpBoolProp("是否加入常用推荐，默认 false"),
			"is_show":     mcpBoolProp("是否在前台展示，默认 true"),
			"sort_order":  mcpIntProp("分类内排序值，越小越靠前，默认 99"),
		}, "category_id", "name", "url"),
		Run: mcpToolCreateNavLink,
	})
	add(&mcpTool{
		Name: "update_nav_link", Title: "更新导航站点", Category: "navigation", CategoryLabel: "导航页面",
		Description: "按站点 ID 更新导航站点信息，只需传入需要修改的字段。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id":          mcpIntProp("导航站点 ID"),
			"category_id": mcpIntProp("所属导航分类 ID"),
			"name":        mcpStringProp("站点名称"),
			"url":         mcpStringProp("站点链接"),
			"icon":        mcpStringProp("站点图标 URL 或路径"),
			"description": mcpStringProp("站点简介"),
			"is_pinned":   mcpBoolProp("是否加入常用推荐"),
			"is_show":     mcpBoolProp("是否在前台展示"),
			"sort_order":  mcpIntProp("分类内排序值"),
		}, "id"),
		Run: mcpToolUpdateNavLink,
	})
	add(&mcpTool{
		Name: "delete_nav_link", Title: "删除导航站点", Category: "navigation", CategoryLabel: "导航页面",
		Description: "按站点 ID 删除导航站点。",
		InputSchema: mcpObjectSchema(map[string]any{"id": mcpIntProp("导航站点 ID")}, "id"),
		Run:         mcpToolDeleteNavLink,
	})

	// ---------- about / site config ----------
	add(&mcpTool{
		Name: "get_about", Title: "获取关于页面", Category: "about", CategoryLabel: "关于页面", ReadOnly: true,
		Description: "获取关于页面的 Markdown 原文与更新时间。",
		InputSchema: mcpObjectSchema(map[string]any{}),
		Run:         mcpToolGetAbout,
	})
	add(&mcpTool{
		Name: "update_about", Title: "更新关于页面", Category: "about", CategoryLabel: "关于页面",
		Description: "更新关于页面的 Markdown 内容。",
		InputSchema: mcpObjectSchema(map[string]any{
			"body": mcpStringProp("关于页面 Markdown 内容"),
		}, "body"),
		Run: mcpToolUpdateAbout,
	})
	add(&mcpTool{
		Name: "get_article_guidelines", Title: "获取文章写作规范", Category: "site_config", CategoryLabel: "站点配置", ReadOnly: true,
		Description: "获取站点文章写作规范（Agent Prompt）及用途、优先级说明。创建或更新文章前应先读取本规范作为默认参考；仅在用户没有明确提出写作要求时生效，用户针对本次文章的明确要求优先覆盖本规范。",
		InputSchema: mcpObjectSchema(map[string]any{}),
		Run:         mcpToolGetArticleGuidelines,
	})
	add(&mcpTool{
		Name: "get_site_config", Title: "获取站点配置", Category: "site_config", CategoryLabel: "站点配置", ReadOnly: true,
		Description: "获取合并默认值后的站点配置；其中 site_article_guidelines 为站点文章写作规范（Agent Prompt），创建/更新文章前也可调用 get_article_guidelines 获取；site_nav_enabled 控制前台导航页面是否启用（关闭时菜单不显示「导航」且 /nav/ 页面显示「当前页面未开放」），site_evolution_enabled 控制前台模型进化史页面是否启用（关闭时菜单不显示「模型进化史」且 /evolution/ 页面显示「当前页面未开放」），均不影响数据接口与后台管理。",
		InputSchema: mcpObjectSchema(map[string]any{}),
		Run:         mcpToolGetSiteConfig,
	})
	add(&mcpTool{
		Name: "update_site_config", Title: "更新站点配置", Category: "site_config", CategoryLabel: "站点配置",
		Description: "更新站点配置字段，只需传入需要修改的字段；计算字段（站点地址、建站天数等）会被忽略。",
		InputSchema: mcpObjectSchema(map[string]any{
			"site_logo_name":           mcpStringProp("站点名称"),
			"site_base_title":          mcpStringProp("首页标题"),
			"site_end_title":           mcpStringProp("标题后缀"),
			"site_description":         mcpStringProp("站点描述"),
			"site_keywords":            mcpStringProp("站点关键词"),
			"site_create_date":         mcpStringProp("建站日期 YYYY-MM-DD"),
			"site_github":              mcpStringProp("GitHub 地址"),
			"site_icp_number":          mcpStringProp("ICP 备案号"),
			"site_http_type":           mcpStringProp("站点协议：http 或 https"),
			"site_article_guidelines":  mcpStringProp("文章写作规范（Agent Prompt），供创建/更新文章前参考；属于公开配置，请勿写入密钥或内部敏感信息"),
			"site_nav_enabled":         mcpBoolProp("是否启用前台导航页面，默认 true；关闭后菜单不显示「导航」且 /nav/ 页面显示「当前页面未开放」，不影响导航数据接口与后台管理"),
			"site_evolution_enabled":   mcpBoolProp("是否启用前台模型进化史页面，默认 true；关闭后菜单不显示「模型进化史」且 /evolution/ 页面显示「当前页面未开放」，不影响作品数据接口与后台管理"),
			"audit_log_retention_days": mcpIntProp("审计日志自动清理保留天数，默认 90，范围 0-3650；0 表示关闭自动清理（仍可管理后台手动清理）"),
		}),
		Run: mcpToolUpdateSiteConfig,
	})

	// ---------- system ----------
	add(&mcpTool{
		Name: "get_dashboard", Title: "获取内容统计", Category: "system", CategoryLabel: "系统与统计", ReadOnly: true,
		Description: "获取文章、草稿、分类、标签、专题、便签、友链数量总览。",
		InputSchema: mcpObjectSchema(map[string]any{}),
		Run:         mcpToolGetDashboard,
	})
	add(&mcpTool{
		Name: "get_stats_overview", Title: "获取访问统计", Category: "system", CategoryLabel: "系统与统计", ReadOnly: true,
		Description: "获取访问统计概览，包含今日/昨日/区间 PV、UV、每日明细、页面分布、热门文章与小时分布。",
		InputSchema: mcpObjectSchema(map[string]any{
			"days": mcpIntProp("统计天数，1-90，默认 14"),
		}),
		Run: mcpToolGetStatsOverview,
	})
	add(&mcpTool{
		Name: "markdown_preview", Title: "Markdown 渲染预览", Category: "system", CategoryLabel: "系统与统计", ReadOnly: true,
		Description: "将 Markdown 文本渲染为 HTML、目录与 Mermaid 标记，不修改任何内容。",
		InputSchema: mcpObjectSchema(map[string]any{
			"body": mcpStringProp("Markdown 文本"),
		}, "body"),
		Run: mcpToolMarkdownPreview,
	})
	add(&mcpTool{
		Name: "change_password", Title: "修改管理员密码", Category: "system", CategoryLabel: "系统与统计",
		Description: "修改当前管理员账号的登录密码：需提供当前密码 current_password 与新密码 new_password（至少 8 个字符、最多 72 字节，且不能与当前密码相同）。修改成功后新密码立即生效；当前后台登录会话与已创建访问令牌不会自动失效。",
		InputSchema: mcpObjectSchema(map[string]any{
			"current_password": mcpStringProp("当前登录密码，用于身份校验"),
			"new_password":     mcpStringProp("新密码，至少 8 个字符且不超过 72 字节，不能与当前密码相同"),
		}, "current_password", "new_password"),
		Run: mcpToolChangePassword,
	})
	add(&mcpTool{
		Name: "upload_image", Title: "上传图片到图床", Category: "image_host", CategoryLabel: "图床",
		Description: "将 Base64 编码的图片（png/jpg/jpeg/gif/webp/ico，原始文件最大 20MB，Base64 约 27MB）上传到当前配置的图床（本地/S3/GitHub/自定义），同时返回可直接访问的 URL 与 Markdown 图片链接；返回的 url 可直接用作模型进化史作品的 cover_image。",
		InputSchema: mcpObjectSchema(map[string]any{
			"filename":       mcpStringProp("原始文件名（用于识别扩展名，如 cover.png）"),
			"content_base64": mcpStringProp("图片内容的 Base64 编码（可带 data:image/...;base64, 前缀）；原始文件最大 20MB（Base64 约 27MB），需保证完整传入、未被截断"),
			"alt":            mcpStringProp("Markdown 图片链接的 alt 文本，留空则使用文件名"),
		}, "filename", "content_base64"),
		Run: mcpToolUploadImage,
	})
	add(&mcpTool{
		Name: "list_evolution_works", Title: "获取模型进化史作品列表", Category: "evolution_works", CategoryLabel: "模型进化史", ReadOnly: true,
		Description: "获取模型进化史全部作品元数据，按作品日期倒序返回；每条包含后台记录 id、前台访问 slug、封面 cover_image、创作背景 description、关联事件等，不含 HTML 正文。",
		InputSchema: mcpObjectSchema(map[string]any{}),
		Run:         mcpToolListEvolutionWorks,
	})
	add(&mcpTool{
		Name: "get_evolution_work", Title: "获取模型进化史作品详情", Category: "evolution_works", CategoryLabel: "模型进化史", ReadOnly: true,
		Description: "按前台访问 slug 获取单个模型进化史作品元数据（含封面 URL 与 HTML 文件名，不含 HTML 正文）；前台作品访问地址为 /evolution/{slug}/。",
		InputSchema: mcpObjectSchema(map[string]any{
			"slug": mcpStringProp("作品访问 slug（前台地址 /evolution/{slug}/ 中的标识，可从 list_evolution_works 返回的 slug 字段获取）"),
		}, "slug"),
		Run: mcpToolGetEvolutionWork,
	})
	add(&mcpTool{
		Name: "create_evolution_work", Title: "创建模型进化史作品", Category: "evolution_works", CategoryLabel: "模型进化史",
		Description: "创建模型进化史作品并保存单文件 HTML 作品。流程：先调用 upload_image 上传作品首屏封面的图片并取得返回的 url，再调用本工具填入 cover_image；作品 HTML 内容以完整文本传入 artifact_html。description 是作品创建背景（例如为了验证本次模型能力而创建的同题测试），不是画面内容描述，前台展示在事件下方。标题最多 10 个中文长度、创作背景最多 80、事件标题最多 20（英文字母按 0.5 计）。",
		InputSchema: mcpObjectSchema(map[string]any{
			"slug":              mcpStringProp("前台访问 slug（可选）：建议直接使用作品 HTML 原文件名去掉扩展名，例如 pelican-riding-bicycle-2026-12-15.html 填 pelican-riding-bicycle-2026-12-15；仅允许小写字母、数字、点、横线、下划线且全局唯一；留空时自动按 artifact_filename 去掉扩展名生成"),
			"title":             mcpStringProp("作品标题（必填）：展示在列表卡片上的作品名称，最多 10 个中文长度（英文字母按 0.5 计）"),
			"work_date":         mcpStringProp("作品日期（必填）：该作品生成/提交的日期，格式 YYYY-MM-DD，列表按此日期倒序"),
			"platform":          mcpStringProp("输出平台（必填）：生成该作品使用的平台或工具名称，例如 OpenCode、ZCode"),
			"model":             mcpStringProp("输出模型（必填）：生成该作品使用的模型名称，例如 deepseek-v4.1-flash"),
			"description":       mcpStringProp("创作背景（必填）：说明为什么创建这个作品（如为验证本次模型能力而创建的同题测试），不是对作品画面内容的描述；最多 80 个中文长度（英文字母按 0.5 计），前台在事件下方展示"),
			"cover_image":       mcpStringProp("作品封面图（必填）：先调用 upload_image 上传作品首屏截图并填入其返回的 url；用于列表封面，按作品首屏完整一屏 SVG 效果展示（建议 16:10，如 1200×750）"),
			"event_title":       mcpStringProp("关联事件标题（可选）：该作品对应的模型发布或行业事件名称，最多 20 个中文长度；填写时需同时填写 event_date"),
			"event_date":        mcpStringProp("关联事件日期（可选）：事件发生日期，格式 YYYY-MM-DD；填写时需同时填写 event_title"),
			"artifact_filename": mcpStringProp("作品 HTML 文件名（可选，默认 work.html）：原始单文件 HTML 文件名，用于记录和展示；slug 留空时会用该文件名去掉扩展名生成访问 slug"),
			"artifact_html":     mcpStringProp("作品单文件 HTML 内容（必填）：完整 HTML 文本（可含内联 CSS/JS/SVG），最大 5MB；前台通过 /evolution/{slug}/ 以 CSP sandbox 打开"),
		}, "title", "work_date", "platform", "model", "description", "cover_image", "artifact_html"),
		Run: mcpToolCreateEvolutionWork,
	})
	add(&mcpTool{
		Name: "update_evolution_work", Title: "更新模型进化史作品", Category: "evolution_works", CategoryLabel: "模型进化史",
		Description: "按后台作品记录 id 更新模型进化史作品，只需传入要修改的字段，未传字段保持原值。可用 slug 修改前台访问标识（建议使用 HTML 原文件名去掉扩展名，全局唯一）；cover_image 传新的图床 URL，不传则保留原封面；artifact_html 不传则保留原 HTML 文件；description 表示作品创建背景。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id":                mcpIntProp("作品记录 ID（必填）：后台管理记录主键，可从 list_evolution_works 返回的 id 获取；仅更新/删除使用，不是前台访问地址（前台使用 slug）"),
			"slug":              mcpStringProp("新的前台访问 slug（可选）：仅允许小写字母、数字、点、横线、下划线且全局唯一；建议使用作品 HTML 原文件名去掉扩展名；不传则保持原值"),
			"title":             mcpStringProp("新的作品标题（可选，最多 10 个中文长度，英文字母按 0.5 计）"),
			"work_date":         mcpStringProp("新的作品日期（可选，格式 YYYY-MM-DD）"),
			"platform":          mcpStringProp("新的输出平台名称（可选，如 OpenCode、ZCode）"),
			"model":             mcpStringProp("新的输出模型名称（可选，如 deepseek-v4.1-flash）"),
			"description":       mcpStringProp("新的创作背景（可选）：说明为什么创建该作品（不是作品画面描述），最多 80 个中文长度；前台展示在事件下方"),
			"event_title":       mcpStringProp("新的事件标题（可选，最多 20 个中文长度）；要清除事件时需同时把 event_title 与 event_date 传为空字符串"),
			"event_date":        mcpStringProp("新的事件日期（可选，YYYY-MM-DD）；要清除事件时需同时把 event_title 与 event_date 传为空字符串"),
			"cover_image":       mcpStringProp("新的封面图 URL（可选）：先调用 upload_image 获取 url；不传则保留原封面图"),
			"artifact_filename": mcpStringProp("新的作品 HTML 文件名（可选）：原始 HTML 文件名，用于展示与记录"),
			"artifact_html":     mcpStringProp("新的作品单文件 HTML 内容（可选，最大 5MB）：完整 HTML 文本；不传则保留原 HTML 文件"),
		}, "id"),
		Run: mcpToolUpdateEvolutionWork,
	})
	add(&mcpTool{
		Name: "delete_evolution_work", Title: "删除模型进化史作品", Category: "evolution_works", CategoryLabel: "模型进化史",
		Description: "按后台作品记录 id 删除模型进化史作品及其 HTML 内容，操作不可恢复，删除后原前台访问 /evolution/{slug}/ 失效。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id": mcpIntProp("作品记录 ID（必填）：后台管理记录主键，可从 list_evolution_works 返回的 id 获取；不是前台访问 slug"),
		}, "id"),
		Run: mcpToolDeleteEvolutionWork,
	})
	add(&mcpTool{
		Name: "list_article_prompts", Title: "获取写作提示词列表", Category: "article_prompts", CategoryLabel: "写作提示词", ReadOnly: true,
		Description: "分页查询文章创作提示词摘要，支持关键词与启用状态筛选。返回 items（id、name、slug、description、is_enabled、sort_order、created_at、updated_at，不含完整正文）、total、page、page_size、pages。典型场景：管理 Agent 浏览可维护的提示词；普通创作 Agent 已知具体提示词时可直接调用 get_article_prompt 按 slug 读取。下一步可调用 get_article_prompt（按 id 或 slug）获取完整 content。",
		InputSchema: mcpObjectSchema(map[string]any{
			"page":       mcpIntProp("页码，从 1 开始，默认 1"),
			"page_size":  mcpIntProp("每页数量，默认 20，最大 200"),
			"query":      mcpStringProp("关键词，匹配 name、slug 或 description"),
			"is_enabled": mcpBoolProp("按启用状态筛选：true 仅启用，false 仅禁用；省略返回全部"),
		}),
		Annotations:    map[string]any{"readOnlyHint": true, "destructiveHint": false, "idempotentHint": true, "openWorldHint": false},
		RunWithContext: mcpToolListArticlePrompts,
	})
	add(&mcpTool{
		Name: "get_article_prompt", Title: "获取写作提示词详情", Category: "article_prompts", CategoryLabel: "写作提示词", ReadOnly: true,
		Description: "按 slug 或 id 读取一条具体文章创作提示词的完整内容，返回 name、slug、description、content、is_enabled、sort_order、created_at、updated_at。普通创作 Agent 应按用户指定的 slug 精确读取，然后严格按照 content 中的采集步骤、判断规则和输出模板创作文章；站点通用写作规范仍通过 get_article_guidelines 获取。参数 id 与 slug 必须且只能提供一个；提示词不存在时返回 not_found，可调用 list_article_prompts 核对。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id":   mcpIntProp("提示词 ID（正整数，来自 list_article_prompts；与 slug 二选一）"),
			"slug": mcpStringProp("提示词 slug（稳定标识，普通 Agent 推荐传此参数；与 id 二选一）"),
		}),
		Annotations:    map[string]any{"readOnlyHint": true, "destructiveHint": false, "idempotentHint": true, "openWorldHint": false},
		RunWithContext: mcpToolGetArticlePrompt,
	})
	add(&mcpTool{
		Name: "create_article_prompt", Title: "创建写作提示词", Category: "article_prompts", CategoryLabel: "写作提示词",
		Description: "创建一条文章创作提示词（仅管理角色访问令牌可用）。name 必填（≤80 字符）、slug 必填且全局唯一（小写字母/数字/连字符，≤120 字符）、description 可选（≤500 字符，说明适用场景）、content 必填（≤100000 字符，包含采集步骤、判断规则、输出模板等完整自包含提示词）、is_enabled 可选默认 true、sort_order 可选默认 99。返回创建的完整提示词并写入创建审计。提交前建议先用 list_article_prompts 检查 slug 与名称避免重复。",
		InputSchema: mcpObjectSchema(map[string]any{
			"name":        mcpStringProp("提示词名称，必填，最长 80 个 Unicode 字符"),
			"slug":        mcpStringProp("唯一 slug，必填，仅小写字母/数字/连字符，最长 120 字符，如 github-weekly"),
			"description": mcpStringProp("用途与适用场景说明，可选，最长 500 个 Unicode 字符"),
			"content":     mcpStringProp("完整创作提示词正文，必填，包含固定步骤、信息采集规则、输出模板等，最长 100000 个 Unicode 字符"),
			"is_enabled":  mcpBoolProp("是否启用，默认 true；禁用后仍可由管理 Agent/后台读取维护"),
			"sort_order":  mcpIntProp("排序值，默认 99，最小 0"),
		}, "name", "slug", "content"),
		Annotations:    map[string]any{"readOnlyHint": false, "destructiveHint": false, "idempotentHint": false, "openWorldHint": false},
		RunWithContext: mcpToolCreateArticlePrompt,
	})
	add(&mcpTool{
		Name: "update_article_prompt", Title: "更新写作提示词", Category: "article_prompts", CategoryLabel: "写作提示词",
		Description: "按提示词 ID 更新文章创作提示词（仅管理角色访问令牌可用）。只需传入需要修改的字段，省略字段保持原值：name、slug、description、content、is_enabled、sort_order；slug 修改后保持全局唯一；未发生实际字段变化时不写更新审计，发生变更时记录变更项摘要并更新 updated_at。返回更新后的完整提示词。典型场景：管理 Agent 按用户要求维护已有提示词内容、模板或启停状态。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id":          mcpIntProp("提示词 ID（正整数，来自 list_article_prompts）"),
			"name":        mcpStringProp("新名称，最长 80 个 Unicode 字符"),
			"slug":        mcpStringProp("新 slug，仅小写字母/数字/连字符，全局唯一，最长 120 字符"),
			"description": mcpStringProp("新用途说明，最长 500 个 Unicode 字符；可传空字符串清空"),
			"content":     mcpStringProp("新提示词正文，最长 100000 个 Unicode 字符"),
			"is_enabled":  mcpBoolProp("是否启用"),
			"sort_order":  mcpIntProp("排序值，最小 0"),
		}, "id"),
		Annotations:    map[string]any{"readOnlyHint": false, "destructiveHint": false, "idempotentHint": true, "openWorldHint": false},
		RunWithContext: mcpToolUpdateArticlePrompt,
	})
	add(&mcpTool{
		Name: "delete_article_prompt", Title: "删除写作提示词", Category: "article_prompts", CategoryLabel: "写作提示词",
		Description: "按提示词 ID 删除文章创作提示词（仅管理角色访问令牌可用）。删除不可恢复，写入删除审计摘要（含名称与 slug，不记录提示词正文）；删除后 get_article_prompt 按 id/slug 将返回 not_found。典型场景：管理 Agent 清理废弃提示词；可先调用 list_article_prompts 核对目标 ID。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id": mcpIntProp("提示词 ID（正整数，来自 list_article_prompts）"),
		}, "id"),
		Annotations:    map[string]any{"readOnlyHint": false, "destructiveHint": true, "idempotentHint": false, "openWorldHint": false},
		RunWithContext: mcpToolDeleteArticlePrompt,
	})
	add(&mcpTool{
		Name: "get_overview", Title: "获取平台概览", Category: "system", CategoryLabel: "系统与统计", ReadOnly: true,
		Description:    "获取平台概览，作为推荐工作流第一步：返回平台版本、当前身份与令牌角色、资源数量统计、当前凭据可调用的工具列表、工具目录刷新说明与问题反馈入口提示。典型场景：开始任务前确认能力边界与下一步工具；返回内容可用于选择 list/get/执行工具，不修改任何数据。",
		InputSchema:    mcpObjectSchema(map[string]any{}),
		Annotations:    map[string]any{"readOnlyHint": true, "destructiveHint": false, "idempotentHint": true, "openWorldHint": false},
		RunWithContext: mcpToolGetOverview,
	})

	// ---------- agent feedback ----------
	add(&mcpTool{
		Name: "list_feedback", Title: "查询问题反馈", Category: "feedback", CategoryLabel: "问题反馈", ReadOnly: true,
		Description: "查询 Agent 问题反馈列表（Agent 安全视图），支持按关键词、工具名、分类、优先级、状态与「仅看当前凭据提交」筛选并分页。返回 items、total、page、page_size、pages；每条包含 id、category、priority、tool_name、title、detail、suggestion、status、resolution_note、is_mine、created_at、updated_at，不返回提交人/凭据/IP/User-Agent 等内部上下文。提交新反馈前应先调用本工具按 tool_name 或 query 查重；已解决或已忽略的相似问题不要重复提交；需要详情可调用 get_feedback。",
		InputSchema: mcpObjectSchema(map[string]any{
			"page":      mcpIntProp("页码，从 1 开始，默认 1"),
			"page_size": mcpIntProp("每页数量，默认 20，最大 200"),
			"query":     mcpStringProp("关键词，匹配标题、详情、建议或工具名"),
			"tool_name": mcpStringProp("涉及工具名精确筛选，如 list_articles、submit_feedback"),
			"category":  map[string]any{"type": "string", "enum": store.FeedbackCategories, "description": "反馈分类筛选：description_mismatch=描述不符、param_ambiguity=参数歧义、error_unclear=错误信息不清、capability_missing=能力缺失、runtime_error=运行时报错、other=其他"},
			"priority":  map[string]any{"type": "string", "enum": store.FeedbackPriorities, "description": "优先级筛选：low=低、medium=中、high=高"},
			"status":    map[string]any{"type": "string", "enum": store.FeedbackStatuses, "description": "处理状态筛选：open=待处理、in_progress=处理中、resolved=已解决、ignored=已忽略"},
			"only_mine": mcpBoolProp("仅返回当前访问令牌（凭据）提交的反馈，默认 false"),
		}),
		Annotations:    map[string]any{"readOnlyHint": true, "destructiveHint": false, "idempotentHint": true, "openWorldHint": false},
		RunWithContext: mcpToolListFeedback,
	})
	add(&mcpTool{
		Name: "get_feedback", Title: "获取问题反馈详情", Category: "feedback", CategoryLabel: "问题反馈", ReadOnly: true,
		Description: "按反馈 ID 获取 Agent 安全视图详情，内容字段同 list_feedback，并根据当前访问令牌标记 is_mine；不返回提交人/凭据/IP/User-Agent 等内部上下文。典型场景：查看某条反馈的处理状态与 resolution_note；下一步可调用 list_feedback 返回列表，或由管理角色调用 update_feedback 更新处理状态。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id": mcpIntProp("问题反馈 ID（正整数，来自 list_feedback 的 items[].id 或 submit_feedback 返回的 id）"),
		}, "id"),
		Annotations:    map[string]any{"readOnlyHint": true, "destructiveHint": false, "idempotentHint": true, "openWorldHint": false},
		RunWithContext: mcpToolGetFeedback,
	})
	add(&mcpTool{
		Name: "submit_feedback", Title: "提交问题反馈", Category: "feedback", CategoryLabel: "问题反馈",
		Description: "向平台提交 Agent 问题反馈（所有有效访问令牌均可调用）。提交前必须先用 list_feedback 按 tool_name 或关键词查重，避免重复提交；已解决或已忽略的相似问题不要重复。category 分类必填：description_mismatch=描述不符（工具描述/guide 与实际行为不符）、param_ambiguity=参数歧义（参数名/类型/默认值/范围或说明有歧义）、error_unclear=错误信息不清（错误信息模糊或缺少下一步指引）、capability_missing=能力缺失（需要但平台未提供工具/参数能力）、runtime_error=运行时报错（执行报错/超时/数据异常）、other=其他（必须在 detail 写清说明）；priority 优先级可选：low=低（仅文案/示例/易用性优化且不影响正确调用）、medium=中（容易误解/需额外试错但能完成，默认）、high=高（阻断任务/频繁失败/可能造成错误结果）。返回 id、status、idempotent_replay 与 Agent 安全视图；下一步可调用 get_feedback 或 list_feedback 查看处理进度。禁止在内容中填写密码、访问令牌、私钥等敏感值。",
		InputSchema: mcpObjectSchema(map[string]any{
			"category":        map[string]any{"type": "string", "enum": store.FeedbackCategories, "description": "反馈分类（必填）：description_mismatch=描述不符、param_ambiguity=参数歧义、error_unclear=错误信息不清、capability_missing=能力缺失、runtime_error=运行时报错、other=其他（需在 detail 说明）"},
			"priority":        map[string]any{"type": "string", "enum": store.FeedbackPriorities, "description": "优先级/严重度，默认 medium：low=仅文案/示例/易用性且不影响正确调用；medium=容易误解或需额外试错但能完成；high=阻断任务、频繁失败或可能造成错误结果"},
			"tool_name":       mcpStringProp("涉及工具名，可来自 tools/list，最长 64 个字符；平台级反馈可留空"),
			"title":           mcpStringProp("反馈标题，必填，最长 80 个字符（按 Unicode 字符数）"),
			"detail":          mcpStringProp("问题详情，必填，最长 2000 个字符；分类为 other 时必须写清具体说明；不要包含密码、访问令牌、私钥等敏感值"),
			"suggestion":      mcpStringProp("改进建议，可选，最长 1000 个字符"),
			"idempotency_key": mcpStringProp("可选幂等键（最长 128 个字符）；同一访问令牌重复提交相同 key 返回第一次创建的反馈，idempotent_replay=true"),
		}, "category", "title", "detail"),
		Annotations:    map[string]any{"readOnlyHint": false, "destructiveHint": false, "idempotentHint": false, "openWorldHint": false},
		AllowReadonly:  true,
		RunWithContext: mcpToolSubmitFeedback,
	})
	add(&mcpTool{
		Name: "update_feedback", Title: "更新问题反馈处理状态", Category: "feedback", CategoryLabel: "问题反馈",
		Description: "按反馈 ID 更新处理状态或处理备注（仅管理角色访问令牌可用；只读令牌不可见且调用返回权限错误）。只需传要修改的字段，省略的字段保持原值：status 支持 open=待处理、in_progress=处理中、resolved=已解决、ignored=已忽略；resolution_note 为处理回复/备注（可传空字符串清空）。典型场景：开发者处理反馈后更新状态并写备注；返回 Agent 安全视图，不返回内部上下文。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id":              mcpIntProp("问题反馈 ID（正整数）"),
			"status":          map[string]any{"type": "string", "enum": store.FeedbackStatuses, "description": "处理状态：open=待处理、in_progress=处理中、resolved=已解决、ignored=已忽略"},
			"resolution_note": mcpStringProp("处理备注/回复，最长 2000 个字符；传空字符串可清空，省略则保留原值"),
		}, "id"),
		Annotations:    map[string]any{"readOnlyHint": false, "destructiveHint": false, "idempotentHint": true, "openWorldHint": false},
		RunWithContext: mcpToolUpdateFeedback,
	})
	add(&mcpTool{
		Name: "delete_feedback", Title: "删除问题反馈", Category: "feedback", CategoryLabel: "问题反馈",
		Description: "按反馈 ID 删除问题反馈（仅管理角色访问令牌可用；只读令牌不可见且调用返回权限错误）。删除不可恢复，同时写入删除审计记录；典型场景：管理员清理无效或重复反馈。批量删除请使用管理后台问题反馈页或 REST 接口 /api/v1/admin/feedback/batch-delete。",
		InputSchema: mcpObjectSchema(map[string]any{
			"id": mcpIntProp("问题反馈 ID（正整数）"),
		}, "id"),
		Annotations:    map[string]any{"readOnlyHint": false, "destructiveHint": true, "idempotentHint": false, "openWorldHint": false},
		RunWithContext: mcpToolDeleteFeedback,
	})
	return tools
}

// ---------- tool argument helpers ----------

func mcpGetString(args map[string]any, key string) (string, bool, error) {
	raw, ok := args[key]
	if !ok {
		return "", false, nil
	}
	if raw == nil {
		return "", true, nil
	}
	s, ok := raw.(string)
	if !ok {
		return "", true, fmt.Errorf("参数 %s 必须为字符串", key)
	}
	return s, true, nil
}

func mcpGetBool(args map[string]any, key string) (bool, bool, error) {
	raw, ok := args[key]
	if !ok {
		return false, false, nil
	}
	b, ok := raw.(bool)
	if !ok {
		return false, true, fmt.Errorf("参数 %s 必须为布尔值", key)
	}
	return b, true, nil
}

func mcpAsInt64(raw any, key string) (int64, error) {
	switch v := raw.(type) {
	case float64:
		if math.Trunc(v) != v {
			return 0, fmt.Errorf("参数 %s 必须为整数", key)
		}
		return int64(v), nil
	case int:
		return int64(v), nil
	case int64:
		return v, nil
	case json.Number:
		n, err := v.Int64()
		if err != nil {
			return 0, fmt.Errorf("参数 %s 必须为整数", key)
		}
		return n, nil
	default:
		return 0, fmt.Errorf("参数 %s 必须为整数", key)
	}
}

func mcpGetInt64(args map[string]any, key string) (int64, bool, error) {
	raw, ok := args[key]
	if !ok {
		return 0, false, nil
	}
	if raw == nil {
		return 0, true, nil
	}
	n, err := mcpAsInt64(raw, key)
	return n, true, err
}

func mcpGetInt(args map[string]any, key string) (int, bool, error) {
	n, ok, err := mcpGetInt64(args, key)
	if err != nil || !ok {
		return 0, ok, err
	}
	return int(n), true, nil
}

func mcpGetInt64Slice(args map[string]any, key string) ([]int64, bool, error) {
	raw, ok := args[key]
	if !ok {
		return nil, false, nil
	}
	if raw == nil {
		return []int64{}, true, nil
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, true, fmt.Errorf("参数 %s 必须为整数数组", key)
	}
	out := make([]int64, 0, len(list))
	for _, item := range list {
		n, err := mcpAsInt64(item, key)
		if err != nil {
			return nil, true, err
		}
		out = append(out, n)
	}
	return out, true, nil
}

func mcpStringOr(args map[string]any, key, def string) (string, error) {
	v, ok, err := mcpGetString(args, key)
	if err != nil {
		return "", err
	}
	if !ok {
		return def, nil
	}
	return v, nil
}

func mcpInt64Or(args map[string]any, key string, def int64) (int64, error) {
	v, ok, err := mcpGetInt64(args, key)
	if err != nil {
		return 0, err
	}
	if !ok {
		return def, nil
	}
	return v, nil
}

func mcpIntOr(args map[string]any, key string, def int) (int, error) {
	v, ok, err := mcpGetInt(args, key)
	if err != nil {
		return 0, err
	}
	if !ok {
		return def, nil
	}
	return v, nil
}

func mcpBoolOr(args map[string]any, key string, def bool) (bool, error) {
	v, ok, err := mcpGetBool(args, key)
	if err != nil {
		return false, err
	}
	if !ok {
		return def, nil
	}
	return v, nil
}

func mcpRequiredID(args map[string]any) (int64, error) {
	id, ok, err := mcpGetInt64(args, "id")
	if err != nil {
		return 0, err
	}
	if !ok || id <= 0 {
		return 0, errors.New("参数 id 必须为正整数")
	}
	return id, nil
}

// ---------- article tools ----------

func mcpToolListArticles(s *Server, args map[string]any) (any, error) {
	page, err := mcpIntOr(args, "page", 1)
	if err != nil {
		return nil, err
	}
	pageSize, err := mcpIntOr(args, "page_size", 20)
	if err != nil {
		return nil, err
	}
	query, err := mcpStringOr(args, "query", "")
	if err != nil {
		return nil, err
	}
	slug, err := mcpStringOr(args, "slug", "")
	if err != nil {
		return nil, err
	}
	categoryID, err := mcpInt64Or(args, "category_id", 0)
	if err != nil {
		return nil, err
	}
	tagID, err := mcpInt64Or(args, "tag_id", 0)
	if err != nil {
		return nil, err
	}
	subjectID, err := mcpInt64Or(args, "subject_id", 0)
	if err != nil {
		return nil, err
	}
	topicID, err := mcpInt64Or(args, "topic_id", 0)
	if err != nil {
		return nil, err
	}
	includeDraft, err := mcpBoolOr(args, "include_draft", true)
	if err != nil {
		return nil, err
	}
	sortKey, err := mcpStringOr(args, "sort", "time")
	if err != nil {
		return nil, err
	}
	sortOpt := store.SortTime
	switch strings.ToLower(strings.TrimSpace(sortKey)) {
	case "top":
		sortOpt = store.SortTop
	case "views":
		sortOpt = store.SortViews
	case "hot":
		sortOpt = store.SortHot
	case "time", "":
		sortOpt = store.SortTime
	default:
		return nil, errors.New("参数 sort 仅支持 time、top、views、hot")
	}
	return s.store.ListArticles(store.ListParams{
		Page: page, PageSize: pageSize, Sort: sortOpt,
		CategoryID: categoryID, TagID: tagID, SubjectID: subjectID, TopicID: topicID,
		Query: query, Slug: slug, IncludeDraft: includeDraft,
	})
}

func mcpToolGetArticle(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	a, err := s.store.GetArticleForAdmin(id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, errors.New("文章不存在")
	}
	return a, nil
}

func applyArticleArgs(a *store.AdminArticle, args map[string]any) error {
	stringFields := map[string]*string{
		"title": &a.Title, "summary": &a.Summary, "body": &a.Body,
		"slug": &a.Slug, "img_link": &a.ImgLink,
	}
	for key, target := range stringFields {
		v, ok, err := mcpGetString(args, key)
		if err != nil {
			return err
		}
		if ok {
			*target = v
		}
	}
	boolFields := map[string]*bool{
		"is_top": &a.IsTop, "is_publish": &a.IsPublish,
	}
	for key, target := range boolFields {
		v, ok, err := mcpGetBool(args, key)
		if err != nil {
			return err
		}
		if ok {
			*target = v
		}
	}
	if v, ok, err := mcpGetInt64(args, "category_id"); err != nil {
		return err
	} else if ok {
		a.CategoryID = v
	}
	if v, ok, err := mcpGetInt64Slice(args, "tag_ids"); err != nil {
		return err
	} else if ok {
		a.TagIDs = v
	}
	if raw, ok := args["topic_id"]; ok {
		if raw == nil {
			a.TopicID = nil
		} else {
			id, err := mcpAsInt64(raw, "topic_id")
			if err != nil {
				return err
			}
			if id > 0 {
				a.TopicID = &id
			} else {
				a.TopicID = nil
			}
		}
	}
	if raw, ok := args["topic_order"]; ok {
		if raw == nil {
			a.TopicOrder = nil
		} else {
			n, err := mcpAsInt64(raw, "topic_order")
			if err != nil {
				return err
			}
			v := int(n)
			a.TopicOrder = &v
		}
	}
	if raw, ok := args["topic_short_title"]; ok {
		if raw == nil {
			a.TopicShortTitle = nil
		} else {
			v, ok := raw.(string)
			if !ok {
				return errors.New("参数 topic_short_title 必须为字符串")
			}
			a.TopicShortTitle = &v
		}
	}
	return nil
}

func mcpArticleMutationResult(a *store.AdminArticle, id int64) map[string]any {
	url := "/article/" + a.Slug + "/"
	if a.TopicID != nil && *a.TopicID > 0 {
		url = "/subject/article/" + a.Slug + "/"
	}
	return map[string]any{
		"id":                id,
		"slug":              a.Slug,
		"title":             a.Title,
		"is_publish":        a.IsPublish,
		"category_id":       a.CategoryID,
		"tag_ids":           a.TagIDs,
		"topic_id":          a.TopicID,
		"topic_order":       a.TopicOrder,
		"topic_short_title": a.TopicShortTitle,
		"url":               url,
	}
}

func mcpToolCreateArticle(s *Server, args map[string]any) (any, error) {
	a := store.AdminArticle{IsPublish: true}
	if err := applyArticleArgs(&a, args); err != nil {
		return nil, err
	}
	if err := validateArticle(&a); err != nil {
		return nil, err
	}
	id, err := s.store.SaveArticle(&a, 0)
	if err != nil {
		return nil, errors.New(friendlyDBError(err))
	}
	saved, err := s.store.GetArticleForAdmin(id)
	if err != nil {
		return nil, err
	}
	if saved == nil {
		return nil, errors.New("文章创建后回读失败")
	}
	return mcpArticleMutationResult(saved, id), nil
}

func mcpToolUpdateArticle(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	existing, err := s.store.GetArticleForAdmin(id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("文章不存在")
	}
	if err := applyArticleArgs(existing, args); err != nil {
		return nil, err
	}
	if err := validateArticle(existing); err != nil {
		return nil, err
	}
	if _, err := s.store.SaveArticle(existing, id); err != nil {
		return nil, errors.New(friendlyDBError(err))
	}
	saved, err := s.store.GetArticleForAdmin(id)
	if err != nil {
		return nil, err
	}
	if saved == nil {
		return nil, errors.New("文章更新后回读失败")
	}
	return mcpArticleMutationResult(saved, id), nil
}

func mcpToolDeleteArticle(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	existing, err := s.store.GetArticleForAdmin(id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("文章不存在")
	}
	if err := s.store.DeleteArticle(id); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

// ---------- category tools ----------

func mcpCategoryOutput(c store.Category, withCounts bool) map[string]any {
	m := map[string]any{
		"id": c.ID, "name": c.Name, "slug": c.Slug, "description": c.Description,
		"created_at": c.CreatedAt, "updated_at": c.UpdatedAt,
	}
	if withCounts {
		m["total_num"] = c.TotalNum
	}
	return m
}

func mcpToolListCategories(s *Server, args map[string]any) (any, error) {
	withCounts, err := mcpBoolOr(args, "with_counts", true)
	if err != nil {
		return nil, err
	}
	var items []store.Category
	if withCounts {
		items, err = s.store.ListAllCategoriesWithCounts()
	} else {
		items, err = s.store.ListCategories(false)
	}
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(items))
	for _, c := range items {
		out = append(out, mcpCategoryOutput(c, withCounts))
	}
	return out, nil
}

func mcpToolGetCategory(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	c, err := s.store.GetCategoryByID(id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, errors.New("分类不存在")
	}
	return c, nil
}

func mcpToolCreateCategory(s *Server, args map[string]any) (any, error) {
	c := store.Category{}
	name, err := mcpStringOr(args, "name", "")
	if err != nil {
		return nil, err
	}
	slug, err := mcpStringOr(args, "slug", "")
	if err != nil {
		return nil, err
	}
	desc, err := mcpStringOr(args, "description", "")
	if err != nil {
		return nil, err
	}
	c.Name, c.Slug, c.Description = name, slug, desc
	if strings.TrimSpace(c.Name) == "" {
		return nil, errors.New("名称不能为空")
	}
	id, err := s.store.SaveCategory(&c, 0)
	if err != nil {
		return nil, errors.New(friendlyDBError(err))
	}
	c.ID = id
	return c, nil
}

func mcpToolUpdateCategory(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	c, err := s.store.GetCategoryByID(id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, errors.New("分类不存在")
	}
	for key, target := range map[string]*string{"name": &c.Name, "slug": &c.Slug, "description": &c.Description} {
		v, ok, err := mcpGetString(args, key)
		if err != nil {
			return nil, err
		}
		if ok {
			*target = v
		}
	}
	if strings.TrimSpace(c.Name) == "" {
		return nil, errors.New("名称不能为空")
	}
	if _, err := s.store.SaveCategory(c, id); err != nil {
		return nil, errors.New(friendlyDBError(err))
	}
	return c, nil
}

func mcpToolDeleteCategory(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	if c, err := s.store.GetCategoryByID(id); err != nil {
		return nil, err
	} else if c == nil {
		return nil, errors.New("分类不存在")
	}
	if err := s.store.DeleteCategory(id); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

// ---------- tag tools ----------

func mcpTagOutput(t store.Tag, withCounts bool) map[string]any {
	m := map[string]any{
		"id": t.ID, "name": t.Name, "slug": t.Slug, "description": t.Description,
		"created_at": t.CreatedAt, "updated_at": t.UpdatedAt,
	}
	if withCounts {
		m["total_num"] = t.TotalNum
	}
	return m
}

func mcpToolListTags(s *Server, args map[string]any) (any, error) {
	withCounts, err := mcpBoolOr(args, "with_counts", true)
	if err != nil {
		return nil, err
	}
	var items []store.Tag
	if withCounts {
		items, err = s.store.ListAllTagsWithCounts(0)
	} else {
		items, err = s.store.ListTags(false, 0)
	}
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(items))
	for _, t := range items {
		out = append(out, mcpTagOutput(t, withCounts))
	}
	return out, nil
}

func mcpToolGetTag(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	t, err := s.store.GetTagByID(id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, errors.New("标签不存在")
	}
	return t, nil
}

func mcpToolCreateTag(s *Server, args map[string]any) (any, error) {
	t := store.Tag{}
	name, err := mcpStringOr(args, "name", "")
	if err != nil {
		return nil, err
	}
	slug, err := mcpStringOr(args, "slug", "")
	if err != nil {
		return nil, err
	}
	desc, err := mcpStringOr(args, "description", "")
	if err != nil {
		return nil, err
	}
	t.Name, t.Slug, t.Description = name, slug, desc
	if strings.TrimSpace(t.Name) == "" {
		return nil, errors.New("名称不能为空")
	}
	id, err := s.store.SaveTag(&t, 0)
	if err != nil {
		return nil, errors.New(friendlyDBError(err))
	}
	t.ID = id
	return t, nil
}

func mcpToolUpdateTag(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	t, err := s.store.GetTagByID(id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, errors.New("标签不存在")
	}
	for key, target := range map[string]*string{"name": &t.Name, "slug": &t.Slug, "description": &t.Description} {
		v, ok, err := mcpGetString(args, key)
		if err != nil {
			return nil, err
		}
		if ok {
			*target = v
		}
	}
	if strings.TrimSpace(t.Name) == "" {
		return nil, errors.New("名称不能为空")
	}
	if _, err := s.store.SaveTag(t, id); err != nil {
		return nil, errors.New(friendlyDBError(err))
	}
	return t, nil
}

func mcpToolDeleteTag(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	if t, err := s.store.GetTagByID(id); err != nil {
		return nil, err
	} else if t == nil {
		return nil, errors.New("标签不存在")
	}
	if err := s.store.DeleteTag(id); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

// ---------- subject tools ----------

func mcpToolListSubjects(s *Server, args map[string]any) (any, error) {
	withCount, err := mcpBoolOr(args, "with_count", true)
	if err != nil {
		return nil, err
	}
	return s.store.ListSubjects(withCount)
}

func mcpToolGetSubject(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	sub, err := s.store.GetSubject(id)
	if err != nil {
		return nil, err
	}
	if sub == nil {
		return nil, errors.New("专题不存在")
	}
	return sub, nil
}

func applySubjectArgs(sub *store.Subject, args map[string]any) error {
	for key, target := range map[string]*string{"name": &sub.Name, "description": &sub.Description, "cover_image": &sub.CoverImage} {
		v, ok, err := mcpGetString(args, key)
		if err != nil {
			return err
		}
		if ok {
			*target = v
		}
	}
	if v, ok, err := mcpGetInt(args, "sort_order"); err != nil {
		return err
	} else if ok {
		sub.SortOrder = v
	}
	return nil
}

func mcpToolCreateSubject(s *Server, args map[string]any) (any, error) {
	sub := store.Subject{SortOrder: 99}
	if err := applySubjectArgs(&sub, args); err != nil {
		return nil, err
	}
	if strings.TrimSpace(sub.Name) == "" {
		return nil, errors.New("名称不能为空")
	}
	id, err := s.store.SaveSubject(&sub, 0)
	if err != nil {
		return nil, errors.New(friendlyDBError(err))
	}
	sub.ID = id
	return sub, nil
}

func mcpToolUpdateSubject(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	sub, err := s.store.GetSubject(id)
	if err != nil {
		return nil, err
	}
	if sub == nil {
		return nil, errors.New("专题不存在")
	}
	if err := applySubjectArgs(sub, args); err != nil {
		return nil, err
	}
	if strings.TrimSpace(sub.Name) == "" {
		return nil, errors.New("名称不能为空")
	}
	if _, err := s.store.SaveSubject(sub, id); err != nil {
		return nil, errors.New(friendlyDBError(err))
	}
	return sub, nil
}

func mcpToolDeleteSubject(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	if sub, err := s.store.GetSubject(id); err != nil {
		return nil, err
	} else if sub == nil {
		return nil, errors.New("专题不存在")
	}
	if err := s.store.DeleteSubject(id); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

// ---------- topic tools ----------

func mcpToolListTopics(s *Server, args map[string]any) (any, error) {
	subjectID, err := mcpInt64Or(args, "subject_id", 0)
	if err != nil {
		return nil, err
	}
	return s.store.ListTopics(subjectID)
}

func mcpToolGetTopic(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	t, err := s.store.GetTopic(id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, errors.New("主题不存在")
	}
	return t, nil
}

func applyTopicArgs(t *store.Topic, args map[string]any) error {
	for key, target := range map[string]*string{"name": &t.Name} {
		v, ok, err := mcpGetString(args, key)
		if err != nil {
			return err
		}
		if ok {
			*target = v
		}
	}
	if v, ok, err := mcpGetInt64(args, "subject_id"); err != nil {
		return err
	} else if ok {
		t.SubjectID = v
	}
	if v, ok, err := mcpGetInt(args, "sort_order"); err != nil {
		return err
	} else if ok {
		t.SortOrder = v
	}
	return nil
}

func mcpToolCreateTopic(s *Server, args map[string]any) (any, error) {
	t := store.Topic{SortOrder: 99}
	if err := applyTopicArgs(&t, args); err != nil {
		return nil, err
	}
	if strings.TrimSpace(t.Name) == "" || t.SubjectID <= 0 {
		return nil, errors.New("名称和所属专题必填")
	}
	id, err := s.store.SaveTopic(&t, 0)
	if err != nil {
		return nil, errors.New(friendlyDBError(err))
	}
	t.ID = id
	return t, nil
}

func mcpToolUpdateTopic(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	t, err := s.store.GetTopic(id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, errors.New("主题不存在")
	}
	if err := applyTopicArgs(t, args); err != nil {
		return nil, err
	}
	if strings.TrimSpace(t.Name) == "" || t.SubjectID <= 0 {
		return nil, errors.New("名称和所属专题必填")
	}
	if _, err := s.store.SaveTopic(t, id); err != nil {
		return nil, errors.New(friendlyDBError(err))
	}
	return t, nil
}

func mcpToolDeleteTopic(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	if t, err := s.store.GetTopic(id); err != nil {
		return nil, err
	} else if t == nil {
		return nil, errors.New("主题不存在")
	}
	if err := s.store.DeleteTopic(id); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

// ---------- note tools ----------

func mcpNoteOutput(n *store.Note) map[string]any {
	return map[string]any{
		"id": n.ID, "title": n.Title, "content": n.Content,
		"tags": strings.Join(n.Tags, ","), "is_publish": n.IsPublish,
		"created_at": n.CreatedAt, "updated_at": n.UpdatedAt,
	}
}

func mcpToolListNotes(s *Server, args map[string]any) (any, error) {
	includeDraft, err := mcpBoolOr(args, "include_draft", true)
	if err != nil {
		return nil, err
	}
	notes, err := s.store.ListNotes(includeDraft)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(notes))
	for i := range notes {
		out = append(out, mcpNoteOutput(&notes[i]))
	}
	return out, nil
}

func mcpToolGetNote(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	n, err := s.store.GetNote(id)
	if err != nil {
		return nil, err
	}
	if n == nil {
		return nil, errors.New("笔记不存在")
	}
	return mcpNoteOutput(n), nil
}

func applyNoteArgs(n *store.Note, args map[string]any) error {
	if v, ok, err := mcpGetString(args, "title"); err != nil {
		return err
	} else if ok {
		n.Title = v
	}
	if v, ok, err := mcpGetString(args, "content"); err != nil {
		return err
	} else if ok {
		n.Content = v
	}
	if v, ok, err := mcpGetString(args, "tags"); err != nil {
		return err
	} else if ok {
		n.TagsRaw = v
	}
	if v, ok, err := mcpGetBool(args, "is_publish"); err != nil {
		return err
	} else if ok {
		n.IsPublish = v
	}
	return nil
}

func mcpToolCreateNote(s *Server, args map[string]any) (any, error) {
	n := store.Note{IsPublish: true}
	if err := applyNoteArgs(&n, args); err != nil {
		return nil, err
	}
	if strings.TrimSpace(n.Title) == "" {
		return nil, errors.New("标题不能为空")
	}
	id, err := s.store.SaveNote(&n, 0)
	if err != nil {
		return nil, err
	}
	saved, err := s.store.GetNote(id)
	if err != nil {
		return nil, err
	}
	return mcpNoteOutput(saved), nil
}

func mcpToolUpdateNote(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	n, err := s.store.GetNote(id)
	if err != nil {
		return nil, err
	}
	if n == nil {
		return nil, errors.New("笔记不存在")
	}
	if err := applyNoteArgs(n, args); err != nil {
		return nil, err
	}
	if strings.TrimSpace(n.Title) == "" {
		return nil, errors.New("标题不能为空")
	}
	if _, err := s.store.SaveNote(n, id); err != nil {
		return nil, err
	}
	saved, err := s.store.GetNote(id)
	if err != nil {
		return nil, err
	}
	return mcpNoteOutput(saved), nil
}

func mcpToolDeleteNote(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	if n, err := s.store.GetNote(id); err != nil {
		return nil, err
	} else if n == nil {
		return nil, errors.New("笔记不存在")
	}
	if err := s.store.DeleteNote(id); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

// ---------- friend link tools ----------

func mcpToolListFriendLinks(s *Server, _ map[string]any) (any, error) {
	return s.store.ListFriendLinksAdmin()
}

func mcpToolGetFriendLink(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	f, err := s.store.GetFriendLink(id)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, errors.New("友链不存在")
	}
	return f, nil
}

func applyFriendLinkArgs(f *store.FriendLink, args map[string]any) error {
	for key, target := range map[string]*string{
		"name": &f.Name, "description": &f.Description, "link": &f.Link,
		"logo": &f.Logo, "not_show_reason": &f.NotShowReason,
	} {
		v, ok, err := mcpGetString(args, key)
		if err != nil {
			return err
		}
		if ok {
			*target = v
		}
	}
	for key, target := range map[string]*bool{"is_active": &f.IsActive, "is_show": &f.IsShow} {
		v, ok, err := mcpGetBool(args, key)
		if err != nil {
			return err
		}
		if ok {
			*target = v
		}
	}
	return nil
}

func mcpToolCreateFriendLink(s *Server, args map[string]any) (any, error) {
	f := store.FriendLink{IsActive: true, IsShow: true}
	if err := applyFriendLinkArgs(&f, args); err != nil {
		return nil, err
	}
	if err := validateFriendLink(&f); err != nil {
		return nil, err
	}
	id, err := s.store.SaveFriendLink(&f, 0)
	if err != nil {
		return nil, err
	}
	saved, err := s.store.GetFriendLink(id)
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func mcpToolUpdateFriendLink(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	f, err := s.store.GetFriendLink(id)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, errors.New("友链不存在")
	}
	if err := applyFriendLinkArgs(f, args); err != nil {
		return nil, err
	}
	if err := validateFriendLink(f); err != nil {
		return nil, err
	}
	if _, err := s.store.SaveFriendLink(f, id); err != nil {
		return nil, err
	}
	saved, err := s.store.GetFriendLink(id)
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func mcpToolDeleteFriendLink(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	if f, err := s.store.GetFriendLink(id); err != nil {
		return nil, err
	} else if f == nil {
		return nil, errors.New("友链不存在")
	}
	if err := s.store.DeleteFriendLink(id); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

// ---------- menu link tools ----------

func mcpToolListMenuLinks(s *Server, _ map[string]any) (any, error) {
	return s.store.ListMenuLinks(false)
}

func mcpToolGetMenuLink(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	m, err := s.store.GetMenuLink(id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.New("外链不存在")
	}
	return m, nil
}

func applyMenuLinkArgs(m *store.MenuLink, args map[string]any) error {
	for key, target := range map[string]*string{
		"name": &m.Name, "icon": &m.Icon, "link": &m.Link, "title": &m.Title,
	} {
		v, ok, err := mcpGetString(args, key)
		if err != nil {
			return err
		}
		if ok {
			*target = v
		}
	}
	if v, ok, err := mcpGetBool(args, "active"); err != nil {
		return err
	} else if ok {
		m.Active = v
	}
	if v, ok, err := mcpGetInt(args, "sort_order"); err != nil {
		return err
	} else if ok {
		m.SortOrder = v
	}
	return nil
}

func mcpToolCreateMenuLink(s *Server, args map[string]any) (any, error) {
	m := store.MenuLink{Icon: "link", Active: true, SortOrder: 99}
	if err := applyMenuLinkArgs(&m, args); err != nil {
		return nil, err
	}
	if strings.TrimSpace(m.Name) == "" || strings.TrimSpace(m.Link) == "" {
		return nil, errors.New("名称和链接不能为空")
	}
	id, err := s.store.SaveMenuLink(&m, 0)
	if err != nil {
		return nil, err
	}
	saved, err := s.store.GetMenuLink(id)
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func mcpToolUpdateMenuLink(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	m, err := s.store.GetMenuLink(id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.New("外链不存在")
	}
	if err := applyMenuLinkArgs(m, args); err != nil {
		return nil, err
	}
	if strings.TrimSpace(m.Name) == "" || strings.TrimSpace(m.Link) == "" {
		return nil, errors.New("名称和链接不能为空")
	}
	if _, err := s.store.SaveMenuLink(m, id); err != nil {
		return nil, err
	}
	saved, err := s.store.GetMenuLink(id)
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func mcpToolDeleteMenuLink(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	if m, err := s.store.GetMenuLink(id); err != nil {
		return nil, err
	} else if m == nil {
		return nil, errors.New("外链不存在")
	}
	if err := s.store.DeleteMenuLink(id); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

// ---------- navigation tools ----------

func mcpToolListNavCategories(s *Server, _ map[string]any) (any, error) {
	return s.store.ListNavCategories(false)
}

func mcpToolGetNavCategory(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	c, err := s.store.GetNavCategory(id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, errors.New("导航分类不存在")
	}
	return c, nil
}

func applyNavCategoryArgs(c *store.NavCategory, args map[string]any) error {
	for key, target := range map[string]*string{
		"name": &c.Name, "color": &c.Color, "description": &c.Description,
	} {
		v, ok, err := mcpGetString(args, key)
		if err != nil {
			return err
		}
		if ok {
			*target = v
		}
	}
	if v, ok, err := mcpGetBool(args, "is_show"); err != nil {
		return err
	} else if ok {
		c.IsShow = v
	}
	if v, ok, err := mcpGetInt(args, "sort_order"); err != nil {
		return err
	} else if ok {
		c.SortOrder = v
	}
	return nil
}

func mcpToolCreateNavCategory(s *Server, args map[string]any) (any, error) {
	c := store.NavCategory{Color: "#38bdf8", IsShow: true, SortOrder: 99}
	if err := applyNavCategoryArgs(&c, args); err != nil {
		return nil, err
	}
	if err := normalizeNavCategory(&c); err != nil {
		return nil, err
	}
	id, err := s.store.SaveNavCategory(&c, 0)
	if err != nil {
		return nil, err
	}
	return s.store.GetNavCategory(id)
}

func mcpToolUpdateNavCategory(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	c, err := s.store.GetNavCategory(id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, errors.New("导航分类不存在")
	}
	if err := applyNavCategoryArgs(c, args); err != nil {
		return nil, err
	}
	if err := normalizeNavCategory(c); err != nil {
		return nil, err
	}
	if _, err := s.store.SaveNavCategory(c, id); err != nil {
		return nil, err
	}
	return s.store.GetNavCategory(id)
}

func mcpToolDeleteNavCategory(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	if c, err := s.store.GetNavCategory(id); err != nil {
		return nil, err
	} else if c == nil {
		return nil, errors.New("导航分类不存在")
	}
	if err := s.store.DeleteNavCategory(id); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

func mcpToolListNavLinks(s *Server, args map[string]any) (any, error) {
	categoryID, err := mcpInt64Or(args, "category_id", 0)
	if err != nil {
		return nil, err
	}
	return s.store.ListNavLinks(false, categoryID)
}

func mcpToolGetNavLink(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	l, err := s.store.GetNavLink(id)
	if err != nil {
		return nil, err
	}
	if l == nil {
		return nil, errors.New("导航站点不存在")
	}
	return l, nil
}

func applyNavLinkArgs(l *store.NavLink, args map[string]any) error {
	for key, target := range map[string]*string{
		"name": &l.Name, "url": &l.URL, "icon": &l.Icon, "description": &l.Description,
	} {
		v, ok, err := mcpGetString(args, key)
		if err != nil {
			return err
		}
		if ok {
			*target = v
		}
	}
	if v, ok, err := mcpGetInt64(args, "category_id"); err != nil {
		return err
	} else if ok {
		l.CategoryID = v
	}
	if v, ok, err := mcpGetBool(args, "is_pinned"); err != nil {
		return err
	} else if ok {
		l.IsPinned = v
	}
	if v, ok, err := mcpGetBool(args, "is_show"); err != nil {
		return err
	} else if ok {
		l.IsShow = v
	}
	if v, ok, err := mcpGetInt(args, "sort_order"); err != nil {
		return err
	} else if ok {
		l.SortOrder = v
	}
	return nil
}

func mcpToolCreateNavLink(s *Server, args map[string]any) (any, error) {
	l := store.NavLink{IsShow: true, SortOrder: 99}
	if err := applyNavLinkArgs(&l, args); err != nil {
		return nil, err
	}
	if err := normalizeNavLink(&l); err != nil {
		return nil, err
	}
	id, err := s.store.SaveNavLink(&l, 0)
	if err != nil {
		return nil, err
	}
	return s.store.GetNavLink(id)
}

func mcpToolUpdateNavLink(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	l, err := s.store.GetNavLink(id)
	if err != nil {
		return nil, err
	}
	if l == nil {
		return nil, errors.New("导航站点不存在")
	}
	if err := applyNavLinkArgs(l, args); err != nil {
		return nil, err
	}
	if err := normalizeNavLink(l); err != nil {
		return nil, err
	}
	if _, err := s.store.SaveNavLink(l, id); err != nil {
		return nil, err
	}
	return s.store.GetNavLink(id)
}

func mcpToolDeleteNavLink(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	if l, err := s.store.GetNavLink(id); err != nil {
		return nil, err
	} else if l == nil {
		return nil, errors.New("导航站点不存在")
	}
	if err := s.store.DeleteNavLink(id); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

// ---------- about / site config tools ----------

func mcpToolGetAbout(s *Server, _ map[string]any) (any, error) {
	body, updated, err := s.store.AboutBlog()
	if err != nil {
		return nil, err
	}
	return map[string]any{"body": body, "updated_at": updated}, nil
}

func mcpToolUpdateAbout(s *Server, args map[string]any) (any, error) {
	body, ok, err := mcpGetString(args, "body")
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("参数 body 必填")
	}
	if err := s.store.SaveAboutBlog(body); err != nil {
		return nil, err
	}
	return mcpToolGetAbout(s, nil)
}

func mcpSiteConfigKeys() []string {
	return []string{
		"site_logo_name", "site_base_title", "site_end_title", "site_description", "site_keywords",
		"site_create_date", "site_github", "site_icp_number", "site_http_type", "site_article_guidelines",
	}
}

func mcpToolGetArticleGuidelines(s *Server, _ map[string]any) (any, error) {
	return s.articleGuidelinesInfo(), nil
}

func mcpToolGetSiteConfig(s *Server, _ map[string]any) (any, error) {
	return s.siteConfig(), nil
}

func mcpToolUpdateSiteConfig(s *Server, args map[string]any) (any, error) {
	stored, err := s.store.SiteConfig()
	if err != nil {
		return nil, err
	}
	for _, removed := range []string{"site_cnzz_protocol", "site_la51_protocol", "site_verification"} {
		delete(stored, removed)
	}
	for _, key := range mcpSiteConfigKeys() {
		v, ok, err := mcpGetString(args, key)
		if err != nil {
			return nil, err
		}
		if ok {
			stored[key] = v
		}
	}
	if v, ok, err := mcpGetBool(args, "site_nav_enabled"); err != nil {
		return nil, err
	} else if ok {
		stored["site_nav_enabled"] = v
	}
	if v, ok, err := mcpGetBool(args, "site_evolution_enabled"); err != nil {
		return nil, err
	} else if ok {
		stored["site_evolution_enabled"] = v
	}
	if raw, ok := args["audit_log_retention_days"]; ok {
		days, err := parseAuditRetentionDays(raw)
		if err != nil {
			return nil, newMCPToolError("invalid_arguments", err.Error(), "audit_log_retention_days 必须为 0-3650 的整数，默认 90，0 表示关闭自动清理")
		}
		stored["audit_log_retention_days"] = days
	}
	if err := s.store.SaveSiteConfig(stored); err != nil {
		return nil, err
	}
	return s.siteConfig(), nil
}

// ---------- system tools ----------

func mcpToolGetDashboard(s *Server, _ map[string]any) (any, error) {
	return s.store.DashboardCounts()
}

func mcpToolGetStatsOverview(s *Server, args map[string]any) (any, error) {
	days, err := mcpIntOr(args, "days", 14)
	if err != nil {
		return nil, err
	}
	if days < 1 {
		days = 14
	}
	if days > 90 {
		days = 90
	}
	return s.store.StatsOverview(days)
}

func mcpToolMarkdownPreview(s *Server, args map[string]any) (any, error) {
	body, ok, err := mcpGetString(args, "body")
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("参数 body 必填")
	}
	return markdown.Render(body), nil
}

func mcpToolChangePassword(s *Server, args map[string]any) (any, error) {
	current, ok, err := mcpGetString(args, "current_password")
	if err != nil {
		return nil, err
	}
	if !ok || strings.TrimSpace(current) == "" {
		return nil, errors.New("参数 current_password 必填")
	}
	next, ok, err := mcpGetString(args, "new_password")
	if err != nil {
		return nil, err
	}
	if !ok || strings.TrimSpace(next) == "" {
		return nil, errors.New("参数 new_password 必填")
	}
	u, err := s.store.GetUserByUsername(s.cfg.AdminUser)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, errors.New("管理员账号不存在")
	}
	if err := s.changeAdminPassword(u.ID, current, next); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true}, nil
}

func mcpToolUploadImage(s *Server, args map[string]any) (any, error) {
	filename, ok, err := mcpGetString(args, "filename")
	if err != nil {
		return nil, err
	}
	if !ok || strings.TrimSpace(filename) == "" {
		return nil, errors.New("参数 filename 必填")
	}
	encoded, ok, err := mcpGetString(args, "content_base64")
	if err != nil {
		return nil, err
	}
	if !ok || strings.TrimSpace(encoded) == "" {
		return nil, errors.New("参数 content_base64 必填")
	}
	alt, err := mcpStringOr(args, "alt", "")
	if err != nil {
		return nil, err
	}
	encoded = strings.TrimSpace(encoded)
	if idx := strings.Index(encoded, ","); strings.HasPrefix(encoded, "data:") && idx >= 0 {
		encoded = strings.TrimSpace(encoded[idx+1:])
	}
	encoded = strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\n', '\r', '\t':
			return -1
		}
		return r
	}, encoded)
	maxEncodedLen := base64.StdEncoding.EncodedLen(maxUploadBytes)
	if len(encoded) > maxEncodedLen {
		return nil, fmt.Errorf("content_base64 内容过长（%d 字符）：原始图片最大 20MB，Base64 编码后最多 %d 字符，请先压缩图片或确认未重复拼接", len(encoded), maxEncodedLen)
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, errors.New("content_base64 不是有效的 Base64 编码：请确认内容完整未被截断、仅包含合法 Base64 字符且无多余空白；图片原始文件最大 20MB（Base64 约 27MB）")
	}
	if len(data) > maxUploadBytes {
		return nil, errors.New("上传文件过大（原始图片最大 20MB，Base64 编码约 27MB）")
	}
	return s.uploadImage(context.Background(), filename, data, alt)
}

func mcpToolListEvolutionWorks(s *Server, _ map[string]any) (any, error) {
	items, err := s.store.ListEvolutionWorks()
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": items, "total": len(items)}, nil
}

func mcpToolGetEvolutionWork(s *Server, args map[string]any) (any, error) {
	slug, ok, err := mcpGetString(args, "slug")
	if err != nil {
		return nil, err
	}
	if !ok || strings.TrimSpace(slug) == "" {
		return nil, errors.New("参数 slug 必填")
	}
	w, err := s.store.GetEvolutionWorkBySlug(slug)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, errors.New("作品不存在")
	}
	return w, nil
}

func applyEvolutionWorkArgs(w *store.EvolutionWork, args map[string]any) error {
	for key, target := range map[string]*string{
		"slug": &w.Slug, "title": &w.Title, "work_date": &w.WorkDate, "platform": &w.Platform, "model": &w.Model,
		"description": &w.Description, "event_title": &w.EventTitle, "event_date": &w.EventDate,
		"cover_image": &w.CoverImage, "artifact_filename": &w.ArtifactFilename, "artifact_html": &w.ArtifactHTML,
	} {
		v, ok, err := mcpGetString(args, key)
		if err != nil {
			return err
		}
		if ok {
			*target = v
		}
	}
	return nil
}

func mcpToolCreateEvolutionWork(s *Server, args map[string]any) (any, error) {
	w := &store.EvolutionWork{ArtifactFilename: "work.html"}
	if err := applyEvolutionWorkArgs(w, args); err != nil {
		return nil, err
	}
	id, err := s.store.CreateEvolutionWork(w)
	if err != nil {
		return nil, err
	}
	saved, err := s.store.GetEvolutionWork(id)
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func mcpToolUpdateEvolutionWork(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	existing, err := s.store.GetEvolutionWork(id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("作品不存在")
	}
	filename, html, err := s.store.GetEvolutionWorkArtifact(id)
	if err != nil {
		return nil, err
	}
	existing.ArtifactFilename = filename
	existing.ArtifactHTML = html
	if err := applyEvolutionWorkArgs(existing, args); err != nil {
		return nil, err
	}
	if strings.TrimSpace(existing.ArtifactHTML) == "" {
		existing.ArtifactHTML = html
	}
	if err := s.store.UpdateEvolutionWork(existing, id); err != nil {
		return nil, err
	}
	saved, err := s.store.GetEvolutionWork(id)
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func mcpToolDeleteEvolutionWork(s *Server, args map[string]any) (any, error) {
	id, err := mcpRequiredID(args)
	if err != nil {
		return nil, err
	}
	deleted, err := s.store.DeleteEvolutionWork(id)
	if err != nil {
		return nil, err
	}
	if !deleted {
		return nil, errors.New("作品不存在")
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

// ---------- MCP HTTP handler ----------

type mcpRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type mcpRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func mcpRPCErrorResponse(id json.RawMessage, code int, message string) map[string]any {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	return map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"error":   mcpRPCError{Code: code, Message: message},
	}
}

func mcpRPCResultResponse(id json.RawMessage, result any) map[string]any {
	return map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"result":  result,
	}
}

func (s *Server) handleMCPGet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Allow", "POST")
	writeJSON(w, http.StatusMethodNotAllowed, map[string]any{
		"error": "izone MCP 服务仅支持 POST JSON-RPC 2.0 请求，不提供 SSE 长连接",
	})
}

func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	principal := s.authenticateRequest(r)
	if principal == nil {
		writeJSON(w, http.StatusUnauthorized, mcpRPCErrorResponse(nil, -32001, "未授权：请使用 Authorization: Bearer <访问令牌>（在管理后台「访问令牌」页面创建，支持过期时间、轮换/吊销与只读/管理角色）"))
		return
	}
	const maxMCPBodyBytes = 32 << 20
	body, err := io.ReadAll(io.LimitReader(r.Body, maxMCPBodyBytes+1))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, mcpRPCErrorResponse(nil, -32700, "读取请求失败"))
		return
	}
	if len(body) > maxMCPBodyBytes {
		writeJSON(w, http.StatusRequestEntityTooLarge, mcpRPCErrorResponse(nil, -32600, "请求体过大（最大 32MB）"))
		return
	}
	var req mcpRPCRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, mcpRPCErrorResponse(nil, -32700, "JSON 解析失败："+err.Error()))
		return
	}
	if req.JSONRPC != "" && req.JSONRPC != "2.0" {
		writeJSON(w, http.StatusOK, mcpRPCErrorResponse(req.ID, -32600, "仅支持 JSON-RPC 2.0"))
		return
	}
	if strings.TrimSpace(req.Method) == "" {
		writeJSON(w, http.StatusOK, mcpRPCErrorResponse(req.ID, -32600, "缺少 method 字段"))
		return
	}
	// JSON-RPC notifications (no id) must not receive a response body.
	if len(req.ID) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if strings.HasPrefix(req.Method, "notifications/") {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	switch req.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if len(req.Params) > 0 {
			_ = json.Unmarshal(req.Params, &params)
		}
		version := mcpLatestProtocolVersion
		for _, supported := range mcpSupportedProtocolVersions {
			if params.ProtocolVersion == supported {
				version = supported
				break
			}
		}
		result := map[string]any{
			"protocolVersion": version,
			"capabilities": map[string]any{
				"tools": map[string]any{"listChanged": false},
			},
			"serverInfo": map[string]any{
				"name":    mcpServerName,
				"title":   "izone 个人博客管理 MCP 服务",
				"version": mcpServerVersion,
			},
			"instructions": mcpInstructions,
		}
		writeJSON(w, http.StatusOK, mcpRPCResultResponse(req.ID, result))
	case "ping":
		writeJSON(w, http.StatusOK, mcpRPCResultResponse(req.ID, map[string]any{}))
	case "tools/list":
		tools := make([]map[string]any, 0, len(mcpTools))
		for _, tool := range mcpTools {
			if !mcpToolAllowed(principal, tool) {
				continue
			}
			item := map[string]any{
				"name":        tool.Name,
				"title":       tool.Title,
				"description": tool.Description,
				"inputSchema": tool.InputSchema,
				"annotations": mcpToolAnnotations(tool),
			}
			tools = append(tools, item)
		}
		writeJSON(w, http.StatusOK, mcpRPCResultResponse(req.ID, map[string]any{"tools": tools}))
	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if len(req.Params) > 0 {
			if err := json.Unmarshal(req.Params, &params); err != nil {
				writeJSON(w, http.StatusOK, mcpRPCErrorResponse(req.ID, -32602, "tools/call 参数无效"))
				return
			}
		}
		tool, ok := mcpToolIndex[params.Name]
		if !ok {
			writeJSON(w, http.StatusOK, mcpRPCErrorResponse(req.ID, -32602, "未知工具："+params.Name))
			return
		}
		if !mcpToolAllowed(principal, tool) {
			writeJSON(w, http.StatusOK, mcpRPCErrorResponse(req.ID, -32003, "权限不足：当前访问令牌无权调用工具 "+params.Name))
			return
		}
		if params.Arguments == nil {
			params.Arguments = map[string]any{}
		}
		call := callContextFromRequest(principal, r)
		auditPreName := s.mcpAuditPreLabel(tool, params.Arguments)
		var result any
		var err error
		if tool.RunWithContext != nil {
			result, err = tool.RunWithContext(s, params.Arguments, call)
		} else if tool.Run != nil {
			result, err = tool.Run(s, params.Arguments)
		} else {
			err = errors.New("工具未实现")
		}
		if err != nil {
			structured := buildMCPToolError(tool, err)
			text := structured.Message
			if structured.Hint != "" {
				text += "\n提示：" + structured.Hint
			}
			writeJSON(w, http.StatusOK, mcpRPCResultResponse(req.ID, map[string]any{
				"content":           []map[string]any{{"type": "text", "text": text}},
				"isError":           true,
				"structuredContent": map[string]any{"error": structured},
			}))
			return
		}
		payload, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			writeJSON(w, http.StatusOK, mcpRPCResultResponse(req.ID, map[string]any{
				"content": []map[string]any{{"type": "text", "text": "结果序列化失败：" + err.Error()}},
				"isError": true,
				"structuredContent": map[string]any{"error": map[string]any{
					"code": "runtime_error", "message": "结果序列化失败",
				}},
			}))
			return
		}
		response := map[string]any{
			"content": []map[string]any{{"type": "text", "text": string(payload)}},
			"isError": false,
		}
		var structured any
		if json.Unmarshal(payload, &structured) == nil {
			if obj, ok := structured.(map[string]any); ok {
				response["structuredContent"] = obj
				s.recordMCPToolAudit(tool, obj, call, auditPreName)
			}
		}
		writeJSON(w, http.StatusOK, mcpRPCResultResponse(req.ID, response))
	default:
		writeJSON(w, http.StatusOK, mcpRPCErrorResponse(req.ID, -32601, "不支持的方法："+req.Method))
	}
}
