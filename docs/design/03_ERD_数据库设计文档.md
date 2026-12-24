# 数据库设计文档（ERD）

> **项目名称**：izone（TendCode 个人博客）
> **数据库**：SQLite 3（`modernc.org/sqlite`，WAL 模式）
> **最后更新**：2026-12-24

---

## 1. 连接与迁移

- 连接 DSN 启用：`busy_timeout=5000`、`journal_mode=WAL`、`foreign_keys=1`、`synchronous=NORMAL`。
- 连接池：`MaxOpenConns=8`、`MaxIdleConns=4`、`ConnMaxLifetime=1h`。
- 迁移文件内嵌于二进制：`internal/database/migrations/*.sql`，启动时按文件名顺序执行并记录到 `schema_migrations(name PRIMARY KEY, applied_at TEXT)`。

### 迁移历史

| 文件 | 内容 |
|------|------|
| `001_init.sql` | 初始表结构、索引、FTS5 虚拟表与同步触发器 |
| `002_drop_keywords.sql` | 移除 `article_keywords`、`keywords` 表 |
| `003_drop_projects.sql` | 移除 `projects` 表 |
| `004_analytics.sql` | 新增 `page_daily_views`、`daily_visitors`、`visit_hourly` 统计表 |
| `005_drop_subject_status.sql` | 移除 `subjects.status` 字段 |
| `006_drop_carousels.sql` | 移除 `carousels` 表 |
| `007_normalize_menu_link_icons.sql` | 规范化 `menu_links.icon`（去除历史 `fa-` 前缀） |
| `008_api_tokens.sql` | 新增 API / MCP 访问令牌表 `api_tokens`（哈希、角色、过期时间、最近使用时间） |
| `009_token_revoked_at.sql` | 为 `api_tokens` 新增 `revoked_at` 吊销时间字段，支持吊销保留记录 |
| `010_evolution_works.sql` | 新增模型进化史作品表 `evolution_works`（作品元数据 + 单文件 HTML 正文），并迁入原静态作品种子数据 |
| `011_image_host.sql` | 新增图床配置单例表 `image_host_config`（提供商 + JSON 配置） |
| `012_evolution_cover.sql` | 为 `evolution_works` 新增 `cover_image` 封面字段，并为原静态种子作品回填首屏封面路径 |
| `013_evolution_slug.sql` | 为 `evolution_works` 新增唯一 `slug` 访问标识，并按作品原文件名回填种子 slug |
| `014_evolution_seed_background.sql` | 将原静态种子作品的 `description` 更新为创作背景说明（替代原作品内容描述） |
| `015_clear_legacy_media_defaults.sql` | 清理文章/专题/友链中旧 Django 默认封面与 Logo 路径（改为空字符串，由前端 CSS 占位展示） |
| `016_brand_logo_friend_link.sql` | 将本站 TendCode 友链 Logo 从旧图片更新为 `/static/blog/img/brand-logo.png` |
| `017_navigation.sql` | 新增导航页面分类表 `nav_categories` 与站点表 `nav_links`（分类与站点都支持排序、显隐；站点支持常用推荐、图标、简介与分类外键约束） |
| `018_agent_feedback.sql` | 新增 Agent 问题反馈表 `agent_feedback`（分类/优先级/工具/标题/详情/建议/状态/处理备注、提交人与凭据/客户端/IP/平台版本快照、可选幂等键及索引）与通用审计表 `audit_logs`（全站管理操作资源类型/动作/摘要/操作者与凭据快照，不保存敏感值） |
| `019_article_prompts_and_audit.sql` | 新增写作提示词表 `article_prompts`（名称、唯一 slug、描述、完整正文、启用状态、排序、时间）及索引；为 `audit_logs` 增加 `(resource_type, created_at)` 与 `(action, created_at)` 查询索引 |

---

## 2. 实体关系总览

