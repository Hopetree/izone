# 架构设计文档（TDD）

> **项目名称**：izone（TendCode 个人博客）
> **版本**：Go + SQLite 重构版（v3.6.0-beta.3）
> **最后更新**：2026-12-24

---

## 1. 技术栈

| 层 | 选型 | 说明 |
|----|------|------|
| 运行时 | Go 1.27.5 | 单进程，`CGO_ENABLED=0` 可静态编译 |
| HTTP | Gin | 路由、中间件；业务 handler 复用 `http.HandlerFunc` 适配层 |
| 数据库 | `modernc.org/sqlite` | 纯 Go SQLite，WAL、busy_timeout=5000、foreign_keys=ON、synchronous=NORMAL |
| 全文搜索 | SQLite FTS5 trigram | `articles_fts` 外部内容表 + 触发器同步 |
| Markdown | goldmark + Chroma | GFM、Footnote、DefinitionList、Linkify、自定义提示块/代码组/icon/TOC/Mermaid |
| 公共前台 | Vue 3.5 + Vite 5 + Vue Router 4 | History 模式 SPA；`@ant-design/icons-vue` 统一图标；`web/dist` 内嵌 Go |
| 管理后台 | React 18 + Vite 5 + Ant Design 5 + ProComponents | 独立工程 `admin/`，`base=/admin/`，路由懒加载 + 手动拆包；`admin/dist` 内嵌 Go |
| 鉴权 | 管理员密码 bcrypt + HMAC-SHA256 Cookie | Cookie `izone_admin` HttpOnly / SameSite=Lax / HTTPS 自动 Secure，30 天有效 |
| MCP | HTTP JSON-RPC 2.0 | `POST /mcp`，仅使用 `Authorization: Bearer <访问令牌>` 鉴权（管理后台页面会话 Cookie 仅内部使用） |
| 部署 | 多阶段 Docker / Docker Compose / 单二进制 | 前端构建 → Go 编译 → Alpine 运行镜像；根目录 `docker-compose.yml` 为可直接使用的官方编排，默认拉取 Docker Hub 镜像 `hopetree/izone:latest`，采用 `.env` 可选配置、`izone-data` / `izone-media` 命名卷持久化并带健康检查 |

---

## 2. 目录结构

```
main.go                         # 入口：embed web/dist + admin/dist，优雅关闭并刷新统计队列
internal/
  config/                       # 环境变量与 .env 读取
  database/                     # SQLite 打开、PRAGMA、内嵌 SQL 迁移
    migrations/                 # 001_init.sql ... 019_article_prompts_and_audit.sql
  markdown/                     # goldmark + Chroma 渲染；icons_data.go 内联图标路径
  store/                        # 数据模型与查询（articles/taxonomy/misc/stats/store）
  server/                       # Gin 路由、公开/管理 API、SEO、MCP、文档、统计队列、上传与图床
web/                            # Vue 3 公共前台 SPA
  public/static/                # 必要静态资源（Mermaid、站点 Favicon、模型进化史种子封面）
  src/components/               # Navbar、Sidebar、AppIcon、列表/分页等
  src/views/                    # 页面（首页/文章/专题/归档/便签/友链/关于/搜索/模型进化史）
  src/styles/public.css         # CSS 变量设计系统（明暗主题 + 响应式）
admin/                          # React + Ant Design Pro 独立管理后台（base /admin/）
  src/layout/AdminLayout.jsx    # ProLayout 侧边栏、三态主题、用户卡片底部
  src/pages/                    # 总览、文章、CRUD、模型进化史、写作提示词、问题反馈、审计日志、站点设置、图床配置、接口文档、MCP 对接
  src/crudConfigs.js            # 通用资源管理配置
tools/import_legacy_mysql.py    # 旧 MySQL → SQLite 数据导入脚本
docs/design/                    # PRD / TDD / ERD / API 文档 / 重构记录
Dockerfile                      # 多阶段构建
docker-compose.yml            # 官方 Docker Compose 部署文件（可直接 docker compose up -d）
VERSION                         # 版本号唯一来源（与后台显示和 git tag 一致）
.github/workflows/ci.yml        # 版本校验 + 前端构建 + Go 测试 + 二进制构建
docs/design/                    # PRD / TDD / ERD / API 文档 / 重构记录 / 版本与发布规范
```

