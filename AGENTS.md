# AGENTS.md

> izone 博客项目的代理工作指南。**只包含项目本身的内容**；运维/环境信息（服务器地址、SSH 访问、部署命令、本地路径、密钥、端口等）属于敏感信息，只存放在本地持久记忆里，**禁止写入本文件**。

## 项目概览

izone 是一个基于 **Go 单进程 + SQLite + Vue 3 公共前台 + React 独立管理后台** 的个人博客系统。最终运行时只有一个 Go 可执行文件（Gin + `modernc.org/sqlite`，无需 CGO），前端构建产物 embed 进二进制。

- 公共前台：`web/`，Vue 3 + Vite + Vue Router（History 模式），`@ant-design/icons-vue` 统一图标
- 管理后台：`admin/`，React 18 + Vite + Ant Design 5 + ProComponents，`base=/admin/`，路由懒加载 + 手动拆包
- 后端：`main.go` + `internal/`，Gin 路由，SQLite WAL + FTS5 trigram，内嵌 SQL 迁移
- 旧 Django/Python 代码已清理，不要重新引入 Django、MySQL、Redis、Celery 依赖

## 本地开发

```bash
make build                 # cd web && npm ci && npm run build; cd admin && ...; go build -o bin/izone .
make test                  # go test ./...
make vet                   # go vet ./...
make fmt                   # gofmt -w main.go internal
./bin/izone                # 运行（首次启动自动建表并创建管理员）
```

分离调试：终端 1 `go run .`（:8000）；终端 2 `cd web && npm run dev`（:5173，代理 /api /media /feed）；终端 3 `cd admin && npm run dev`（:5174，base `/admin/`）。

配置从环境变量或根目录 `.env` 读取，参考 `.env.example`。新增环境变量时同步更新 `internal/config/config.go`、`.env.example`、README 与环境变量文档。

## 架构与关键约定

### 目录结构

- `main.go`：embed `web/dist`、`admin/dist`；启动 HTTP 服务；收到 SIGINT/SIGTERM 优雅关闭并刷新统计 worker。
- `internal/database/migrations/`：内嵌 SQL 迁移，按文件名顺序执行；不要修改已应用迁移，新增迁移文件并在 `docs/design/03_ERD_数据库设计文档.md` 记录。
- `internal/store/`：全部数据模型与 SQL；写操作优先用 `withTx` 事务。
- `internal/server/`：Gin 路由、公开/管理 API、鉴权、SEO、MCP、接口文档元数据、上传、统计队列、模型进化史作品路由。
- `web/src/`：公共前台；样式集中在 `web/src/styles/public.css`（CSS 变量 + 明暗主题 + 响应式）。
- `admin/src/`：管理后台；通用资源管理页用 `CrudPage.jsx` + `crudConfigs.js`。

### 关键约定

