# Go + SQLite 重构记录

日期：2026-12-19
分支：`refactor/go-sqlite`（基于 `latest`，旧 Django 代码暂留作对照）

## 1. 确认后的需求边界

1. **运行时**：Go 单进程；前端用 Vue 3 + Vite 开发，构建产物 embed 进 Go 二进制；全站 Vue SPA，Go 提供 JSON API。
2. **数据库**：SQLite（WAL），不再使用 MySQL / Redis / Celery；搜索使用 SQLite FTS5 trigram。
3. **功能范围**：只保留博客功能，评论、用户注册/OAuth/通知全部砍掉（仅保留管理员本地登录）。
   - 保留：文章/分类/标签、专题-主题-文章、首页（三列推荐位）/归档/搜索/标签云、关于、友链展示+后台+在线申请、便签笔记、在线工具（7 个纯前端工具）、模型进化史（静态作品 + 筛选列表）、RSS/Sitemap/robots、统一后台 `/admin/`。
   - 砍掉：评论、用户系统/OAuth/通知、导航网站、简历、流程图、端口大全、脚本分享、FeedHub/RSSHub 聚合、运动看板、时间线、打赏、项目页、`/console/`、死链页面、百度推送、友链自动巡检；首页轮播与专题状态字段已移除。
4. **视觉**：保留原页面排版结构（普通文章详情单栏，专题文章详情左专题目录 + 中正文 + 右大纲三栏，列表 + 侧边栏、专题卡片网格、归档时间线等），样式不再沿用旧 v1 实现，重写为专业 CSS 设计系统，支持明暗主题与响应式。
5. **接口**：重写所有资源的 REST API（`/api/v1`）；全部资源的 MCP 管理接口放到重构尾期实现。
6. **迁移**：数据迁移在重构完成后单独执行；保留原 ID/slug/媒体文件路径。

## 2. 技术选型

| 层 | 选型 |
|----|------|
| Go | 1.27.5（brew 升级到最新稳定版） |
| HTTP | Gin（成熟 Go Web 框架，处理路由/中间件；handler 仍复用 http.HandlerFunc，通过适配层注入 Gin 路径参数） |
| SQLite | `modernc.org/sqlite`（纯 Go，无 CGO），WAL + busy_timeout + foreign_keys |
| Markdown | `goldmark` + GFM + Footnote + DefinitionList + Linkify；自定义 `::: primary` 提示块、`::: code-group`/`::: code-item` 代码分组、`icon:xxx`、Mermaid、表格横向滚动容器、TOC |
| 代码高亮 | Chroma（class 输出兼容原有 `monokai-3.css` 的 `.codehilite .k` 等选择器） |
| 公共前台 | Vue 3 + Vite 5 + Vue Router 4（History 模式）；不再依赖 Bootstrap，样式重写为 `web/src/styles/public.css` 现代设计系统（CSS 变量 + 明暗主题 + 响应式），统一使用 Ant Design 图标（`@ant-design/icons-vue` 封装为 `AppIcon`，Markdown `icon:xxx` 输出内联 SVG）与 `monokai-3.css` 代码配色 |
| 管理后台 | 独立 `admin/` 子工程：React 18 + Vite 5 + Ant Design 5 + `@ant-design/pro-components`（ProLayout/ProTable/PageContainer），Ant Design Pro 风格；Vite `base=/admin/`，构建产物 embed 进 Go 二进制，与公共前台完全分离 |
| 鉴权 | 单管理员账号（bcrypt 密码），HMAC-SHA256 签名 HttpOnly Cookie（30 天） |
| 浏览量 | 访客 Cookie + 进程内 30 分钟去重表；UA 黑名单过滤；管理员不计入；写入 `articles.views` 与 `article_daily_views`（昨日热榜） |
| 搜索 | FTS5 trigram 子串召回 + 逐词 LIKE 过滤；<3 字词直接 LIKE；标题/摘要服务端安全高亮 |

## 3. 目录结构

```
main.go                         # 入口：embed web/dist，启动 HTTP 服务
internal/config/                # 环境变量 + .env 读取
internal/database/              # SQLite 打开/迁移；migrations/001_init.sql 内嵌
internal/markdown/              # Markdown 渲染（含测试）
internal/store/                 # 数据模型/查询（articles/taxonomy/misc）
internal/server/                # 路由、公开与后台 API、鉴权、SEO、SPA/媒体托管
web/                            # Vue 3 公共前台 SPA
admin/                          # React + Ant Design Pro 独立管理后台
tools/import_legacy_mysql.py    # 旧库迁移脚本
```