---

## 3. 请求流程与托管

1. `main.go` 启动时打开 SQLite（自动执行未应用迁移）、确保管理员账号存在、加载内嵌 `web/dist` 与 `admin/dist`。
2. Gin 路由分为：
   - `/api/v1/*`：公开 API、管理 API、文档元数据 API；
   - `/mcp`：MCP JSON-RPC 端点（GET 返回 405，仅支持 POST）；
   - `/feed/`、`/sitemap.xml`、`/robots.txt`、`/favicon.ico`、`/evolution/:slug/`；
   - `/media/*`、`/cdn/*` 静态媒体目录；
   - 其余 GET/HEAD 请求走 SPA fallback：`/admin` 前缀返回后台 `index.html` 与 `/admin/assets/*`；其他路径匹配公开路由并向 `index.html` 注入服务端 SEO 头部（`title`、description、keywords、robots、canonical、Open Graph/Twitter 卡片与 JSON-LD 结构化数据），文章/分类/标签/专题及未知路径不存在时返回真实 HTTP 404 状态并保留 SPA 404 页面；对已知爬虫/社交/AI UA 额外由 Go 直出完整正文与内链 HTML（普通浏览器仍收到原 Vue SPA，响应带 `Vary: User-Agent`）；`/static/*`、`/assets/*` 仍直接提供静态资源。
3. 优雅关闭：收到 `SIGINT/SIGTERM` 后等待 HTTP 服务排空（5 秒超时），再关闭统计 worker 刷新队列、关闭数据库。

### 前端构建与资源优化

- 公共前台：路由全部按页面懒加载；Vue、图标库、应用代码拆分为独立 chunk；`AppIcon` 只引入实际使用的 Ant Design 图标；无用图片资源与遗留 `styles/app.css` 已清理，代码高亮配色内联进 `public.css` 以减少独立请求；移动端提供底部标签栏与安全区适配。
- 管理后台：页面组件使用 `React.lazy` + `Suspense`；不再用 `manualChunks` 把全部 Ant Design 模块塞进入口预加载的 vendor 包，改为交给 Vite/Rollup 按路由与依赖图自动拆分，入口只加载当前路由所需代码（登录入口初始 JS 由约 547KB gzip 降至约 156KB gzip）；接入文档页按路由懒加载，能力清单在手机端切换为卡片列表。

---

## 4. Markdown 渲染管线

1. 数据库保存原始 Markdown（`articles.body` / `notes.content` / `about_blog.body`）。
2. `internal/markdown.Render` 处理：
   - 预处理 `::: primary [title]` 提示块 → `alert alert-*`；
   - `:::: code-group` + `::: code-item 文件名` → 可切换代码标签结构；
   - `icon:name` 与提示块图标 → 生成内联 `<svg>`（路径来自 Ant Design icon 数据，`internal/markdown/icons_data.go`），不依赖外部字体文件；
   - goldmark 渲染 GFM 表格并包裹横向滚动容器；Mermaid 围栏输出 `<pre class="mermaid">`；自动生成标题 ID 与 TOC。
3. 代码块使用 Chroma class 输出，配色已内联在 `public.css`（沿用原 monokai 配色，无需额外 CSS 请求）；前台 `articleEnhance.js` 为代码块添加语言标签、复制按钮、代码组切换、Mermaid 按需加载与图片灯箱。
4. 文章详情渲染结果按 `articleID|updatedAt` 缓存在进程内 `mdCache`（上限 1000 条，与访问去重锁分离）。

---

## 5. 数据访问与搜索

- `store` 层封装所有 SQL；写操作使用事务（`withTx`）保证一致性。
- 公开文章列表 `ListArticles` 支持分类、标签、专题、主题过滤、`exclude_ids` 排除与时间/置顶/阅读量排序；`article_tags` 关联查询通过 `attachTags` 批量补充标签。首页 Hero 由 `HeroArticles` 选取：置顶优先 → 昨日阅读榜（`article_daily_views`）→ 当前排序补位，最多 3 篇，并通过 `exclude_ids` 与下方列表互斥。
- 搜索：`SearchArticles` 对每个词长度均 ≥3 时使用 FTS5 trigram `MATCH` 召回，再用 `LIKE` 保证子串精度；短词退化为 `LIKE`；不依赖 Python 分词。
- 热门文章：基于 `article_daily_views` 昨日数据查询。

