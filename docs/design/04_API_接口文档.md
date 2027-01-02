# API 接口文档

> **项目名称**：izone（TendCode 个人博客）
> **版本**：Go + SQLite 重构版（v3.6.1-beta.8）
> **最后更新**：2026-12-24

文档分为面向人类与面向 AI Agent 两层：

- **人读文档**：管理后台 `/admin/api-docs`（接口文档，113 个接口能力 / 20 个分类）与 `/admin/mcp-docs`（MCP 对接，76 个工具能力 / 16 个分类），数据来自 `/api/v1/admin/docs/api` 与 `/api/v1/admin/docs/mcp`，以「对接方式 + 分类侧栏 + 能力清单表格（名称 / 分类 / 用途 / 权限 / 最低角色）」展示。接口与 MCP 文档统一只展示访问令牌认证。
- **Agent 文档**：REST API 提供 `GET /openapi.json`（OpenAPI 3.0.3 JSON，也支持 `/api/v1/openapi.json`），包含每个接口的请求参数、请求体字段、响应结构与说明；MCP 通过 `POST /mcp` 的 `tools/list` 返回含字段说明的输入 Schema 工具清单。详见第 5 节。

---

## 1. 通用约定

- **Base URL**：`{站点地址}/api/v1`（本地默认 `http://localhost:8000/api/v1`）。
- **数据格式**：请求体与响应体均为 JSON（文件上传为 `multipart/form-data`）；错误响应统一为 `{ "error": "错误说明" }`。
- **鉴权**：
  - 公开接口无需认证；
  - 管理接口与 MCP 统一使用访问令牌认证：在管理后台「开发与对接 → 访问令牌」创建令牌，调用时携带 `Authorization: Bearer <访问令牌>`（也兼容 `X-API-Token: <访问令牌>` 请求头）。令牌可设置过期时间，支持两种角色：
    - `readonly` 只读：仅可调用标记为只读的接口与 MCP 工具（管理 API 中允许 GET 及非变更的 `POST /admin/markdown/preview`）；
    - `admin` 管理：可调用全部接口与 MCP 工具，可执行写入、令牌管理与图床配置管理；
  - 令牌明文仅在创建或轮换时返回一次，数据库仅保存 SHA-256 哈希；令牌支持轮换与吊销：轮换后旧令牌立即失效并返回新的明文令牌；吊销后令牌立即失效但保留记录。已过期、已吊销或已删除令牌返回 HTTP 401，只读令牌调用写入接口返回 HTTP 403。
- **分页响应**：`{ "items": [], "total": 0, "page": 1, "page_size": 10, "pages": 0 }`。
- **Agent 读取入口**：`GET /openapi.json`（公开只读 JSON，无需认证），机器可读地描述全部接口的请求参数、请求体与响应结构。

---

## 2. 公开接口

### 2.1 站点信息

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/site/config` | 获取合并默认值后的站点配置（名称、标题、SEO、备案、建站天数、站点地址、文章写作规范 `site_article_guidelines`、前台导航页面开关 `site_nav_enabled`（关闭后菜单不显示且 `/nav/` 显示「当前页面未开放」，不影响数据接口）、前台模型进化史页面开关 `site_evolution_enabled`（关闭后菜单不显示且 `/evolution/` 显示「当前页面未开放」，不影响数据接口）等） |
| GET | `/navigation` | 获取导航页面聚合数据：返回启用的导航分类及每个分类下启用的站点（按 `sort_order`、`id` 排序），含置顶常用标记与总站点数 |
| GET | `/site/article-guidelines` | 获取站点文章写作规范（Agent Prompt）：返回 `{ site_article_guidelines, purpose, precedence }`；供创建/更新文章前读取，仅为默认参考，用户明确要求优先 |
| GET | `/site/sidebar` | 获取侧边栏聚合数据：统计、分类、标签、昨日热榜 |
| GET | `/menu-links` | 获取启用的个人外链 |
| GET | `/about` | 获取关于页面渲染后的 HTML 与更新时间 |

### 2.2 文章与搜索

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/articles` | 文章分页列表。查询参数：`page`、`page_size`（最大 200）、`sort`（`time` 默认 / `top` / `views` / `hot`）、`exclude_ids`（逗号分隔的文章 ID，分页前排除）、`hero=1`（按置顶优先 → 昨日阅读榜 → 当前排序补位返回首页 Hero，最多 3 篇）、`category_id`、`tag_id`、`subject_id`、`topic_id` |
| GET | `/articles/{slug}` | 文章详情：卡片字段、`body_html`、`toc`、`has_mermaid`、`prev`/`next`、`subject_tree`；`?track=1` 时统计阅读量，`?raw=1` 时额外返回 Markdown 原文 `body`（用于文章页导出 Markdown 文件） |
| GET | `/archive` | 归档文章分页列表（`page`、`page_size`，默认 50）：按年份整组分页，同一年份所有已发布文章始终在同一页；`page_size` 为每页最小文章数目标，当前页年份文章数不足目标时继续并入下一年份直到达到/超过目标，末尾不足目标时并入前一页（仅全部文章不足一页时单页可能小于目标），单一年份超过目标时独占一页且不拆分 |
| GET | `/search` | 站内搜索，参数 `q`、`page`、`page_size`；返回带高亮摘要的文章列表 |