```
users (1) ──< articles (author_id, ON DELETE SET NULL)
categories (1) ──< articles
topics (1) ──< articles (topic_id, ON DELETE SET NULL)
subjects (1) ──< topics (ON DELETE CASCADE)
articles >──< tags  via article_tags (双向 CASCADE)

articles (1) ──< article_daily_views (ON DELETE CASCADE)
nav_categories (1) ──< nav_links (category_id, ON DELETE RESTRICT)
独立统计表：page_daily_views、daily_visitors、visit_hourly
单例表：about_blog、site_config、image_host_config
独立配置：friend_links、menu_links、nav_categories、nav_links、notes、evolution_works
Agent 反馈：agent_feedback（独立表）；audit_logs（资源类型 + 资源 ID，保留已删除反馈/提示词的删除审计）
写作提示词：article_prompts（slug 唯一，不绑定分类）
全文检索：articles_fts（虚表，content='articles'）
```

---

## 3. 表结构

### 3.1 `users` 管理员账号

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 主键 |
| username | TEXT | NOT NULL UNIQUE | 用户名 |
| password_hash | TEXT | NOT NULL | bcrypt 哈希 |
| is_superuser | INTEGER | NOT NULL DEFAULT 0 | 是否超级管理员 |
| created_at | TEXT | NOT NULL | 创建时间（Asia/Shanghai） |

### 3.2 `categories` 分类

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 主键 |
| name | TEXT | NOT NULL | 分类名称 |
| slug | TEXT | NOT NULL UNIQUE | URL 标识 |
| description | TEXT | NOT NULL DEFAULT '' | 描述 |
| created_at / updated_at | TEXT | NOT NULL | 时间 |

### 3.3 `tags` 标签

字段同 `categories`：`id`、`name`、`slug`（UNIQUE）、`description`、`created_at`、`updated_at`。

### 3.4 `subjects` 专题

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 主键（对外 `/subject/<id>/`） |
| name | TEXT | NOT NULL | 专题名称 |
| description | TEXT | NOT NULL DEFAULT '' | 简介 |
| sort_order | INTEGER | NOT NULL DEFAULT 99 | 排序值，越小越靠前 |
| cover_image | TEXT | NOT NULL DEFAULT 'subject/default/default.png' | 封面图（空表示无封面；旧默认图已由迁移 015 清理） |
| created_at / updated_at | TEXT | NOT NULL | 时间 |

> 原 `status` 字段已由迁移 005 删除。

### 3.5 `topics` 主题

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 主键 |
| name | TEXT | NOT NULL | 主题名称 |
| subject_id | INTEGER | NOT NULL REFERENCES subjects(id) ON DELETE CASCADE | 所属专题 |
| sort_order | INTEGER | NOT NULL DEFAULT 99 | 排序值 |
| created_at / updated_at | TEXT | NOT NULL | 时间 |

索引：`idx_topics_subject(subject_id, sort_order)`。

### 3.6 `articles` 文章

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 主键 |
| author_id | INTEGER | REFERENCES users(id) ON DELETE SET NULL | 作者 |
| title | TEXT | NOT NULL | 标题 |
| summary | TEXT | NOT NULL DEFAULT '' | 摘要（留空时由正文提取） |
| body | TEXT | NOT NULL | Markdown 正文 |
| img_link | TEXT | NOT NULL DEFAULT 'article/default/default.png' | 封面图路径/URL（约定 5:3，推荐 500×300；空表示无封面，旧默认图已由迁移 015 清理） |
| created_at / updated_at | TEXT | NOT NULL | 时间（首次发布时刷新 created_at） |
| views | INTEGER | NOT NULL DEFAULT 0 | 累计阅读量（统计批次异步累加） |
| slug | TEXT | NOT NULL UNIQUE | URL 标识 |
| is_top | INTEGER | NOT NULL DEFAULT 0 | 是否置顶 |
| is_publish | INTEGER | NOT NULL DEFAULT 1 | 是否发布（0 草稿） |
| category_id | INTEGER | NOT NULL REFERENCES categories(id) ON DELETE RESTRICT | 分类 |
| topic_id | INTEGER | REFERENCES topics(id) ON DELETE SET NULL | 所属主题（专题文章） |
| topic_order | INTEGER | 可空 | 专题内排序 |
| topic_short_title | TEXT | 可空 | 专题内短标题 |

索引：`idx_articles_publish_created(is_publish, is_top, created_at)`、`idx_articles_category(category_id)`、`idx_articles_topic(topic_id)`。