---

## 6. 访问统计设计

### 6.1 采集

- 文章阅读：文章详情接口 `/api/v1/articles/{slug}?track=1` 服务端统计；管理员登录态与疑似爬虫 UA 不计。
- 非文章页面：前台 `router.afterEach` 对非文章路由 `POST /api/v1/stats/pageview`，上报归一化页面键（`home`、`archive`、`notes`、`evolution`、`subject`、`category`、`tag` 等）。
- 访客标识：首次访问生成 32 位十六进制 `izone_visitor` HttpOnly Cookie（1 年，HTTPS 自动 Secure）。
- 去重：按「文章 ID / 页面键 + 访客」在进程内 30 分钟去重（`viewSeen`，超过 5 万条时惰性清理过期项），避免刷新重复计数。
- 防作弊/降噪：管理员账号不计入；UA 黑名单过滤常见爬虫、脚本客户端与无头浏览器。

### 6.2 异步批量写入

- 请求线程只做参数校验、去重与事件入队：`analyticsRecorder` 使用容量 8192 的内存 channel，**不执行任何 SQLite 写入**。
- 后台单 worker 每 500ms 或累计 128 条事件触发一次 flush（关闭时对尾批最多重试 3 次），将批次按维度聚合后**单事务**写入；写入前先校验本批文章 ID 仍存在，已删除文章的陈旧事件会被跳过，避免外键失败拖垮整批统计：
  - `articles.views`（按文章聚合累加）；
  - `article_daily_views(date, article_id, views)`；
  - `page_daily_views(date, page, views)`；
  - `visit_hourly(date, hour, views)`；
  - `daily_visitors(date, visitor_id)`（`INSERT OR IGNORE` 实现日 UV 去重）。
- 极端队列满时回退为同步单事件写入以保证不丢数据；worker 写入失败会保留批次并在下一次 tick 重试；优雅关闭时刷完队列再退出。
- 统计日期与小时统一使用 `Asia/Shanghai` 时区。

### 6.3 查询口径

- 今日/昨日 PV = 文章阅读数 + 非文章页面浏览数；UV = 当日 `daily_visitors` 去重数。
- 区间 PV / 文章阅读 / 页面浏览为区间内每日求和；**区间 UV 为区间内 `COUNT(DISTINCT visitor_id)`**（不是每日 UV 简单相加）；所有区间统计查询均带 `date <= 今日` 上界，避免异常未来日期污染查询结果。
- 累计访客为全库 `daily_visitors` 去重访客数；累计文章阅读来自 `SUM(articles.views)`。
- 两周访问对比（`week_compare`）：以 `Asia/Shanghai` 当前日期所在周的周一为一周开始，输出本周周一至周日与上周同星期日的 7 天明细（每日 PV、UV）及两周合计 PV / 去重 UV；即使 `days=7` 也会额外加载上周数据，未来日期按无数据显示为 0。

---

## 7. 认证、MCP 与文档

### 7.1 管理后台认证与访问令牌

- 管理员后台页面登录校验 bcrypt 密码，签发 `base64(payload).HMAC-SHA256(payload)` Cookie（`izone_admin`），payload 包含管理员 ID 与过期时间戳；HTTPS 站点 Cookie 自动启用 `Secure`。该 Cookie 仅作为管理后台页面内部会话，让后台 SPA 能直接调用管理 API；对外 REST API / MCP 文档只介绍访问令牌认证，不再说明 Cookie 登录方式。
- 访问令牌保存在 `api_tokens` 表：仅存 SHA-256 哈希与展示前缀，支持设置过期时间（`expires_at` 可空表示永不过期）、吊销时间（`revoked_at`）与 `readonly`（只读）/ `admin`（管理）角色；明文 `izt_...` 仅在创建或轮换接口响应返回一次。轮换会原地替换哈希，旧令牌立即失效（名称、角色、过期时间不变；已吊销或已过期令牌不可轮换）；吊销记录 `revoked_at`，令牌立即失效但保留记录，可重复调用或随后删除。
- 认证入口 `authenticateRequest` 对后台内部会话 Cookie 或 `Authorization: Bearer <token>`（兼容 `X-API-Token`）鉴权，拒绝已过期/已吊销/已删除令牌，并按分钟节流更新 `last_used_at`。
- 权限规则：管理 API 中只读令牌仅允许 GET 只读请求（`POST /api/v1/admin/markdown/preview` 作为非变更操作特例放行），写入请求（含 `PUT /api/v1/admin/password` 修改密码）需要管理角色并返回 403；令牌管理接口 `/api/v1/admin/tokens` 及 `rotate`/`revoke` 与图床配置 `/api/v1/admin/image-host` 的 GET/PUT 均需要管理角色；后台会话 Cookie 等价于管理角色；已过期、已吊销或已删除令牌统一返回 401。