### 2.3 分类、标签与专题

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/categories` | 有已发布文章的分类及数量 |
| GET | `/categories/{slug}` | 分类信息与分页文章（`page`、`page_size`、`sort=time|views`） |
| GET | `/tags` | 标签分页列表（`page`、`page_size`，最大 500）及文章数 |
| GET | `/tags/{slug}` | 标签信息与分页文章（`page`、`page_size`、`sort=time|views`） |
| GET | `/subjects` | 专题分页列表及文章数量 |
| GET | `/subjects/{id}` | 专题信息与按主题分组的文章目录树 |
| GET | `/topics` | 主题列表，可按 `subject_id` 筛选 |

### 2.4 便签、友链与访问统计

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/notes` | 已发布便签列表（含渲染 HTML 与标签） |
| GET | `/friend-links` | 返回展示中友链 `items` 与隐藏/失联友链 `hidden` |
| POST | `/friend-links/apply` | 提交友链申请：`{ "name", "description", "link" }` |
| POST | `/stats/pageview` | 上报非文章页面访问：`{ "path": "/archive/" }`；服务端去重后异步批量写入 |

### 2.5 模型进化史

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/evolution-works` | 按作品日期倒序返回全部模型进化史作品元数据（不含作品 HTML 内容）：`id`、`slug`、`title`、`work_date`、`platform`、`model`、`description`（创作背景）、`event_title`、`event_date`、`cover_image`、`artifact_filename`、`created_at`、`updated_at` |
| GET | `/evolution-works/{slug}` | 按前台访问 `slug` 获取单个模型进化史作品元数据 |

### 2.6 非 `/api` 公开路由

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/feed/` | RSS 2.0 订阅 |
| GET | `/sitemap.xml` | 站点地图 |
| GET | `/robots.txt` | 爬虫规则 |
| GET | `/evolution/{slug}/` | 按前台访问 `slug` 返回存储在数据库中的单文件 HTML 作品（CSP sandbox 隔离） |
| GET | `/media/*`、`/cdn/*` | 媒体文件访问 |

---

## 3. 管理接口（访问令牌认证）

> 下表标注的「权限」「最低角色」与管理后台能力清单一致：公开接口最低角色为无需令牌；管理只读接口最低角色为只读；写入、上传、图床配置管理与令牌管理最低角色为管理。
>
> 能力清单按资源维度拆分分类：文章、分类、标签、专题、主题、便签、友链、个人外链、导航页面、模型进化史、关于页面、站点配置、图床、认证与访问令牌、访问统计与总览、文档与内容工具、订阅与静态资源、问题反馈、写作提示词、审计日志，共 20 个分类。后台资源具备列表、详情、创建、更新、删除接口，并叠加公开查询接口。