- **品牌标识**：站点 Logo 为「笔尖 T」徽记（午夜墨蓝渐变 `#1e3a8a → #172554 → #020617`，无括号，图形放大 116%，白色 T 竖笔为钢笔笔尖），公共导航在 `web/src/components/BrandMark.vue`、管理后台在 `admin/src/components/BrandMark.jsx` 复用；favicon 静态资源在 `web/public/static/blog/img/{favicon.svg,favicon.ico,apple-touch-icon.png,brand-logo.png}`，本站 TendCode 友链 Logo 由迁移 016 指向 `/static/blog/img/brand-logo.png`，不要恢复旧 Docker 鲸鱼图或另画不同版本。
- **文章封面图**：统一按 **5:3** 比例输出（推荐尺寸 **500×300**）。前台文章列表/推荐卡片容器与后台封面预览均使用 5:3；新增展示位置必须遵守该比例。无封面或图片加载失败时显示样式化占位，不要恢复旧 `default.png`/`blog.png`/`404.png` 位图；404 与各类空状态统一使用 `web/src/components/EmptyState.vue`。
- **图标**：统一使用 Ant Design 图标体系。公共前台通过 `web/src/components/AppIcon.vue` 封装 `@ant-design/icons-vue`；Markdown 的 `icon:xxx` 通过 `internal/markdown/icons_data.go` 输出内联 SVG（不要恢复 Font Awesome 字体/CSS）。
- **主题**：公共前台与管理后台统一使用 localStorage key `izone_theme`（`light|dark|system`），CSS 通过 `html[data-theme]` 切换；新增组件颜色使用 CSS 变量。
- **响应式**：同一套前端适配桌面/平板/手机。当前导航在 `<1200px` 折叠为菜单，`<=720px` 使用底部标签栏（首页/专题/便签/模型/更多）与安全区适配；页面布局在 `<=1024/960/720/520px` 调整；修改 UI 后需在 Mac（1440×900）、iPad（1024×768 / 768×1024）、iPhone（390×844）视口验证无横向溢出。公共前台样式集中在 `public.css`（`styles/app.css` 等遗留样式不得恢复）。
- **Markdown**：渲染在 `internal/markdown/markdown.go`；支持提示块、代码分组、Mermaid、表格滚动、任务列表、TOC、`icon:xxx`；文章渲染缓存使用独立锁。
- **导航页面**：`nav_categories` / `nav_links` 两表（迁移 017），公开接口 `GET /api/v1/navigation` 返回按分类分组的启用站点；后台「其他内容 → 导航页面」页面（`/admin/nav`）默认展示模式（与前台 `/nav/` 一致，按分类/站点显隐与排序实时预览），可切换管理模式与 `/api/v1/admin/nav-categories`、`/api/v1/admin/nav-links` 支持分类/站点 CRUD、排序、显隐与常用推荐；前台 `/nav/` 为跟随站点主题的 Launchpad 风格并支持搜索与分类筛选；站点配置 `site_nav_enabled`（默认 true）控制前台导航是否启用：关闭后前台菜单不显示「导航」且 `/nav/` 页面显示「当前页面未开放」；仅影响显示层，`/api/v1/navigation` 数据接口与后台管理不受影响；MCP `navigation` 分类包含 10 个工具。
- **Agent 问题反馈**：`agent_feedback` / `audit_logs`（迁移 `018_agent_feedback.sql`）；MCP 提供 `get_overview` 与 `feedback` 分类 5 个工具（`list_feedback` / `get_feedback` / `submit_feedback` / `update_feedback` / `delete_feedback`），所有有效令牌可查询、获取与提交反馈（`submit_feedback` 为写入工具但放行只读令牌，提交支持分类/优先级/Unicode 字符长度校验、敏感值拦截与可选幂等键），仅管理角色可更新处理状态/备注与删除；Agent 查询只返回安全视图，不暴露提交人/凭据/IP/User-Agent，管理后台 `/admin/feedback` 展示完整提交上下文并支持筛选、状态/处理备注更新、单条与批量删除（服务端去重、单次最多 100 条、逐条写入审计）。MCP `tools/call` 成功返回 `content` 文本与 `structuredContent`，错误返回统一 `error {code,message,hint}` 结构，普通工具错误附反馈查重提示；`initialize.instructions` 含推荐工作流、权限边界、目录刷新与问题反馈闭环。
- **写作提示词与审计日志**：`article_prompts`（迁移 `019_article_prompts_and_audit.sql`）存储具体文章创作提示词（名称、唯一 slug、描述、完整自包含正文 content、启用状态、排序、时间戳），不绑定分类；MCP `article_prompts` 分类 5 个工具（`list_article_prompts` / `get_article_prompt` / `create_article_prompt` / `update_article_prompt` / `delete_article_prompt`），所有有效令牌可按列表/按 `slug`/`id` 读取，仅管理角色可增删改（写操作写审计）；管理后台 `/admin/article-prompts` 提供 CRUD。审计日志 `audit_logs` 已在后台 `/admin/audit-logs` 提供筛选分页查询（资源类型/动作/关键词/时间范围）与手动清理（按保留天数或截止日期、dry-run 预览、二次确认，实际删除写入审计清理记录）；站点配置 `audit_log_retention_days` 默认 90 天（0 关闭自动清理），服务启动时及每 24 小时自动清理一次过期审计；审计管理 REST 仅管理角色可用，不开放 MCP 审计工具。管理后台其余写入接口（文章/分类/标签/专题/主题/便签/友链/个人外链/导航分类与站点/模型进化史/关于页面/站点配置/图床/图片上传/访问令牌/管理员密码）在 `requireAuth` 中捕获成功响应写入审计（`internal/server/audit_hooks.go`，摘要按资源查询名称/标题，不记录正文、密码、密钥等敏感内容）；MCP 写入工具在 `handleMCP` 成功调用后按工具映射自动写入审计（问题反馈、写作提示词由 store 事务内自行写审计，不重复记录）；资源类型 20 种（`article`/`category`/`tag`/`subject`/`topic`/`note`/`friend_link`/`menu_link`/`nav_category`/`nav_link`/`evolution_work`/`article_prompt`/`feedback`/`about`/`site_config`/`image_host`/`image`/`token`/`auth`/`audit`），动作 8 种（`create`/`update`/`delete`/`rotate`/`revoke`/`upload`/`change_password`/`cleanup`）；失败请求与只读令牌越权请求不写审计。
- **文章写作规范配置**：站点配置字段 `site_article_guidelines`（`internal/server/article_guidelines_default.md` 代码内置默认值，数据库 `site_config` 保存后覆盖，公开可读，Prompt/Agent 参考规范，用户明确要求优先且不作为服务端门禁）通过 `GET /api/v1/site/article-guidelines` 与 MCP `get_article_guidelines` 暴露；创建/更新文章的相关 REST 文档与 MCP 工具（`create_article` / `update_article` / `initialize.instructions`）必须提示先读取该规范。
- **访问统计**：文章详情仅在 `?track=1` 时统计；非文章页面由前台 `router.js` 上报 `/api/v1/stats/pageview`。请求线程只做校验/30 分钟去重并入队，`analyticsRecorder` 后台 worker 每 500ms 或 128 条事件聚合单事务写入 SQLite；不要改回请求内多次同步写库。区间 UV 用 `COUNT(DISTINCT visitor_id)`；批量写入前会校验文章 ID 避免已删除文章拖垮整批事务，关闭时对尾批重试，统计查询带上日期上界。
- **认证与访问令牌**：管理员后台页面登录使用 bcrypt 密码 + Cookie `izone_admin`（HMAC-SHA256 签名 HttpOnly Cookie，30 天有效，HTTPS 自动 Secure），仅作为后台内部会话。对外 REST 管理接口与 MCP 文档只介绍访问令牌：平台访问令牌存 `api_tokens` 表（迁移 008/009，仅保存 SHA-256 哈希与展示前缀，支持 `expires_at` 过期时间、`revoked_at` 吊销时间、`readonly` 只读与 `admin` 管理两种角色，明文仅在创建或轮换响应返回一次）。支持轮换（原地替换哈希、旧令牌立即失效，已吊销/过期不可轮换）与吊销（记录 `revoked_at`、立即失效但保留记录，可幂等调用或删除）。请求通过 `Authorization: Bearer <token>` 或 `X-API-Token` 鉴权；管理 API 中只读令牌仅允许 GET（`POST /admin/markdown/preview` 为非变更特例放行），写入、令牌管理与图床配置管理需要管理角色；MCP `tools/list` 按令牌角色过滤（只读令牌仅返回只读工具与所有有效令牌可用的 `get_overview`/反馈工具/写作提示词只读工具），`tools/call` 拒绝只读令牌调用未授权写入工具（`submit_feedback` 特例放行、`update_feedback`/`delete_feedback` 需管理角色）。不要再使用环境变量配置 MCP Token。后台修改密码使用 `PUT /api/v1/admin/password` 与 MCP `change_password`（校验当前密码，新密码至少 8 字符/不超过 72 字节且不能与当前密码相同；只读令牌不可调用）。接口文档、MCP 文档与 OpenAPI 中不得出现管理员 Cookie 登录说明。
- **MCP 与文档**：`POST /mcp` 为 HTTP JSON-RPC 2.0（无 SSE）；当前 76 个工具（只读 33 / 写入 43，16 个分类；其中 `submit_feedback` 为写入工具但所有有效令牌可用），工具定义与 `/api/v1/admin/docs/mcp` 文档同源（`internal/server/mcp.go` / `docs.go`），REST 端点文档元数据在 `docs.go`（当前 113 个端点 / 20 个分类，仅访问令牌认证）。管理后台文档页使用 `CapabilityList` 按资源维度分类侧栏 + 能力表格（名称/分类/用途/权限/最低角色）展示，用途列完整换行不省略；新增/修改接口或 MCP 工具时同步更新文档元数据、权限/最低角色字段、`docs/design/04_API_接口文档.md` 与管理后台文档页验证。
- **面向 Agent 的 OpenAPI**：`GET /openapi.json`（及别名 `/api/v1/openapi.json`）由 `internal/server/openapi.go` 从同一份端点清单生成 OpenAPI 3.0.3 JSON，包含全部 113 个操作的路径/参数/requestBody/responses、`security`（管理接口仅 `BearerToken`）、`x-permission`/`x-min-role` 与 `components.schemas` 字段说明；MCP `tools/list` 提供字段级工具 Schema。新增/修改接口时同步维护 `openAPIOperationDetails`/`oaSchemas()` 并运行 `internal/server/openapi_test.go`（校验操作数量、响应说明、请求/响应 Schema 与 `$ref` 可解析）。
- **模型进化史**：作品存储在 SQLite `evolution_works` 表（迁移 010 种子数据 + 012 `cover_image` 封面 + 013 `slug` 字段，含原静态作品种子封面），单文件 HTML 作品正文存 `artifact_html`（≤5MB，上传 .html/.htm）；字段包含 `slug`（前台访问标识，`/evolution/{slug}/`，默认取作品原文件名去掉扩展名、小写、全局唯一，仅允许小写字母/数字/点/横线/下划线，最长 120）、作品标题、作品日期、输出平台、输出模型、创作背景 `description`（说明为什么创建该作品，如验证模型能力，前台展示在事件下方，不是画面描述）、`cover_image`（必填，前台列表按 16:10 `object-fit: contain` 完整展示首屏 SVG 一屏效果）、可选事件标题/事件日期，前后台均校验中文长度（`store.TextUnits`：ASCII 0.5、非 ASCII 1；标题 ≤10、创作背景 ≤80、事件标题 ≤20）。后台通过 `ImageInput` 调用图床上传封面；`/evolution/{slug}/` 由 Go 按 slug 读取数据库内容并返回 CSP sandbox 响应；前台 `/evolution/` 调用 `/api/v1/evolution-works` 展示简洁封面卡片（整卡可点，不展示多余说明标签/文件信息/打开按钮）并按输出平台/模型筛选。MCP 的 `get_evolution_work` 使用 `slug`，更新/删除使用后台记录 `id`；所有作品属性的 MCP Schema 必须注明用途与填写说明。站点配置 `site_evolution_enabled`（默认 true）控制前台模型进化史页面启用状态：关闭后前台菜单/移动端标签隐藏且 `/evolution/` 显示「当前页面未开放」，后台 `/admin/evolution-works` 提供「启用模型进化史」开关，数据接口与作品访问不受影响。
- **前台构建产物**：`web/dist`、`admin/dist` 不提交（仅 `.gitkeep`），由 `npm run build` 生成后供 `go build` 内嵌。
- **版本与发布**：根目录 `VERSIONING.md` 是版本与 tag 管理的唯一权威规范，发布前必须先读取并遵循。正式版 `vMAJOR.MINOR.PATCH`，非正式版仅允许 `vX.Y.Z-beta.N`（连字符，`N` 从 1 递增；禁止 `.postN`、`.beta.`、`-rc.N` 等）；大型改动 `X+1`，数据库改动或新增功能 `Y+1`，小改动 `Z+1`，多类命中取最高级。发布前同步全部版本号声明（`VERSION`、`web/admin` package 与 lock、`internal/server/openapi.go` 的 `info.version`、设计文档头、镜像 tag），再提交并打 annotated tag；历史 tag 只报告不重写、不删除、不移动。
- **部署运行**：根目录 `docker-compose.yml` 为可直接使用的官方 Compose 配置，默认拉取 Docker Hub 镜像 `hopetree/izone:latest`，无需 `.env` 也能以默认值直接 `docker compose up -d`；正式部署建议先 `cp .env.example .env` 修改站点地址、密钥与管理员密码，修改 `.env` 后执行 `docker compose up -d` 重建容器；容器固定 `/app/data/izone.db` 与 `/app/media`（命名卷 `izone-data` / `izone-media`），外层 Nginx 保留 `/cdn/` 代理路由。同步维护 `Dockerfile`、`docker-compose.yml`、`.env.example` 与 README 部署说明。
- **上传与图床**：图片上传最大 20MB，支持 png/jpg/jpeg/gif/webp/ico。图床配置存于单例表 `image_host_config`（迁移 011），管理后台「站点设置 → 图床配置」页面与 `GET/PUT /api/v1/admin/image-host`（仅管理角色）读写，支持 `local`（默认本地 media）、`s3`（AWS SigV4，兼容 R2/MinIO）、`github`（仓库 Contents API）与 `custom`（自定义上传接口，multipart 表单 POST，可配 headers、file_field、response_url_path、public_url_prefix 等）。`POST /api/v1/admin/upload` 与 MCP `upload_image` 共用 `uploadImage`，返回 `{url, markdown, provider, path, filename}`；GET 配置会脱敏 secret_key/token/headers，PUT 省略密钥时保留已保存值。模型进化史封面同样通过图床上传，MCP 先调用 `upload_image` 再以返回的 `url` 作为 `cover_image` 创建/更新作品。

## Git 与工作流

- 主分支 `main`（当前开发分支直接基于 `main` 提交）；仓库有两个 remote（origin 为部署构建源）。
- **改完代码默认只保留在本地：不要主动 push 到远程，更不要主动部署生产。** 推送和部署只在用户明确要求时执行。
- commit message 遵循 conventional 格式 + 中文描述，如 `feat(blog): ...`、`fix(admin): ...`、`perf(stats): ...`、`chore: ...`。
- 改动后至少运行 `go test ./...`、`go vet ./...`（或 `make build`）；前端改动需重新构建对应工程再构建 Go 二进制并做页面冒烟验证。
- 文档（`README.md`、`docs/design/`）与代码行为保持一致；不要将运维敏感信息写入仓库文件。