### 7.2 MCP 服务

- 端点：`POST /mcp`，HTTP JSON-RPC 2.0；无 SSE 长连接。支持 `initialize`（协议版本协商 2024-11-05 / 2025-03-26 / 2025-06-18）、`notifications/*`、`ping`、`tools/list`、`tools/call`。
- 鉴权：仅使用访问令牌 `Authorization: Bearer <token>`（兼容 `X-API-Token`）；访问令牌与管理 API 共用，支持只读/管理角色与过期时间。MCP 文档（`GET /api/v1/admin/docs/mcp` 与管理后台 MCP 对接页）只介绍访问令牌。
- 角色过滤：`tools/list` 按调用者角色过滤，只读令牌返回 34 个可用工具（28 个只读工具 + `get_overview` / `list_feedback` / `get_feedback` / 写入但向所有有效令牌开放的 `submit_feedback` / `list_article_prompts` / `get_article_prompt`），管理令牌返回全部 76 个工具；`tools/call` 对只读令牌调用未授权工具返回 JSON-RPC 错误 `-32003`。`mcpTool` 注册表额外包含 `AllowReadonly`（写入但放行只读令牌）、`Annotations`（readOnlyHint/destructiveHint/idempotentHint/openWorldHint）、`RunWithContext`（接入调用者、凭据、客户端、IP、平台版本快照），注册表继续作为工具定义、权限与文档唯一来源。
- 工具按资源维度覆盖 16 个分类：文章（5）、分类（5）、标签（5）、专题（5）、主题（5）、便签（5）、友链（5）、个人外链（5）、导航页面（10）、模型进化史（5）、关于页面（2）、站点配置（3）、图床（1，`upload_image`）、写作提示词（5，`list_article_prompts`/`get_article_prompt`/`create_article_prompt`/`update_article_prompt`/`delete_article_prompt`）、问题反馈（5）、系统与统计（5，`get_overview`/`get_dashboard`/`get_stats_overview`/`markdown_preview`/`change_password`），共 76 个（只读 33 / 写入 43；`submit_feedback` 写入权限但所有有效令牌可用，其余写入/删除需管理角色）；直接调用 `internal/store` / 服务逻辑，不经过内部 HTTP 自调用。
- 工具返回统一 MCP `content: [{type: "text", text: "<JSON>"}]` 与对象结果的 `structuredContent`；业务错误以 `isError: true` 返回，并在 `structuredContent.error` 提供稳定 `{code, message, hint}`（普通工具错误附带「先 `list_feedback` 查重再 `submit_feedback`」提示，反馈工具与权限错误不递归附加）；`upload_image` 按当前图床配置上传并返回 `{url, markdown, provider, path, filename}`。
- Agent 问题反馈：迁移 `018_agent_feedback.sql` 新增 `agent_feedback`（分类枚举、优先级、涉及工具、标题/详情/建议、状态、处理备注、提交人/角色/凭据/客户端/IP/平台版本快照、可选幂等键、时间）与通用 `audit_logs`（资源类型/ID、动作、可读摘要、操作者/凭据、时间）。`internal/store/feedback.go` 负责校验（Unicode 字符数上限、固定分类/优先级/状态枚举、敏感令牌/私钥拦截、幂等重放）、分页筛选与事务更新/删除/批量删除审计；MCP `list_feedback`/`get_feedback` 返回不含内部上下文的 Agent 安全视图（仅含 `is_mine`）；`submit_feedback` 所有有效令牌可用并记录请求上下文快照；管理后台 `/admin/feedback` 与 `GET/PUT/DELETE /api/v1/admin/feedback...`、`POST /api/v1/admin/feedback/batch-delete` 仅管理角色可用，支持筛选分页、完整上下文、状态/备注更新（省略字段保留原值）、单条删除与批量删除（服务端去重、单次≤100、逐条审计）。`initialize.instructions`、`get_overview` 与工具描述共同提供反馈发现、查重、分类/优先级定义与工具目录刷新提示；服务端无状态，`capabilities.tools.listChanged=false`。
- 管理后台 `/admin/tokens` 管理访问令牌（创建 / 轮换 / 吊销 / 删除，支持按角色、状态筛选），`/admin/password` 修改管理员登录密码（调用 `PUT /api/v1/admin/password`）；`/admin/api-docs` 与 `/admin/mcp-docs` 通过 `/api/v1/admin/docs/api`、`/api/v1/admin/docs/mcp` 获取元数据，使用统一 `CapabilityList` 按资源维度分类侧栏 + 表格（名称、分类、用途、权限、最低角色）展示能力清单（文章、分类、标签、专题、主题、便签、友链、个人外链、关于页面、站点配置等各自独立成类）；MCP 工具列表与文档同源生成，避免文档漂移。