### 3.1 总览与访问令牌

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/admin/me` | 当前访问令牌对应的管理员信息 |
| PUT | `/admin/password` | 修改当前管理员登录密码（最低角色：管理）。请求体：`current_password`、`new_password`；新密码至少 8 个字符、最多 72 字节且不能与当前密码相同；响应 `{ "ok": true }` |
| GET | `/admin/dashboard` | 内容统计：文章、草稿、分类、标签、专题、便签、友链、写作提示词、问题反馈 |
| GET | `/admin/stats/overview?days=14` | 访问统计概览（`days` 1-90）：今日/昨日/区间 PV、UV（区间 UV 为区间内去重访客）、文章阅读、页面浏览、每日明细、页面分布、热门文章、按周一为一周开始的本周/上周 7 天对比（`week_compare`，含整周口径与本周已过完整日/上周同期 `elapsed_*` 口径）、今日/昨日小时分布与今日已过完整小时/昨日同时段累计 PV（`hourly_elapsed_hours`、`hourly_elapsed_today_pv`、`hourly_elapsed_yesterday_pv`） |
| GET | `/admin/tokens` | 获取访问令牌列表（仅元数据，不含明文；最低角色：管理） |
| POST | `/admin/tokens` | 创建访问令牌（最低角色：管理）。请求体：`name`、`role`（`readonly` / `admin`）、`expires_in_days`（1-3650，0 或省略且不传 `expires_at` 表示永不过期）或 `expires_at`（`YYYY-MM-DD HH:mm:ss`，必须晚于当前时间）。响应 `{ token, item }`，`token` 明文仅本次返回 |
| POST | `/admin/tokens/{id}/rotate` | 轮换访问令牌（最低角色：管理）。生成新的令牌明文并立即替换旧令牌，旧令牌立即失效；名称、角色与过期时间保持不变。响应 `{ token, item }`。已吊销或已过期的令牌不可轮换（返回 400） |
| POST | `/admin/tokens/{id}/revoke` | 吊销访问令牌（最低角色：管理）。令牌立即失效但保留记录并显示为已吊销，可重复调用或随后删除；响应 `{ item }` |
| DELETE | `/admin/tokens/{id}` | 删除访问令牌（最低角色：管理），删除后使用该令牌的接口与 MCP 客户端立即失效 |

### 3.2 文档与内容工具

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/admin/docs/api` | 接口文档元数据（分类、端点、参数说明） |
| GET | `/admin/docs/mcp` | MCP 文档元数据（连接信息、分类工具列表与输入 Schema） |
| POST | `/admin/markdown/preview` | Markdown 渲染预览：`{ "body": "..." }` → `{ html, toc, has_mermaid }`（非变更操作，只读令牌可调用） |

### 3.3 文章管理

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/admin/articles` | 分页筛选：`page`、`page_size`、`q`、`category_id`、`status=published|draft`、`sort`（`id_asc`、`views_desc`、`updated_at_desc`、`created_at_desc` 等） |
| POST | `/admin/articles` | 创建文章。字段：`title`、`body`、`category_id`、`slug`、`summary`、`img_link`、`is_top`、`is_publish`、`tag_ids`、`topic_id`、`topic_order`、`topic_short_title`。创建前建议先通过 `GET /site/article-guidelines` 读取站点文章写作规范（参考建议，用户明确要求优先） |
| GET | `/admin/articles/{id}` | 获取原始字段（编辑用） |
| PUT | `/admin/articles/{id}` | 更新文章（字段同创建）。更新前建议先通过 `GET /site/article-guidelines` 读取站点文章写作规范 |
| DELETE | `/admin/articles/{id}` | 删除文章 |

### 3.4 分类与标签管理

| 资源 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 分类 | GET/POST | `/admin/categories` | 列表 / 创建（`name`、`slug`、`description`） |
| 分类 | GET/PUT/DELETE | `/admin/categories/{id}` | 详情 / 更新 / 删除 |
| 标签 | GET/POST | `/admin/tags` | 列表 / 创建（`name`、`slug`、`description`） |
| 标签 | GET/PUT/DELETE | `/admin/tags/{id}` | 详情 / 更新 / 删除 |

### 3.5 专题与主题管理

| 资源 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 专题 | GET/POST | `/admin/subjects` | 列表 / 创建（`name`、`description`、`sort_order`、`cover_image`） |
| 专题 | GET/PUT/DELETE | `/admin/subjects/{id}` | 详情 / 更新 / 删除 |
| 主题 | GET/POST | `/admin/topics` | 列表（可选 `subject_id`）/ 创建（`name`、`subject_id`、`sort_order`） |
| 主题 | GET/PUT/DELETE | `/admin/topics/{id}` | 详情 / 更新 / 删除 |

### 3.6 便签与链接管理

| 资源 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 便签 | GET/POST | `/admin/notes` | 列表 / 创建（`title`、`content`、`tags`、`is_publish`） |
| 便签 | GET/PUT/DELETE | `/admin/notes/{id}` | 详情 / 更新 / 删除 |
| 友链 | GET/POST | `/admin/friend-links` | 列表 / 创建（`name`、`description`、`link`、`logo`、`is_active`、`is_show`、`not_show_reason`） |
| 友链 | GET/PUT/DELETE | `/admin/friend-links/{id}` | 详情 / 更新 / 删除 |
| 个人外链 | GET/POST | `/admin/menu-links` | 列表 / 创建（`name`、`icon`、`link`、`title`、`active`、`sort_order`） |
| 个人外链 | GET/PUT/DELETE | `/admin/menu-links/{id}` | 详情 / 更新 / 删除 |

### 3.6.1 导航页面管理

| 资源 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 导航分类 | GET/POST | `/admin/nav-categories` | 列表（含隐藏分类及 `link_count`）/ 创建（`name`、`color` `#RRGGBB`、`description`、`sort_order`、`is_show`） |
| 导航分类 | GET/PUT/DELETE | `/admin/nav-categories/{id}` | 详情 / 更新 / 删除（分类下仍有站点时拒绝删除） |
| 导航站点 | GET/POST | `/admin/nav-links` | 列表（含隐藏站点，按分类与排序值排序）/ 创建（`category_id`、`name`、`url` http/https、`icon`、`description`、`is_pinned`、`is_show`、`sort_order`） |
| 导航站点 | GET/PUT/DELETE | `/admin/nav-links/{id}` | 详情 / 更新 / 删除 |