### 3.7 `article_tags` 文章标签关联

| 字段 | 类型 | 约束 |
|------|------|------|
| article_id | INTEGER | NOT NULL REFERENCES articles(id) ON DELETE CASCADE |
| tag_id | INTEGER | NOT NULL REFERENCES tags(id) ON DELETE CASCADE |

联合主键 `(article_id, tag_id)`；索引 `idx_article_tags_tag(tag_id)`。

### 3.8 `notes` 便签笔记

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 主键 |
| title | TEXT | NOT NULL | 标题 |
| content | TEXT | NOT NULL | Markdown 内容 |
| tags | TEXT | NOT NULL DEFAULT '' | 英文逗号分隔标签 |
| is_publish | INTEGER | NOT NULL DEFAULT 1 | 是否发布 |
| created_at / updated_at | TEXT | NOT NULL | 时间 |

### 3.9 `friend_links` 友情链接

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 主键 |
| name | TEXT | NOT NULL | 站点名称 |
| description | TEXT | NOT NULL DEFAULT '' | 描述 |
| link | TEXT | NOT NULL | 站点链接 |
| logo | TEXT | NOT NULL DEFAULT 'friend/default/default.png' | Logo（空表示无 Logo，旧默认图已由迁移 015 清理；本站 TendCode 友链由迁移 016 指向 `/static/blog/img/brand-logo.png`） |
| created_at | TEXT | NOT NULL | 创建时间 |
| is_active | INTEGER | NOT NULL DEFAULT 1 | 是否启用（在线申请写入 0 待审核） |
| is_show | INTEGER | NOT NULL DEFAULT 1 | 是否正常展示（0 为隐藏/失联） |
| not_show_reason | TEXT | NOT NULL DEFAULT '' | 隐藏原因 |

### 3.10 `about_blog` 关于页面

| 字段 | 类型 | 约束 |
|------|------|------|
| id | INTEGER | PK AUTOINCREMENT |
| body | TEXT | NOT NULL（Markdown） |
| created_at / updated_at | TEXT | NOT NULL |

### 3.11 `site_config` 站点配置单例

| 字段 | 类型 | 约束 |
|------|------|------|
| id | INTEGER | PK CHECK (id = 1) |
| config_data | TEXT | NOT NULL（JSON 对象字符串；可保存 `site_article_guidelines` 文章写作规范 Agent Prompt 覆盖值，默认值由代码内置提供） |

### 3.12 `menu_links` 个人外链

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 主键 |
| name | TEXT | NOT NULL | 名称 |
| icon | TEXT | NOT NULL DEFAULT '' | 图标键（Ant Design 图标映射名，如 github/link/global/code/home/book/star/cloud/tool） |
| link | TEXT | NOT NULL DEFAULT '' | 跳转链接 |
| title | TEXT | NOT NULL DEFAULT '' | 悬停提示 |
| active | INTEGER | NOT NULL DEFAULT 1 | 是否启用 |
| sort_order | INTEGER | NOT NULL DEFAULT 99 | 排序值 |

### 3.13 访问统计表

| 表 | 字段 | 主键/索引 | 说明 |
|----|------|-----------|------|
| `article_daily_views` | `date TEXT`, `article_id INTEGER REFERENCES articles(id) ON DELETE CASCADE`, `views INTEGER NOT NULL DEFAULT 0` | PK `(date, article_id)` | 每日文章阅读数（昨日热榜与区间统计） |
| `page_daily_views` | `date TEXT`, `page TEXT`, `views INTEGER NOT NULL DEFAULT 0` | PK `(date, page)`；索引 `idx_page_daily_views_date(date)` | 每日页面浏览量（按归一化页面键） |
| `daily_visitors` | `date TEXT`, `visitor_id TEXT` | PK `(date, visitor_id)`；索引 `idx_daily_visitors_date(date)` | 每日独立访客（UV 去重） |
| `visit_hourly` | `date TEXT`, `hour INTEGER`, `views INTEGER NOT NULL DEFAULT 0` | PK `(date, hour)` | 每小时 PV（文章 + 页面） |