### 7.3 文档分层与 OpenAPI

- 人读文档：管理后台 `/admin/api-docs` 与 `/admin/mcp-docs` 通过 `/api/v1/admin/docs/api`、`/api/v1/admin/docs/mcp` 获取分类与能力元数据，使用 `CapabilityList` 按资源分类展示能力表格（名称 / 分类 / 用途 / 权限 / 最低角色），用途列完整换行展示，不省略。
- 人读文档元数据：`docs.go` 当前提供 113 个端点 / 20 个分类与 76 个 MCP 工具 / 16 个分类；`auth` 与 `auth_methods` 仅描述访问令牌 `Authorization: Bearer <访问令牌>`，不包含管理员 Cookie 登录接口或 Cookie 认证说明。
- Agent 文档：`internal/server/openapi.go` 基于 `docs.go` 的同一份端点清单生成 `GET /openapi.json`（OpenAPI 3.0.3，同时提供 `/api/v1/openapi.json`），包含全部 113 个操作（71 个路径）的路径、查询/路径参数、`requestBody`、响应状态与结构、`security`（管理接口仅 `BearerToken`）、`x-permission`、`x-min-role` 以及 `components.schemas` 字段说明（共 95 个 Schema）；MCP 侧通过 `tools/list` 返回含输入 Schema 与字段说明的工具清单，`tools/call` 按角色校验。
- 站点文章写作规范：`site_config.config_data` 的 `site_article_guidelines` 字段（`internal/server/article_guidelines_default.md` 通过 `//go:embed` 代码内置默认 Agent Prompt，读取时与数据库覆盖值合并，保存后以数据库为准，无需数据库迁移）；`GET /api/v1/site/article-guidelines` 与 MCP `get_article_guidelines` 返回 `{ site_article_guidelines, purpose, precedence }`，创建/更新文章 REST 与 MCP 工具说明均提示先读取该规范，明确其仅为参考建议、用户明确要求优先。
- 导航页面：`internal/store/navigation.go` 管理 `nav_categories` 与 `nav_links` 表（迁移 017），`GET /api/v1/navigation` 仅返回启用分类与启用站点并跳过空分类，`/api/v1/admin/nav-categories` 与 `/api/v1/admin/nav-links` 提供后台 CRUD；站点 URL 强制 http(s)、分类删除在仍有站点时拒绝、分类颜色校验 `#RRGGBB`。管理后台 `/admin/nav` 默认展示模式，按与 `GET /api/v1/navigation` 相同的规则（仅启用分类与启用站点、跳过空分类，并按分类/站点排序）在前端渲染与 `/nav/` 一致的 Launchpad 页面与搜索/筛选交互；可切换管理模式进行分类/站点 CRUD、排序与显隐维护。前台导航开关由 `siteConfig` 默认值 `site_nav_enabled: true` 控制，`PUT /api/v1/admin/site-config` 支持只传需要修改的字段并与已保存配置合并（保留其他字段）；关闭时隐藏 Navbar 的「导航」链接且 `/nav/` 路由显示「当前页面未开放」提示页，但不影响 `GET /api/v1/navigation` 与后台管理；MCP `update_site_config` 同样支持布尔字段 `site_nav_enabled`。
- 新增或修改接口时需同步维护 `openAPIOperationDetails` / `oaSchemas()` 和文档元数据，`internal/server/openapi_test.go` 会校验操作数量、仅 BearerToken 安全方案、200 响应说明、请求/响应 Schema 与 `$ref` 可解析。
- 写作提示词：迁移 `019_article_prompts_and_audit.sql` 新增 `article_prompts`（名称、唯一 slug、描述、完整自包含正文 content、启用状态、排序、时间）；不绑定分类、不做模板变量渲染与版本历史。MCP `article_prompts` 分类 5 个工具：`list_article_prompts`（分页摘要，不含正文；关键词/启用状态筛选）、`get_article_prompt`（按 `id` 或 `slug` 且仅传一个，返回完整内容，供创作 Agent 按用户指定 slug 精确读取）、`create_article_prompt` / `update_article_prompt` / `delete_article_prompt`（仅管理角色；更新省略字段保持原值；新增变更写审计且摘要不记录提示词正文/不记录未变更字段）。后台新增 `/admin/article-prompts` 管理页与 `/api/v1/admin/article-prompts` CRUD（GET 允许只读令牌，写入需管理角色）。
- 审计日志：后台新增 `/admin/audit-logs` 页面与 `GET /api/v1/admin/audit-logs`（资源类型/动作/关键词/时间范围筛选、服务端分页，仅管理角色）、`POST /api/v1/admin/audit-logs/cleanup`（`keep_days` 或 `before` 二选一，`dry_run` 预览；实际删除前二次确认并写入一条 `audit/cleanup` 审计记录）。站点配置 `audit_log_retention_days` 默认 90（0 关闭自动清理，范围 0-3650），服务启动时执行一次并在后台每 24 小时自动清理过期审计（系统身份，摘要注明自动清理），服务关闭时停止清理协程。审计日志管理接口不开放 MCP 工具。
- 全资源审计接入：`internal/server/audit_hooks.go` 统一覆盖管理后台 REST 写入与 MCP 写入。`requireAuth` 对 `/api/v1/admin/` 下非白名单写请求（Markdown 预览不写审计；反馈/写作提示词/审计清理由各业务写审计）在成功后读取响应 `id` 与既有资源名称/标题（删除前预取名称）写入 `audit_logs`；MCP `tools/call` 成功后按工具名映射资源与动作并记录（问题反馈与提示词由 store 事务内写入，不重复记录）。资源类型覆盖 20 种（`article`/`category`/`tag`/`subject`/`topic`/`note`/`friend_link`/`menu_link`/`nav_category`/`nav_link`/`evolution_work`/`article_prompt`/`feedback`/`about`/`site_config`/`image_host`/`image`/`token`/`auth`/`audit`），动作覆盖 8 种（`create`/`update`/`delete`/`rotate`/`revoke`/`upload`/`change_password`/`cleanup`）；摘要包含资源标签、ID 与名称/标题（标题截断 80 字符），不记录正文、密码、图床密钥或令牌明文。失败/只读越权请求返回非 2xx 不写审计；`internal/server/audit_hooks_internal_test.go` 校验每个 MCP 写入工具与管理写入路径均已映射。
- 问题反馈测试：`internal/server/feedback_test.go` 覆盖迁移 018 表创建、initialize 指引、只读/管理工具可见性与 annotations、`get_overview`、分类/长度/敏感值校验、幂等重放、Agent 安全视图与 `is_mine`、管理端完整上下文、MCP/REST 权限（含后台 Cookie 管理会话）、状态/备注更新省略字段保持、审计摘要、单条/批量删除去重与 100 条上限、结构化错误与普通工具反馈提示。