### 3.7 模型进化史管理

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/admin/evolution-works` | 按作品日期倒序返回全部作品元数据（最低角色：只读） |
| POST | `/admin/evolution-works` | 创建作品（最低角色：管理）。支持 `multipart/form-data` 上传作品文件（`file` 字段，`.html`/`.htm`，≤5MB）或 `application/json` 传 `artifact_html`。字段：`slug`（前台访问标识，建议直接用作品 HTML 原文件名去掉扩展名；仅小写字母、数字、点、横线、下划线且全局唯一，留空自动按原文件名生成）、`title`（≤10 个中文长度）、`work_date`（作品日期 `YYYY-MM-DD`）、`platform`（输出平台）、`model`（输出模型）、`description`（创作背景：说明为什么创建该作品，前台展示在事件下方，不是作品内容描述，≤80）、`cover_image`（作品首屏封面 URL/路径，必填，可先调用 `/admin/upload` 上传）、`event_title`（≤20，可选需与 `event_date` 成对）、`event_date`、`artifact_filename`；英文字母按 0.5 个中文计。响应 `{ id }` |
| GET | `/admin/evolution-works/{id}` | 按后台记录 ID 获取单个作品元数据（最低角色：只读） |
| PUT | `/admin/evolution-works/{id}` | 按后台记录 ID 更新作品（最低角色：管理）。支持 `multipart/form-data`（可选上传新 `file` 与 `cover_image`，`slug` 与 `cover_image` 留空保留原值、不传 `file` 保留原文件）或 `application/json`（可选 `slug`、`artifact_html`、`cover_image`）；其他字段同创建，`description` 为创作背景。响应 `{ id }` |
| DELETE | `/admin/evolution-works/{id}` | 按后台记录 ID 删除作品及其存储的 HTML 内容，原 `/evolution/{slug}/` 失效（最低角色：管理） |

作品元数据中的日期均为 `YYYY-MM-DD`；`event_title` 与 `event_date` 必须同时为空或同时填写。公开读取与沙箱访问见 2.5 与 2.6。

### 3.8 站点设置与图床

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/admin/about` | 获取关于页面 Markdown 原文 |
| PUT | `/admin/about` | 更新关于页面：`{ "body": "..." }` |
| GET | `/admin/site-config` | 获取站点配置（含 `site_article_guidelines`、`site_nav_enabled`、`site_evolution_enabled`、`audit_log_retention_days`） |
| PUT | `/admin/site-config` | 更新站点配置（可只传需要修改的字段并与已保存配置合并，自动忽略 `site_url`、`site_create_date_info` 等计算字段；可更新 `site_article_guidelines`、`site_nav_enabled`、`site_evolution_enabled` 与 `audit_log_retention_days`（默认 90，0 关闭自动清理，范围 0-3650）） |
| GET | `/admin/image-host` | 获取图床配置（最低角色：管理）。返回 `{ provider, config, has_secret, updated_at }`；S3 `secret_key`、GitHub `token` 与 custom `headers` 不会返回明文 |
| PUT | `/admin/image-host` | 更新图床配置（最低角色：管理）。请求体 `{ provider, config }`；`provider` 支持 `local`、`s3`、`github`、`custom`，同提供商省略密钥字段时保持已保存值不变；返回脱敏后的配置 |
| POST | `/admin/upload` | 上传图片到当前图床（最低角色：管理）。`multipart/form-data` 字段 `file` 或 `image`（png/jpg/jpeg/gif/webp/ico，≤20MB），可选 `alt`；返回 `{ url, markdown, provider, path, filename }`，`markdown` 为 `![alt](url)` 图片链接 |

图床提供商配置要点：