> 统计写入由后台 worker 按 500ms / 128 条事件批量聚合并单事务提交；日期与小时均为 Asia/Shanghai 时区。

### 3.14 `api_tokens` 访问令牌

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 主键 |
| name | TEXT | NOT NULL | 令牌名称 |
| token_hash | TEXT | NOT NULL UNIQUE | 令牌明文的 SHA-256 十六进制哈希（不保存明文） |
| token_prefix | TEXT | NOT NULL | 令牌前缀（展示识别用） |
| role | TEXT | NOT NULL DEFAULT 'readonly' CHECK (role IN ('readonly','admin')) | 角色：只读 / 管理 |
| expires_at | TEXT | 可空 | 过期时间（Asia/Shanghai `YYYY-MM-DD HH:mm:ss`），空表示永不过期 |
| revoked_at | TEXT | 可空 | 吊销时间（Asia/Shanghai `YYYY-MM-DD HH:mm:ss`）；非空表示已吊销，令牌立即失效但记录保留 |
| created_at | TEXT | NOT NULL | 创建时间 |
| last_used_at | TEXT | 可空 | 最近使用时间（按分钟节流更新）；轮换时清空 |

索引：`idx_api_tokens_role(role)`；`token_hash` 唯一索引用于鉴权查询。

### 3.15 `evolution_works` 模型进化史作品

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 主键（后台管理记录 ID） |
| slug | TEXT | NOT NULL UNIQUE | 前台访问标识（`/evolution/{slug}/`，默认取作品原文件名去掉扩展名、小写，仅小写字母/数字/点/横线/下划线，最长 120） |
| title | TEXT | NOT NULL | 作品标题，≤10 个中文长度（英文字母按 0.5 计） |
| work_date | TEXT | NOT NULL | 作品日期 `YYYY-MM-DD` |
| platform | TEXT | NOT NULL DEFAULT '' | 输出平台 |
| model | TEXT | NOT NULL DEFAULT '' | 输出模型 |
| description | TEXT | NOT NULL DEFAULT '' | 创作背景：为什么创建该作品（不是画面描述），≤80 个中文长度（英文字母按 0.5 计） |
| event_title | TEXT | NOT NULL DEFAULT '' | 事件标题（可选），≤20 个中文长度；需与 `event_date` 成对填写 |
| event_date | TEXT | NOT NULL DEFAULT '' | 事件日期（可选）`YYYY-MM-DD` |
| cover_image | TEXT | NOT NULL DEFAULT '' | 作品封面图 URL/路径（必填；首屏 SVG 一屏封面，列表按 16:10 完整展示） |
| artifact_filename | TEXT | NOT NULL DEFAULT '' | 上传的作品 HTML 文件名（仅 `.html` / `.htm`） |
| artifact_html | TEXT | NOT NULL | 单文件 HTML 作品完整内容（≤5MB），由 `/evolution/{slug}/` 以 CSP sandbox 返回 |
| created_at | TEXT | NOT NULL | 创建时间 |
| updated_at | TEXT | NOT NULL | 更新时间 |

索引：`idx_evolution_works_date(work_date DESC, id DESC)`、唯一索引 `idx_evolution_works_slug(slug)`。长度校验在应用层通过 `store.TextUnits` 完成（ASCII 计 0.5、非 ASCII 计 1）；迁移 010 包含原静态作品种子数据，迁移 012 新增 `cover_image` 字段并回填种子封面，迁移 013 新增唯一 `slug` 并回填种子 slug。

### 3.16 `image_host_config` 图床配置单例

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK CHECK (id = 1) | 单例行 |
| provider | TEXT | NOT NULL DEFAULT 'local' | 图床提供商：`local` / `s3` / `github` / `custom` |
| config_data | TEXT | NOT NULL DEFAULT '{}' | 提供商配置 JSON 字符串（S3 的 secret_key、GitHub 的 token、custom 的 headers 等敏感字段读取接口会脱敏） |
| updated_at | TEXT | NOT NULL | 最后更新时间 |

默认无记录时视为 `local`（本地 `media/` 存储）。`POST /api/v1/admin/upload` 与 MCP `upload_image` 按当前配置上传并返回直接 URL 与 Markdown 链接。