### 7.4 上传、图床与模型进化史

- 图床配置：单例表 `image_host_config`（迁移 011），提供商支持 `local`（默认本地存储）、`s3`（AWS SigV4，兼容 R2/MinIO，支持 path-style 与自定义公开域名）、`github`（仓库 Contents API）与 `custom`（自定义上传接口，multipart 表单 POST，可配 `headers`、`file_field`、`response_url_path`、`public_url_prefix`、`extra_fields`）。`GET/PUT /api/v1/admin/image-host` 仅管理角色可用；GET 会移除 S3 `secret_key`、GitHub `token` 与 custom `headers` 并返回 `has_secret`，PUT 同提供商省略密钥时保留已保存值。
- 图片上传：`POST /api/v1/admin/upload` 与 MCP `upload_image` 共用 `uploadImage`（multipart 或 Base64，最大 20MB，仅 png/jpg/jpeg/gif/webp/ico），按当前图床配置存储，返回 `{url, markdown, provider, path, filename}`，其中 `markdown` 为 `![alt](url)` 图片链接。
- 模型进化史作品：数据存于 `evolution_works` 表（迁移 010，包含原静态作品种子；迁移 012 新增 `cover_image` 并回填种子封面；迁移 013 新增 `slug` 并回填种子 slug），单文件 HTML 存 `artifact_html`（≤5MB，上传 `.html`/`.htm`）；元数据字段含 `slug`（前台访问标识，默认取作品原文件名去掉扩展名、小写、全局唯一）、标题、作品日期、输出平台、输出模型、创作背景 `description`（说明为什么创建该作品，前台展示在事件下方）、`cover_image`（必填，后台通过图床上传）、可选事件标题/日期，应用层通过 `store.TextUnits` 校验中文长度（ASCII 0.5、非 ASCII 1，标题 ≤10、创作背景 ≤80、事件标题 ≤20）。前台列表封面容器固定 16:10 且 `object-fit: contain`，完整保留作品首屏 SVG 一屏效果不裁切；`/evolution/{slug}/` 按 slug 读取数据库内容并返回 `Content-Security-Policy: sandbox allow-scripts ...`、`nosniff`、`no-referrer`。公开详情接口同样使用 `/api/v1/evolution-works/{slug}`，后台更新/删除使用记录 ID。站点配置 `site_evolution_enabled`（默认 true）控制前台模型进化史页面是否启用：关闭后 Navbar 与移动端底部标签栏隐藏「模型进化史」/「模型」入口且 `/evolution/` 显示「当前页面未开放」，不影响 `/api/v1/evolution-works`、作品访问与后台管理；MCP `update_site_config` 同步支持该布尔字段。