- `local`：默认，`config` 传 `{}`，图片保存到站点 `media/upload/YYYY/MM/DD/` 并返回站点绝对 URL；
- `s3`：AWS SigV4 兼容 S3/R2/MinIO，`config` 字段：`endpoint`、`region`（默认 `us-east-1`）、`bucket`、`access_key`、`secret_key`、`public_base_url`（可选公开域名）、`path_prefix`（默认 `images`）、`force_path_style`（默认 `true`）；
- `github`：GitHub 仓库图床，`config` 字段：`owner`、`repo`、`branch`（默认 `main`）、`path_prefix`（默认 `images`）、`token`、`custom_url`（可选公开访问前缀，需包含仓库路径）、`api_base`（默认 `https://api.github.com`）；
- `custom`：自定义上传接口（multipart 表单上传），`config` 字段：`upload_url`、`file_field`（默认 `file`）、`headers`（自定义请求头 JSON 对象）、`response_url_path`（响应 JSON 点路径，默认 `url`，如 `data.url`）、`public_url_prefix`（可选，返回相对路径时拼接）、`extra_fields`（额外表单字段）。

### 3.9 Agent 问题反馈

> 以下管理接口均需要管理角色访问令牌（只读令牌访问 GET 也返回 403，用于保护提交上下文）；Agent 侧查询/提交走 MCP 工具，见第 4 节。

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/admin/feedback` | 分页查询问题反馈（管理端完整上下文）：`page`（默认 1）、`page_size`（默认 20，最大 200）、`q`（关键词）、`tool_name`、`category`（`description_mismatch`/`param_ambiguity`/`error_unclear`/`capability_missing`/`runtime_error`/`other`）、`priority`（`low`/`medium`/`high`）、`status`（`open`/`in_progress`/`resolved`/`ignored`） |
| GET | `/admin/feedback/{id}` | 获取单条问题反馈完整上下文（提交人、角色、凭据名称/前缀/角色、客户端、IP、平台版本、状态、处理备注等） |
| PUT | `/admin/feedback/{id}` | 更新处理状态与处理备注：`status`、`resolution_note`（≤2000 字符，可传空字符串清空）；省略字段保持原值；写入更新审计；返回更新后的反馈 |
| DELETE | `/admin/feedback/{id}` | 删除问题反馈（不可恢复），写入删除审计 |
| POST | `/admin/feedback/batch-delete` | 批量删除：请求体 `{ "ids": [1,2,...] }`；服务端去重并限制单次去重后最多 100 条，逐条删除并为每条被删反馈写入删除审计，返回 `{ deleted, deleted_ids, missing_ids }` |

问题反馈分类（固定枚举）：`description_mismatch` 描述不符、`param_ambiguity` 参数歧义、`error_unclear` 错误信息不清、`capability_missing` 能力缺失、`runtime_error` 运行时报错、`other` 其他（详情必须说明）。优先级：`low` 低（仅文案/示例/易用性且不影响正确调用）、`medium` 中（容易误解/需额外试错但能完成，默认）、`high` 高（阻断任务/频繁失败/可能造成错误结果）。状态：`open` 待处理、`in_progress` 处理中、`resolved` 已解决、`ignored` 已忽略。

### 3.10 写作提示词

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/admin/article-prompts` | 分页查询写作提示词摘要（不含完整正文）：`page`（默认 1）、`page_size`（默认 20，最大 200）、`q`（匹配名称/slug/描述）、`is_enabled`（true/false 或 1/0） |
| POST | `/admin/article-prompts` | 创建写作提示词（最低角色：管理）。字段：`name`（≤80 字符，必填）、`slug`（全局唯一，小写字母/数字/连字符，≤120，必填）、`description`（≤500）、`content`（≤100000 字符，必填完整自包含提示词）、`is_enabled`（默认 true）、`sort_order`（默认 99）。返回创建的完整提示词并写入创建审计 |
| GET | `/admin/article-prompts/{id}` | 获取写作提示词完整内容 |
| PUT | `/admin/article-prompts/{id}` | 更新写作提示词（最低角色：管理）。可只传需要修改的字段，省略字段保持原值；发生实际变更时写更新审计；返回更新后的完整提示词 |
| DELETE | `/admin/article-prompts/{id}` | 删除写作提示词（最低角色：管理）。不可恢复，写入删除审计（摘要含名称与 slug，不记录正文） |

写作提示词不绑定分类、不做模板变量渲染、不做版本历史；普通创作 Agent 应按用户指定的 `slug` 精确读取并执行其中的步骤与模板。

### 3.11 审计日志

