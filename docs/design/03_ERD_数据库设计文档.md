# 数据库设计文档（ERD）

> **项目名称**：izone（TendCode 个人博客）
> **数据库**：SQLite 3（`modernc.org/sqlite`，WAL 模式）
> **最后更新**：2026-12-19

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

---

## 2. 实体关系总览

```
users (1) ──< articles (author_id, ON DELETE SET NULL)
categories (1) ──< articles
topics (1) ──< articles (topic_id, ON DELETE SET NULL)
subjects (1) ──< topics (ON DELETE CASCADE)
articles >──< tags  via article_tags (双向 CASCADE)

articles (1) ──< article_daily_views (ON DELETE CASCADE)
独立统计表：page_daily_views、daily_visitors、visit_hourly
单例表：about_blog、site_config
独立配置：friend_links、menu_links、notes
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
| cover_image | TEXT | NOT NULL DEFAULT 'subject/default/default.png' | 封面图 |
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
| img_link | TEXT | NOT NULL DEFAULT 'article/default/default.png' | 封面图路径/URL（约定 5:3） |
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
| logo | TEXT | NOT NULL DEFAULT 'friend/default/default.png' | Logo |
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
| config_data | TEXT | NOT NULL（JSON 对象字符串） |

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

### 3.15 `articles_fts` 全文检索

```sql
CREATE VIRTUAL TABLE articles_fts USING fts5(
    title, body, summary,
    content='articles', content_rowid='id',
    tokenize='trigram'
);
```

触发器 `articles_fts_ai`（INSERT）、`articles_fts_ad`（DELETE）、`articles_fts_au`（UPDATE OF title, body, summary）保持索引与 `articles` 同步。

---

## 4. 数据迁移

旧数据导入脚本 `tools/import_legacy_mysql.py`：通过 `mysql --batch --raw` 读取旧库并写入 SQLite，仅导入保留数据（文章、分类、标签、专题、主题、文章标签、便签、友链、关于页、站点配置、个人外链），保留原 ID/slug/时间/阅读量/发布状态；导入后重建 FTS 索引。旧评论、用户、工具、项目、轮播、关键词等不导入。