### 3.17 `articles_fts` 全文检索

```sql
CREATE VIRTUAL TABLE articles_fts USING fts5(
    title, body, summary,
    content='articles', content_rowid='id',
    tokenize='trigram'
);
```

触发器 `articles_fts_ai`（INSERT）、`articles_fts_ad`（DELETE）、`articles_fts_au`（UPDATE OF title, body, summary）保持索引与 `articles` 同步。

### 3.18 `nav_categories` 导航分类

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 分类 ID |
| name | TEXT | NOT NULL | 分类名称 |
| color | TEXT | NOT NULL DEFAULT '#38bdf8' | 分类标记颜色（`#RRGGBB`） |
| description | TEXT | NOT NULL DEFAULT '' | 分类描述 |
| sort_order | INTEGER | NOT NULL DEFAULT 99 | 排序值，越小越靠前 |
| is_show | INTEGER | NOT NULL DEFAULT 1 | 是否在前台展示 |
| created_at | TEXT | NOT NULL | 创建时间 |
| updated_at | TEXT | NOT NULL | 更新时间 |

### 3.19 `nav_links` 导航站点

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 站点 ID |
| category_id | INTEGER | NOT NULL REFERENCES nav_categories(id) ON DELETE RESTRICT | 所属分类 |
| name | TEXT | NOT NULL | 站点名称 |
| url | TEXT | NOT NULL | 站点链接（校验 http:// 或 https://） |
| icon | TEXT | NOT NULL DEFAULT '' | 站点图标 URL/路径；空时前台使用名称缩写与主题色图标 |
| description | TEXT | NOT NULL DEFAULT '' | 站点简介 |
| is_pinned | INTEGER | NOT NULL DEFAULT 0 | 是否加入常用推荐 |
| is_show | INTEGER | NOT NULL DEFAULT 1 | 是否在前台展示 |
| sort_order | INTEGER | NOT NULL DEFAULT 99 | 分类内排序值，越小越靠前 |
| created_at | TEXT | NOT NULL | 创建时间 |
| updated_at | TEXT | NOT NULL | 更新时间 |

索引：`idx_nav_links_category(category_id, sort_order, id)`、`idx_nav_links_show(is_show, is_pinned)`。公开接口 `GET /api/v1/navigation` 仅返回启用分类及其启用站点，并跳过没有启用站点的分类。

### 3.20 `agent_feedback` Agent 问题反馈

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 反馈 ID（返回给 Agent 与管理端） |
| category | TEXT | NOT NULL CHECK | 分类：`description_mismatch` 描述不符、`param_ambiguity` 参数歧义、`error_unclear` 错误信息不清、`capability_missing` 能力缺失、`runtime_error` 运行时报错、`other` 其他（需在 `detail` 说明） |
| priority | TEXT | NOT NULL DEFAULT 'medium' CHECK | 优先级/严重度：`low` 低、`medium` 中、`high` 高 |
| tool_name | TEXT | NOT NULL DEFAULT '' | 涉及工具名（平台级反馈可为空） |
| title | TEXT | NOT NULL | 问题标题（≤80 个 Unicode 字符） |
| detail | TEXT | NOT NULL | 问题详情（≤2000 个 Unicode 字符） |
| suggestion | TEXT | NOT NULL DEFAULT '' | 改进建议（≤1000 个 Unicode 字符） |
| status | TEXT | NOT NULL DEFAULT 'open' CHECK | 处理状态：`open` 待处理、`in_progress` 处理中、`resolved` 已解决、`ignored` 已忽略 |
| resolution_note | TEXT | NOT NULL DEFAULT '' | 处理备注/回复（≤2000 个 Unicode 字符） |
| submitter_user_id / submitter_username / submitter_role | INTEGER / TEXT | NOT NULL | 提交时的用户与角色快照 |
| token_id / token_name / token_prefix / token_role | INTEGER / TEXT | NOT NULL | 提交凭据快照（非令牌调用为 0/空） |
| client_name / client_version / client_user_agent | TEXT | NOT NULL DEFAULT '' | 客户端快照（来自请求头/User-Agent；Agent 查询视图不返回） |
| client_ip | TEXT | NOT NULL DEFAULT '' | 请求 IP 快照（支持反向代理头，仅管理端可见） |
| platform_version | TEXT | NOT NULL DEFAULT '' | 提交时平台版本快照 |
| idempotency_key | TEXT | NOT NULL DEFAULT '' | 可选幂等键；同一 `token_id` 下非空值唯一（部分唯一索引 `idx_agent_feedback_idempotency`） |
| created_at / updated_at | TEXT | NOT NULL | 创建/更新时间（Asia/Shanghai） |