---

## 8. 配置项

| 环境变量 | 说明 | 默认值 |
|----------|------|--------|
| `IZONE_ADDR` | 监听地址 | `:8000` |
| `IZONE_DB_PATH` | SQLite 文件路径 | `data/izone.db` |
| `IZONE_MEDIA_DIR` | 媒体/上传目录 | `media` |
| `IZONE_SITE_URL` | 站点完整地址（RSS/Sitemap/绝对链接/Cookie Secure 判断） | `http://localhost:8000` |
| `IZONE_SECRET_KEY` | 后台会话 Cookie 签名密钥 | 开发默认值（生产必须修改） |
| `IZONE_ADMIN_USER` / `IZONE_ADMIN_PASSWORD` | 首次启动初始化管理员 | `admin` / `admin123` |
| `IZONE_DEBUG` | 输出请求日志 | `false` |
| `IZONE_LOGO_NAME` / `IZONE_SITE_END_TITLE` 等 | 站点默认配置（可被 `site_config` 表覆盖） | 见 `internal/config/config.go` |

---

## 9. 测试与验证

- Go 单元测试：Markdown 扩展渲染（`internal/markdown`）、统计批量写入与 UV 口径（`internal/store`）、模型进化史 CRUD/slug 校验与唯一性/中文长度校验/沙箱作品访问与图床配置脱敏/本地与自定义上传/REST 与 MCP 上传（`internal/server`）。
- 前端构建：`npm run build`（web/admin），Vite 拆包后所有 chunk 均在合理体积范围。
- 端到端：使用无头 Chrome 在 Mac 1440×900、iPad 1024×768 / 768×1024、iPhone 390×844 等视口遍历全部公开页面检查横向溢出与运行时报错；验证后台登录、各资源管理、模型进化史上传、图床配置与测试上传、访问令牌创建/轮换/吊销、接口文档（仅令牌认证）、OpenAPI JSON 与 MCP 对接页面。