> 仅管理角色可访问（只读令牌 GET 也返回 403）；不开放 MCP 工具。

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/admin/audit-logs` | 分页查询审计日志：`page`、`page_size`（默认 20，最大 200）、`resource_type`（`article`/`category`/`tag`/`subject`/`topic`/`note`/`friend_link`/`menu_link`/`nav_category`/`nav_link`/`evolution_work`/`article_prompt`/`feedback`/`about`/`site_config`/`image_host`/`image`/`token`/`auth`/`audit`）、`action`（`create`/`update`/`delete`/`rotate`/`revoke`/`upload`/`change_password`/`cleanup`）、`q`（摘要/操作者/凭据名）、`from`、`to`（`YYYY-MM-DD` 或 `YYYY-MM-DD HH:mm:ss`） |
| POST | `/admin/audit-logs/cleanup` | 清理审计日志：`keep_days`（1-3650）与 `before`（截止时间，不能晚于当前）二选一，`dry_run`（true 仅预览匹配数量）；实际清理写入一条 `audit/cleanup` 审计记录，返回 `{ matched, deleted, cutoff, dry_run }` |

审计接入范围：管理后台写入接口（文章、分类、标签、专题、主题、便签、友链、个人外链、导航分类/站点、模型进化史、关于页面、站点配置、图床配置、图片上传、访问令牌创建/轮换/吊销/删除、管理员密码）与 MCP 写入工具成功后自动记录审计；问题反馈状态更新/删除、写作提示词 CRUD 与审计清理由业务逻辑自行写入；Markdown 预览、后台登录/登出与失败/越权请求不写审计。摘要包含资源标签、ID、名称/标题（截断 80 字符），不记录正文、密码、密钥或令牌明文。

审计自动清理：站点配置 `audit_log_retention_days` 默认 90，0 表示关闭自动清理，范围 0-3650；服务启动时执行一次并每 24 小时自动清理早于保留期的审计日志，自动清理写入 `actor_username=system` 的审计清理记录。

---

## 4. MCP 对接

### 4.1 连接方式

- **端点**：`POST {站点地址}/mcp`（HTTP JSON-RPC 2.0，无 SSE；GET 返回 405）。
- **认证**：仅使用 `Authorization: Bearer <访问令牌>`（在管理后台「开发与对接 → 访问令牌」创建，支持设置过期时间、只读 / 管理角色、轮换与吊销）。
- **角色过滤**：`tools/list` 会按当前令牌角色过滤——只读令牌返回 34 个可用工具（28 个只读工具 + `get_overview`、`list_feedback`、`get_feedback`、写入但所有有效令牌可用的 `submit_feedback`、`list_article_prompts`、`get_article_prompt`），管理令牌返回全部 76 个工具；只读令牌调用未授权写入工具（如 `update_feedback`/`delete_feedback`）返回 JSON-RPC 错误 `-32003`。
- **问题反馈闭环**：所有有效令牌可通过 `list_feedback`/`get_feedback` 查询安全视图（不含提交人、凭据、IP、User-Agent），提交前先用 `list_feedback` 查重，确认新问题后调用 `submit_feedback`（支持分类、优先级、字符长度校验、敏感值拦截、可选 `idempotency_key` 幂等重放）；管理角色可用 `update_feedback` 更新状态/处理备注、`delete_feedback` 删除；`get_overview` 提供平台版本、身份角色、资源数量、可用工具与反馈入口提示。`initialize.instructions` 包含推荐工作流、权限边界、工具目录刷新（无状态 HTTP 不发送 `tools/list_changed`）与问题反馈流程。
- **返回与错误结构**：`tools/call` 成功返回 `content[0].text`（JSON 文本）与对象结果的 `structuredContent`；业务错误返回 `isError: true`、`structuredContent.error = {code, message, hint}`（`invalid_arguments`/`not_found`/`conflict`/`runtime_error` 等），普通工具错误会附加先 `list_feedback` 查重再 `submit_feedback` 的提示，反馈工具自身不递归提示。
- **文章写作规范提示**：`initialize.instructions`、`create_article`、`update_article` 均提示创建/更新文章前先调用 `get_article_guidelines` 读取站点文章写作规范；该规范仅为默认参考，用户明确要求优先。
- **协议版本**：支持 `2024-11-05`、`2025-03-26`、`2025-06-18`，服务端在 `initialize` 中协商返回。
- **支持方法**：`initialize`、`notifications/initialized`、`ping`、`tools/list`、`tools/call`。

客户端配置示例：

```json
{
  "mcpServers": {
    "izone": {
      "type": "http",
      "url": "https://your-domain/mcp",
      "headers": { "Authorization": "Bearer <YOUR_API_TOKEN>" }
    }
  }
}
```

调用示例：

```bash
# 初始化
curl -X POST 'http://localhost:8000/mcp' \
  -H 'Authorization: Bearer <YOUR_API_TOKEN>' \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"demo","version":"1.0.0"}}}'