索引：`idx_agent_feedback_filters(status, category, priority, created_at)`、`idx_agent_feedback_tool(tool_name)`；内容校验在 `internal/store/feedback.go` 按 Unicode 字符数执行，并拦截访问令牌/私钥等明显敏感值。Agent 查询在应用层生成安全视图（仅含问题内容、状态、处理备注、`is_mine` 与时间），管理端返回完整上下文。

### 3.21 `audit_logs` 通用业务审计

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 审计 ID |
| resource_type | TEXT | NOT NULL | 资源类型：`article`/`category`/`tag`/`subject`/`topic`/`note`/`friend_link`/`menu_link`/`nav_category`/`nav_link`/`evolution_work`/`article_prompt`/`feedback`/`about`/`site_config`/`image_host`/`image`/`token`/`auth`/`audit` |
| resource_id | INTEGER | NOT NULL | 资源 ID（反馈删除后审计仍保留） |
| action | TEXT | NOT NULL | 动作：`create`、`update`、`delete`、`rotate`、`revoke`、`upload`、`change_password`、`cleanup` |
| summary | TEXT | NOT NULL DEFAULT '' | 可读摘要（资源标签/ID/名称或标题、动作等；不写入正文、反馈详情、密码、密钥或令牌明文） |
| actor_user_id / actor_username / actor_role | INTEGER / TEXT | NOT NULL | 操作者快照 |
| token_id / token_name / token_prefix | INTEGER / TEXT | NOT NULL | 操作凭据快照（后台 Cookie 会话为 0/空） |
| created_at | TEXT | NOT NULL | 审计时间 |

索引：`idx_audit_logs_resource(resource_type, resource_id)`、`idx_audit_logs_created_at(created_at)`（迁移 019 补充 `(resource_type, created_at)` 与 `(action, created_at)` 查询索引）。除问题反馈状态更新/删除、写作提示词 CRUD 在事务内写入及审计清理独立写入外，其余管理 REST 与 MCP 写入由服务层钩子在成功后记录审计；批量删除反馈按每条被删记录写入独立删除审计。

### 3.22 `article_prompts` 写作提示词

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 提示词 ID |
| name | TEXT | NOT NULL | 提示词名称，≤80 个 Unicode 字符 |
| slug | TEXT | NOT NULL UNIQUE | Agent 精确读取标识，仅小写字母/数字/连字符，≤120 字符 |
| description | TEXT | NOT NULL DEFAULT '' | 用途与适用场景说明，≤500 个 Unicode 字符 |
| content | TEXT | NOT NULL | 完整自包含创作提示词正文，≤100000 个 Unicode 字符 |
| is_enabled | INTEGER | NOT NULL DEFAULT 1 | 是否启用 |
| sort_order | INTEGER | NOT NULL DEFAULT 99 | 排序值，越小越靠前 |
| created_at | TEXT | NOT NULL | 创建时间 |
| updated_at | TEXT | NOT NULL | 更新时间 |

索引：`idx_article_prompts_enabled_sort(is_enabled, sort_order, id)`。不绑定分类；创建/更新/删除写入 `audit_logs`（resource_type=`article_prompt`，摘要记录名称、slug 与变更字段，不记录提示词正文）。

---

## 4. 数据迁移

旧数据导入脚本 `tools/import_legacy_mysql.py`：通过 `mysql --batch --raw` 读取旧库并写入 SQLite，仅导入保留数据（文章、分类、标签、专题、主题、文章标签、便签、友链、关于页、站点配置、个人外链），保留原 ID/slug/时间/阅读量/发布状态；导入后重建 FTS 索引。旧评论、用户、工具、项目、轮播、关键词等不导入。