## 4. 路由与页面

公开 SPA 路由保持旧站 URL：

- `/`、`/article/:slug/`、`/subject/article/:slug/`
- `/subject/`、`/subject/:id/`、`/category/:slug/`、`/tags/`、`/tag/:slug/`
- `/archive/`、`/search/?q=`、`/friend/`、`/friend/add/`、`/about/`、`/note/`
- `/tool/`、`/tool/:slug/`（regex、markdown-editor、tax、interest-rate、base64、json2yaml、timestamp）
- `/evolution/`（模型/系列筛选）、`/evolution/:slug/`（Go 直接返回沙箱化单文件 HTML 作品）
- `/feed/`、`/sitemap.xml`、`/robots.txt`、`/media/*` 由 Go 直接提供
- 后台：`/admin/login`、`/admin/`（总览）、`/admin/articles`、`/admin/articles/new|:id/edit` 及各资源 CRUD 页面

旧文章有 topic 时 `/article/:slug/` 自动跳到 `/subject/article/:slug/`，非专题文章反向跳回，与旧行为一致。

## 5. REST API 清单

公开：

- `GET /api/v1/site/config`
- `GET /api/v1/site/sidebar`（统计、分类、标签、昨日热榜）
- `GET /api/v1/articles?page=&page_size=&sort=top|time|views&category_id=&tag_id=&subject_id=&topic_id=`
- `GET /api/v1/articles/{slug}?track=1`（返回渲染后 HTML、TOC、前后篇、专题目录树）
- `GET /api/v1/archive`、`GET /api/v1/search?q=`
- `GET /api/v1/categories` / `GET /api/v1/categories/{slug}`
- `GET /api/v1/tags` / `GET /api/v1/tags/{slug}`
- `GET /api/v1/subjects` / `GET /api/v1/subjects/{id}`
- `GET /api/v1/topics?subject_id=`
- `GET /api/v1/notes`
- `GET /api/v1/menu-links`
- `GET /api/v1/friend-links`（含失联/隐藏列表）、`POST /api/v1/friend-links/apply`
- `GET /api/v1/about`

管理（登录 Cookie）：

- `POST /api/v1/admin/login`、`POST /api/v1/admin/logout`、`GET /api/v1/admin/me`
- `GET /api/v1/admin/dashboard`
- `POST /api/v1/admin/markdown/preview`、`POST /api/v1/admin/upload`
- CRUD：`admin/articles`（含 `GET /admin/articles/{id}` 原始字段用于编辑）、`categories`、`tags`、`subjects`、`topics`、`notes`、`friend-links`、`menu-links`
- 单例：`GET/PUT /api/v1/admin/about`、`GET/PUT /api/v1/admin/site-config`

## 6. 数据迁移脚本

`tools/import_legacy_mysql.py`：

- 通过 `mysql --batch --raw` + `JSON_OBJECT(...)` 读取旧库，支持正文换行/引号等任意字符。
- 导入保留表：categories、tags、subjects、topics、articles、article_tags、notes、friend_links、about_blog、site_config、menu_links（文章关键词属性已按需求移除，不导入 keywords/article_keywords）。
- 保留原主键 ID、slug、时间、views、置顶/发布状态；专题 ID 不变，保证 `/subject/<pk>/` URL 可用。
- 导入后执行 `INSERT INTO articles_fts(articles_fts) VALUES('rebuild')` 重建全文索引。
- 媒体文件直接复用旧 `media/` 目录（迁移时拷贝）；旧数据里 `/cdn/...` 的图片路径保持不变，由部署侧/媒体目录承接。

本地实测（2026-12-19，旧库 100 篇文章 / 18 分类 / 74 标签 / 17 专题 / 45 主题 / 7 便签 / 25 友链）：导入成功，首页、详情、专题三栏、搜索、归档、便签、友链页面渲染正常。

## 7. 尾期待办

- **MCP 管理接口**：在资源 API 之上提供 MCP Server（建议 `/mcp` JSON-RPC 或 stdio 子命令），工具覆盖全部资源（articles/categories/tags/subjects/topics/notes/friend-links/menu-links/about/site-config 的 list/get/create/update/delete）以及 image upload、markdown preview；复用 `internal/store`，直接调用服务层避免 HTTP 自调用。
- 管理后台密码修改、登录限流等安全增强。
- 清理旧 Django 代码与依赖（需确认迁移完成、线上切换后）。
- 可选：生产部署 Dockerfile / systemd 示例与 Caddy/Nginx 反代文档。