# 列出工具（只读令牌仅返回只读工具）
curl -X POST 'http://localhost:8000/mcp' \
  -H 'Authorization: Bearer <YOUR_API_TOKEN>' \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}'

# 调用工具
curl -X POST 'http://localhost:8000/mcp' \
  -H 'Authorization: Bearer <YOUR_API_TOKEN>' \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"list_articles","arguments":{"page":1,"page_size":10}}}'
```

`tools/call` 成功返回 `result.content[0].text` 为工具结果的 JSON 字符串，并对对象结果附带 `result.structuredContent`；工具业务错误返回 `isError: true`、错误说明文本与 `result.structuredContent.error {code, message, hint}`。`upload_image` 按当前图床配置上传图片并返回 `{ url, markdown, provider, path, filename }`。

### 4.2 工具列表（按资源分类，共 76 个：只读 33 / 写入 43，16 个分类）

能力清单按资源独立分类，每个工具在表格中展示名称、分类、用途、权限（只读/写入）与最低角色（只读/管理）：

**文章（5）**：`list_articles` 获取文章列表、`get_article` 获取文章详情、`create_article` 创建文章（提示先调用 `get_article_guidelines`）、`update_article` 更新文章（提示先调用 `get_article_guidelines`）、`delete_article` 删除文章。

**分类（5）**：`list_categories`、`get_category`、`create_category`、`update_category`、`delete_category`。

**标签（5）**：`list_tags`、`get_tag`、`create_tag`、`update_tag`、`delete_tag`。

**专题（5）**：`list_subjects`、`get_subject`、`create_subject`、`update_subject`、`delete_subject`。

**主题（5）**：`list_topics`、`get_topic`、`create_topic`、`update_topic`、`delete_topic`。

**便签（5）**：`list_notes`、`get_note`、`create_note`、`update_note`、`delete_note`。

**友链（5）**：`list_friend_links`、`get_friend_link`、`create_friend_link`、`update_friend_link`、`delete_friend_link`。

**个人外链（5）**：`list_menu_links`、`get_menu_link`、`create_menu_link`、`update_menu_link`、`delete_menu_link`。

**导航页面（10）**：`list_nav_categories`、`get_nav_category`、`create_nav_category`、`update_nav_category`、`delete_nav_category`、`list_nav_links`、`get_nav_link`、`create_nav_link`、`update_nav_link`、`delete_nav_link`。

**模型进化史（5）**：`list_evolution_works`、`get_evolution_work`（按 `slug` 查询）、`create_evolution_work`（先通过 `upload_image` 获取封面 URL，再传 `cover_image`；`description` 为创作背景，`slug` 默认取原文件名）、`update_evolution_work`（按记录 `id`，可改 `slug`）、`delete_evolution_work`（按记录 `id`）。各属性用途与填写说明在 MCP 工具 Schema 中逐项注明。

**关于页面（2）**：`get_about`、`update_about`。

**站点配置（3）**：`get_article_guidelines`（获取文章写作规范 Agent Prompt 及用途、优先级，只读）、`get_site_config`、`update_site_config`（含 `site_article_guidelines`、`site_nav_enabled`、`site_evolution_enabled` 字段；后两者关闭后前台菜单分别不显示「导航」/「模型进化史」且对应 `/nav/`、`/evolution/` 显示「当前页面未开放」，不影响数据接口）。

**图床（1）**：`upload_image`（将 Base64 图片上传到当前图床，返回直接 URL 与 Markdown 图片链接）。

**写作提示词（5）**：`list_article_prompts`（所有有效令牌可读；分页摘要，不含正文，支持关键词/启用状态筛选）、`get_article_prompt`（所有有效令牌可读；按 `slug` 或 `id` 二选一获取完整 content，供创作 Agent 按指定提示词精确读取）、`create_article_prompt` / `update_article_prompt` / `delete_article_prompt`（仅管理角色可写，用于管理 Agent 维护提示词；写操作记录审计，更新省略字段保持原值）。

**问题反馈（5，所有有效令牌可查询/提交，仅管理令牌可更新/删除）**：`list_feedback`（关键词、`tool_name`、分类、优先级、状态、`only_mine` 筛选与分页，返回 Agent 安全视图）、`get_feedback`（按 ID 返回安全视图并标记 `is_mine`）、`submit_feedback`（所有有效令牌可用；分类/优先级/标题/详情/建议校验，支持幂等键，禁止敏感值）、`update_feedback`（仅管理：更新状态与处理备注，省略字段保留原值）、`delete_feedback`（仅管理：删除并写审计）。

**系统与统计（5）**：`get_overview`（推荐工作流第一步：平台版本、当前身份/角色与凭据、资源数量、当前凭据可用工具、工具目录刷新提示与问题反馈入口）、`get_dashboard`、`get_stats_overview`、`markdown_preview`、`change_password`（校验 `current_password` 后修改管理员登录密码，新密码至少 8 个字符且不超过 72 字节、不能与当前密码相同；仅管理令牌可调用）。

各工具完整输入参数、权限与最低角色可在管理后台 `/admin/mcp-docs` 或 `GET /api/v1/admin/docs/mcp` 查看。管理后台能力清单会按分类侧栏过滤，并按「工具 / 分类 / 用途 / 权限 / 最低角色」展示。

---

## 5. 面向 AI Agent 的 OpenAPI JSON

### 5.1 入口

- `GET /openapi.json`（推荐，位于站点根路径）
- `GET /api/v1/openapi.json`（等价的别名路径）
- 响应类型：`application/json; charset=utf-8`，`Cache-Control: no-store`，无需认证；管理后台接口文档页的「AI Agent 读取入口」也展示了该地址。

### 5.2 内容结构

该 JSON 遵循 **OpenAPI 3.0.3**，由 `internal/server/openapi.go` 从接口文档同一份端点清单生成，包含：

- `info`：标题、版本与面向 Agent 的使用说明。
- `servers`：站点完整地址（`IZONE_SITE_URL`）。
- `tags`：按资源维度划分的分类（文章、分类、标签、专题、主题、便签、友链、个人外链、导航页面、模型进化史、关于页面、站点配置、图床、认证与访问令牌、访问统计与总览、文档与内容工具、订阅与静态资源、问题反馈、写作提示词、审计日志，共 20 个）。
- `paths`：71 个路径、113 个操作（`get/post/put/delete`），每个操作包含：
  - `summary` / `description` / `operationId` / `tags`
  - `parameters`：查询参数与路径参数（类型、必填、默认值、枚举、说明）
  - `requestBody`：JSON 请求体或 `multipart/form-data` 上传表单的字段 Schema 与必填项说明
  - `responses`：至少包含 `200` 及相应 JSON Schema；并标注 `400/401/403/404` 等错误响应说明
  - `security`：公开接口为空数组；管理接口仅使用 `BearerToken`（`Authorization: Bearer <访问令牌>`）
  - `x-permission`（只读 / 写入）与 `x-min-role`（无需令牌 / 只读 / 管理），与人类文档能力清单的「权限」「最低角色」一致
- `components.securitySchemes`：仅 `BearerToken` 一种访问令牌认证方案。
- `components.schemas`：95 个数据与请求/响应 Schema，字段均带有中文说明、类型、枚举/可空标记与必填约束（如 `ArticleInput`、`AdminArticle`、`ArticleDetail`、`ArticleGuidelines`、`NavCategory`、`NavLink`、`NavCategoryWithLinks`、`NavigationResponse`、`EvolutionWork`（含 `slug`、`cover_image`、`description` 创作背景说明）、`ImageHostConfigView`、`UploadResponse`、`TokenCreateRequest`、`ChangePasswordRequest`、`APIToken`、`StatsOverview`、`WeekCompare`、`WeekCompareDay`、`Feedback`、`FeedbackAgent`、`FeedbackPage`、`FeedbackUpdateRequest`、`FeedbackBatchDeleteRequest`、`FeedbackBatchDeleteResponse`、`ArticlePrompt`、`ArticlePromptSummary`、`ArticlePromptPage`、`ArticlePromptInput`、`ArticlePromptUpdateRequest`、`AuditLog`、`AuditLogPage`、`AuditCleanupRequest`、`AuditCleanupResponse` 等）。

### 5.3 Agent 调用方式示例

```bash
# 1. 读取 OpenAPI 描述，了解接口路径、参数与响应结构
curl -s http://localhost:8000/openapi.json | jq '.paths["/api/v1/admin/articles"].post'

# 2. 使用访问令牌调用管理接口（结构见 requestBody / parameters）
curl -X POST 'http://localhost:8000/api/v1/admin/articles' \
  -H 'Authorization: Bearer <访问令牌>' \
  -H 'Content-Type: application/json' \
  -d '{"title":"示例文章","body":"# 正文","category_id":1,"is_publish":true}'

# 3. 读取 MCP 工具清单与字段说明（tools/list 按令牌角色过滤）
curl -X POST 'http://localhost:8000/mcp' \
  -H 'Authorization: Bearer <访问令牌>' \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
```
