# Go + SQLite 重构记录（收尾版）

日期：2026-12-19
分支：`main`

## 1. 重构目标与结果

将原 Django 2.2 + MySQL + Redis + Celery 博客重构为 **Go 单进程 + SQLite + 独立前端** 架构，最终产物为单个可执行文件：

- 运行时：Go 1.27.5 + Gin + `modernc.org/sqlite`（纯 Go，无 CGO），无需 MySQL / Redis / Celery。
- 公共前台：Vue 3 + Vite SPA，保留原页面排版语义（文章详情单栏、专题文章左中右三栏、列表 + 侧边栏、归档时间线等），样式重写为 CSS 变量设计系统，支持亮/暗/随系统三态主题与全端响应式。
- 管理后台：独立 React 18 + Vite + Ant Design 5 + ProComponents 工程 `admin/`，挂载 `/admin/`；全部资源管理页具备搜索、筛选、排序、分页、快捷状态切换；含访问统计总览、接口文档、MCP 对接文档页面。
- 数据迁移：`tools/import_legacy_mysql.py` 完成旧 MySQL 数据导入（文章、分类、标签、专题/主题、便签、友链、外链、关于页、站点配置），保留原 ID/slug/时间/浏览量/发布状态与专题 ID。
- 旧 Django 代码、模板、静态资源、Python 依赖、旧文档与部署配置已从仓库清理，仓库仅保留 Go + Vue + React 新架构与导入脚本。

## 2. 主要功能范围

保留：
- 文章/分类/标签、专题 → 主题 → 文章层级、归档、搜索、标签云、关于、友链展示与在线申请、便签笔记、个人外链、导航菜单。
- 模型进化史：作品元数据、首屏封面与单文件 HTML 作品存储于数据库 `evolution_works` 表并由后台上传维护，作品使用独立 `slug` 访问（`/evolution/<slug>/`），Go 提供沙箱化访问，前台展示首屏封面卡片并支持按输出平台/模型筛选。
- RSS `/feed/`、Sitemap `/sitemap.xml`、robots、媒体文件服务。
- REST API `/api/v1`（公开 + 管理）与 MCP `/mcp`（HTTP JSON-RPC 2.0，76 个工具）；管理后台提供接口文档、MCP 对接、写作提示词、问题反馈与审计日志管理页，文档仅展示访问令牌认证。

已移除：
- 评论、用户注册/OAuth/通知、在线工具、导航网站、简历、流程图、端口大全、脚本分享、FeedHub/RSSHub、运动看板、时间线、打赏、项目页、文章关键词、首页轮播图、专题状态字段、独立管理台 `/console/`、死链页面、百度推送、友链自动巡检。

## 3. 本阶段收尾改动

1. **旧代码清理**：删除 `apps/`、`izone/`、`templates/`、`utils/`、`locale/`、`manage.py`、`requirements.txt`、旧 supervisord/entrypoint/Dockerfile-slim、旧 docs/code-review、旧 `.claude` skill；重写根目录 `Dockerfile` 为 Node + Go 多阶段构建，新增 GitHub Actions CI，清理 `.gitignore` / `.dockerignore`。
2. **多端适配**：以 Mac 1440×900、iPad 1024×768 / 768×1024、iPhone 390×844 为基准全站检查；修复标签文章列表 SQL 联表缺失问题；移动端首页推荐位改为横向滑动卡片，专题文章增加折叠专题目录，优化文章标题与表单字号，确认所有公开页面无横向溢出与控制台错误。
3. **封面图规范**：文章封面统一按 **5:3** 比例设计输出（推荐尺寸 **500×300**），前台推荐卡片、文章列表封面容器与后台封面预览均按 5:3 裁切展示。
4. **前端资源优化**：
   - 公共前台：全部页面路由懒加载；Vue、图标库、业务代码拆分为独立 chunk；`AppIcon` 精简为实际使用的 Ant Design 图标；清理未使用的图片/默认头像等静态资源；主入口 JS 约 15KB（gzip 约 6KB）。
   - 管理后台：页面组件 `React.lazy` 按路由拆分；Vite 手动拆包为 react / antd-core / antd-common / pro-vendor / dayjs 等 chunk，无单包超 1.2MB；无用静态资源清理。
5. **访问统计优化**：
   - 请求路径去除同步多次 SQLite 写入，改为内存队列 + 后台 worker 每 500ms / 128 条事件聚合单事务写入；队列满时才回退同步写入，优雅关闭时刷新队列。
   - 保持 30 分钟同访客去重、管理员与爬虫过滤、访客 Cookie（HTTPS 自动 Secure）；新增 `evolution` 页面键；修复区间 UV 为区间内去重访客（不再按日 UV 简单求和）；新增统计单元测试。
6. **API 与 MCP**：
   - 汇总并补齐平台公开/管理接口文档元数据（当前 101 个端点、17 个资源分类）；
   - 实现 `POST /mcp` MCP HTTP JSON-RPC 2.0 服务（initialize / notifications / ping / tools-list / tools-call），当前 65 个工具（只读 28 / 写入 37，14 个分类）覆盖全部资源 CRUD、模型进化史、关于页、站点配置、统计、Markdown 预览与图床上传；
   - 新增数据库访问令牌体系（迁移 008 `api_tokens` + 009 `revoked_at`）：管理员可在后台创建、轮换（旧令牌立即失效并返回新明文）、吊销（立即失效并保留记录）与删除令牌，支持设置过期时间与只读/管理两种角色；数据库仅存 SHA-256 哈希、明文仅创建或轮换时返回一次；REST API 与 MCP 共用 `Authorization: Bearer <token>` 认证，只读令牌仅可查询只读接口/工具，管理令牌可执行全部操作及令牌管理；MCP `tools/list` 按令牌角色过滤工具列表；
   - 管理后台新增「开发与对接」菜单：访问令牌 `/admin/tokens`、接口文档 `/admin/api-docs`、MCP 对接 `/admin/mcp-docs`；文档页统一使用「对接方式 + 分类侧栏 + 能力清单表格（名称/分类/用途/权限/最低角色）」展示，用途列完整换行不省略，接口与 MCP 能力均按资源维度独立分类（文章、分类、标签、专题、主题、便签、友链、个人外链、关于页面、站点配置等），接口元数据与 MCP 工具同源生成；
   - 面向 AI Agent 新增 `GET /openapi.json`（OpenAPI 3.0.3，亦支持 `/api/v1/openapi.json`），包含 101 个操作（64 个路径）的请求参数、请求体、响应结构、仅 `BearerToken` 的认证安全方案与 80 个带字段说明的 Schema；调用令牌支持过期、轮换与吊销，管理后台支持按角色/状态筛选、创建、轮换、吊销、删除；人类文档与 Agent 文档实现分层，接口/MCP 文档仅展示访问令牌认证。
7. **模型进化史与图床**：
   - 模型进化史迁移 `010_evolution_works.sql`：删除 `web/public/static/evolution/` 静态资源，作品元数据与单文件 HTML 正文存数据库并迁入原静态作品种子；字段含标题（≤10 中文长度）、作品日期、输出平台、输出模型、说明（≤80）、可选事件标题（≤20）/事件日期（英文字母按 0.5 计）；新增公开列表/详情、后台 multipart/JSON 上传 CRUD（文件 `.html`/`.htm` ≤5MB）、`/evolution/<slug>/` CSP sandbox 作品访问与 5 个 MCP 工具；前台改为调用 `/api/v1/evolution-works` 并按输出平台/模型筛选。
   - 图床迁移 `011_image_host.sql`：新增 `image_host_config` 单例配置，支持 `local`（默认本地 media）、`s3`（AWS SigV4，兼容 R2/MinIO）、`github` 与 `custom`（自定义上传接口）；新增 `GET/PUT /api/v1/admin/image-host` 与后台「图床配置」页面（含上传测试）；`POST /api/v1/admin/upload` 与 MCP `upload_image` 共用 `uploadImage` 返回 `{url, markdown, provider, path, filename}`；GET 配置脱敏敏感字段、PUT 省略密钥时保留原值。
8. **文档收尾**：重写 `README.md`、`AGENTS.md` 与 `docs/design/01~05`，与实际代码、路由、数据库、接口和部署方式保持一致。
9. **收尾优化与封面支持**：
   - 清理旧代码遗留：删除未被引用的 `web/src/styles/app.css`（616 行旧公共/管理样式）与未使用的 Go 辅助函数/配置（`currentAdmin`、`GetArticleByID`、`execReturnID`、`NowDate`、`ParseBoolEnv`、`oaPageParams`、`parseIDString`、`THEME_OPTIONS`、`WebDistDir`），代码高亮 `monokai-3.css` 内联进 `public.css` 并移除独立请求；保留 `tools/import_legacy_mysql.py` 作为历史数据迁移脚本。
   - 全端校验：使用无头 Chrome 在 Mac 1440×900、iPad 1024×768 / 768×1024、iPhone 393×852 下遍历全部公开页与后台页，均无横向溢出与运行时错误；公共前台移动端新增底部标签栏（首页/专题/便签/模型/更多）与安全区适配，管理后台接口/MCP 文档能力清单在手机端切换为卡片列表。
   - 前端拆包优化：管理后台取消将全部 Ant Design 模块合并进入口预加载 vendor chunk 的做法，改由 Vite/Rollup 按路由依赖自动拆分，登录入口初始 JS 由约 547KB gzip 降至约 156KB gzip；公共前台初始资源约 70KB gzip（Vue 37KB、图标 14.6KB、样式 10.6KB、入口 6.7KB），Mermaid 仍按需加载。
   - 访问统计可靠性：`RecordAnalyticsBatch` 写入前校验文章 ID 存在性，避免已删除文章的陈旧事件触发外键失败拖垮整批事务；统计查询加入日期上界；后台 worker 优雅关闭时对尾批重试三次；补充对应单元测试。
   - 模型进化史封面：迁移 `012_evolution_cover.sql` 新增 `cover_image` 字段并回填原静态种子封面，后台通过图床 `ImageInput` 上传封面（必填），前台列表卡片按 16:10 `object-fit: contain` 完整展示作品首屏 SVG 一屏效果；OpenAPI、MCP 工具描述与文档同步 `cover_image` 字段。
10. **作品 slug、卡片精简与专题布局**：
   - 迁移 `013_evolution_slug.sql` 为 `evolution_works` 新增唯一 `slug` 并回填种子 slug；前台与公开详情统一改为 `/evolution/{slug}/`、`/api/v1/evolution-works/{slug}`，创建时留空默认取上传 HTML 原文件名去掉扩展名（小写），后台表单可显式维护；MCP `get_evolution_work` 使用 `slug`，更新/删除使用后台记录 `id`，所有作品属性 Schema 补充用途与填写说明。
   - `description` 语义调整为“作品创建背景”（例如为验证本次模型而创建），前台展示位置移到事件下方，并用迁移 `014_evolution_seed_background.sql` 将两个种子作品示例更新为创作背景；公共卡片移除“首屏 SVG · 单文件 HTML”标签、底部文件名与打开按钮，整张卡片可点击打开作品。
   - 专题文章三栏布局加宽：`subject-layout` 最大宽度从 1360px 提升到 1760px，左/中/右三栏调整为 272px / 自适应 / 268px，间距 24px；平板断点左栏 240px。

11. **404 / 空状态重构与旧静态资源清理**：
   - 新增 `web/src/components/EmptyState.vue`，按现有卡片/圆角/CSS 变量风格统一设计 404、文章/专题文章/分类/标签不存在、加载失败、空列表、无搜索结果、无便签、无专题、无作品等状态，提示信息与操作按钮统一为当前产品语言，不再使用旧版 404 位图。
   - 删除旧静态资源 `web/public/static/blog/img/{404,blog,friend}.png` 以及旧默认媒体图 `media/{article,subject,friend}/default/default.png`（保留站点 favicon）；迁移 `015_clear_legacy_media_defaults.sql` 清理历史文章封面/专题封面/友链 Logo 的旧默认路径，前台与后台在无图或图片加载失败时显示主题化 CSS 占位，不再引用旧默认图。
   - 申请友链页移除旧式 `window.alert` 与表情符号提示，改为弹窗内联错误提示与页面成功提示条。

12. **生产数据迁移本地演练**：
   - 使用生产备份的 MySQL SQL dump（MySQL 5.7）与媒体 zip 在本地独立数据库/目录演练：创建临时 MySQL 库导入 dump，再通过 `tools/import_legacy_mysql.py` 导入全新 SQLite，解压媒体目录并启动独立端口的服务验证。
   - 迁移脚本增强：`ensure_schema` 按 `schema_migrations` 跳过已应用迁移（可重复运行数据导入）；MySQL 读取增加 `--default-character-set=utf8mb4`；旧默认封面/Logo 路径统一归一化为空字符串；`author_id` 关联管理员 `id=1`（即使首次导入时用户表仍为空）。
   - 演练数据完整：分类 24、标签 173、专题 21、主题 85、文章 245（已发布 243 / 草稿 2，保留原 ID、slug、时间与累计阅读量 1,376,627）、文章标签 580、便签 8、友链 37、个人外链 3、关于页 1、站点配置 1；SQLite `integrity_check` / `foreign_key_check` 通过，全文检索、公开/管理 API、登录后总览、接口/MCP 文档、桌面与手机页面均验证通过；媒体 zip 中文章/专题/友链相对上传路径均能命中对应文件。
   - 演练发现：生产旧数据中 50 篇文章封面与 464 处正文图片引用 `/cdn/...`（正文多为 `https://tendcode.com/cdn/...` 绝对地址），旧媒体 zip 仅包含 `media/` 不含 `media/cdn/`。最终部署决策：保留 Nginx/CDN 原有 `/cdn/` 代理回源路由，旧资源继续走 CDN；后续新增图床同样使用 `/cdn` 前缀（S3 图床的 `public_base_url` 支持带路径的同域地址，如 `https://your-domain/cdn`），不将旧 CDN 资源迁移到 `media/cdn/`。20 篇旧默认文章封面与 5 个旧默认友链 Logo 已归一化为空由样式占位；旧每日 PV/UV 流水表不导入，累计阅读量保留。

13. **最终全面复核与 v3.0.0 收尾**：
   - 专题列表卡片参考旧版恢复标题居中、文章数量与分隔线简介，响应式布局恢复 6 / 4 / 3 / 2 列；专题文章三栏最大宽度调整为 1760px（272px / 自适应 / 268px，间距 24px）。
   - 管理后台文章列表标题与操作列「查看」支持跳转前台文章；移除文章详情面包屑；总览页面访问排行不再展示 slug；删除 `CLAUDE.md`、`.gitattributes`，`.gitignore` 忽略 `data/` 与 `media/` 等本地运行数据。
   - 最终校验：`go vet ./...`、`go test ./...`、`go test -race ./...`、`web`/`admin` `npm run build` 均通过；使用无头 Chrome 在 1440×900、1024×768、768×1024、390×844 四个视口遍历 20 个公开路由、18 个管理后台路由与登录页共 156 项页面检查，无横向溢出与未处理运行时错误；OpenAPI 58 路径 / 89 操作 / 71 Schema 与接口、MCP 文档元数据保持一致，发布标签 `v3.0.0`。

14. **Docker Compose 部署参考模板**：
   - 新增参考模板 `docker-compose.example.yml`（不作为正式部署文件）：`izone` 服务本地构建 `Dockerfile` 并标记 `izone:latest`，`restart: unless-stopped`，通过 `env_file: .env` 读取环境变量并固定容器内 `IZONE_ADDR=:8000`、`IZONE_DB_PATH=/app/data/izone.db`、`IZONE_MEDIA_DIR=/app/media`；宿主机端口使用 `${IZONE_PORT:-8000}:8000`。部署时复制为本地 `docker-compose.yml`（已忽略提交）并按实际环境修改，再 `cp .env.example .env` 后执行 `docker compose up -d --build`。
   - 数据与媒体使用命名卷 `izone-data`（`/app/data`）与 `izone-media`（`/app/media`）持久化，匹配镜像内非 root 用户目录权限；内置 `wget /robots.txt` 健康检查；`.env.example` 新增 `IZONE_PORT` 说明，README 与 AGENTS 明确模板用法并保留 Nginx `/cdn/` 路由。

15. **品牌标识（笔尖 T · 午夜墨蓝）**：
   - 最终采用无括号的「笔尖 T」徽记：字母 T 的竖笔为钢笔笔尖并带镂空圆点（也像穿西装 / 打领带的人），图形整体放大 116%；午夜墨蓝渐变 `#1e3a8a → #172554 → #020617`，内圈 `#93c5fd` 22%。公共导航新增 `web/src/components/BrandMark.vue`（30px 徽记 + 站点名称），管理后台 `AdminLayout` 侧栏与 `Login` 登录页复用 `admin/src/components/BrandMark.jsx`。
   - 替换站点 favicon 与品牌图：`favicon.svg`、多尺寸 `favicon.ico`（16/32/48/64 PNG 帧）、`apple-touch-icon.png`（180 全出血）、`brand-logo.png`（256 用于友链与对外 Logo）；`web/index.html`、`admin/index.html` 增加 SVG / ICO / Apple Touch 图标声明，替换掉旧 Docker 鲸鱼图标。
   - 友链同步：迁移 `016_brand_logo_friend_link.sql` 将本站 TendCode 友链的旧 Logo 更新为 `/static/blog/img/brand-logo.png`，友链申请页「本站图标」同步展示新 Logo 地址；公共友链页与管理后台图片预览直接复用新图。

16. **版本号展示与发布规范**：
   - 新增根目录 `VERSION` 作为版本号唯一来源（当前 `v3.1.1`）；管理后台 Vite 构建时读取 `../VERSION` 并通过 `__APP_VERSION__` 注入，侧栏底部显示版本徽标，不手工填写；`Dockerfile` 管理后台构建阶段复制 `VERSION`，保证镜像内版本号一致。
   - 新增 `docs/design/06_版本与发布规范.md`（后由根目录 `VERSIONING.md` 统一为唯一权威规范）：明确 `vMAJOR.MINOR.PATCH` 正式版与 `vX.Y.Z-beta.N` 预发布（禁止 `.postN` 等其它后缀）；大型改动递增 `MAJOR`、数据库改动或新增功能递增 `MINOR`、小改动递增 `PATCH`；`VERSION` 与 Git tag 必须逐字符一致，并同步全部版本号声明。CI 增加 tag 触发、`VERSION` 格式校验与 tag 一致性校验。
   - 生产构建适配：`Dockerfile` 的 Go 构建阶段支持 `GOPROXY` 构建参数（默认官方代理，国内构建可传 `https://goproxy.cn,direct`）；移除 `COPY media/ /app/media/`，因为 `media/` 为运行时数据不入库，全新克隆不再因缺少未跟踪目录而构建失败；`tools/import_legacy_mysql.py` 在导入友链时将本站 TendCode 友链 Logo 自动归一化为 `/static/blog/img/brand-logo.png`（与迁移 016 结果一致）。

17. **管理后台修改密码**：
   - 新增 `PUT /api/v1/admin/password`（管理角色，校验 `current_password` 后使用 bcrypt 更新 `users.password_hash`）与 MCP 工具 `change_password`（系统与统计分类，写入工具）：新密码至少 8 个字符且不超过 72 字节、不能与当前密码相同；REST/OpenAPI 增加 `ChangePasswordRequest`，接口总数 89 个 / 58 路径 / 71 Schema，MCP 工具总数 54 个（只读 23 / 写入 31）。
   - 管理后台新增 `/admin/password` 页面与菜单项「修改密码」，表单包含当前密码、新密码、确认新密码并做前端校验；生产部署升级至 `v3.1.0-beta.6` 后可直接在后台修改初始随机密码。

18. **关于页面更新日期**：
   - 公共关于页 `/about/` 标题卡右侧以普通灰色纯日期文本展示 `GET /api/v1/about` 返回的 `about_blog.updated_at`（格式 `YYYY年M月D日`，无「更新于」前缀和胶囊强调样式）；新增 `.section-head__date` 样式，桌面与移动端均自适应无溢出。

19. **Docker Hub 正式版发布工作流**：
   - 新增 `.github/workflows/docker-release.yml`：推送 `v*` tag 时触发，先校验 `VERSION` 与 tag 一致；仅正式版 `vX.Y.Z` 构建并推送 Docker Hub 镜像，预发布 `-beta.N` 跳过。
   - 镜像名为 `<DOCKERHUB_USERNAME>/izone`，推送 `<X.Y.Z>` 与 `latest`（`linux/amd64`）；依赖 GitHub Actions Secrets：`DOCKERHUB_USERNAME`、`DOCKERHUB_TOKEN`（Read & Write）。

20. **首页 Hero 推荐规则与置顶标识**：
   - 新增 `GET /api/v1/articles?hero=1` 与 `exclude_ids` 查询参数：Hero 固定返回最多 3 篇（总已发布文章 > 3 时必为 3 篇），优先级为置顶文章（按发布时间倒序）→ 昨日阅读榜（`article_daily_views` 按昨日浏览量降序，跳过已选置顶）→ 当前排序补位；下方列表通过 `exclude_ids` 在分页前排除 Hero 文章，保证不重复且分页 total/pages 准确。
   - 置顶徽章统一移至 Hero 卡片和文章列表卡片的封面右上角，分类标签保留左上角，徽章样式统一使用主题强调色；是否展示置顶徽章仅首页生效，分类/标签列表不再显示置顶徽章。
   - 管理后台暗色主题下 Markdown 预览、图片预览边框与占位文字改用主题 CSS 变量，修复硬编码白色背景导致的文字对比度问题。

21. **官方直接可用 Docker Compose 文件**：
   - 将 `docker-compose.example.yml` 正式化为根目录 `docker-compose.yml`（从 `.gitignore` 移除忽略规则）：默认拉取 Docker Hub 官方镜像 `hopetree/izone:latest`，通过 `${VAR:-default}` 直接读取根目录 `.env` 或缺省使用默认值，无需复制模板即可直接执行 `docker compose up -d`；保留 `izone-data` / `izone-media` 命名卷、健康检查与端口 `${IZONE_PORT:-8000}:8000`，并增加 `json-file` 日志轮转（10MB × 3）。README、AGENTS 与设计文档同步更新。

22. **v3.2.1 收尾修复**：
   - 新增共享 `admin/src/components/MarkdownEditor.jsx`，文章编辑与关于页面统一为单卡片左右双栏 Markdown 编辑/预览布局，输入区与预览区固定同高（桌面 560px，移动端 420px），保留 `bodyInputRef` 供文章正文插入图片使用。
   - 合并 Dependabot PR #299–#303：`quic-go 0.59.1`、`golang.org/x/crypto 0.52.0`、`x/net 0.55.0`、`x/sys 0.45.0`、`x/text 0.37.0`、`react-router-dom 7.18.8`、Web 端 `vite 8.4.4` + `@vitejs/plugin-vue 6.1.2`；#304（Admin Vite 8 需同步升级 plugin-react）与 #305（ProComponents 3 需 Ant Design 6）暂不合并。

23. **v3.2.2 管理总览排行修复**：
   - `StatsOverview` 的文章阅读排行与页面访问排行查询上限统一为 10 条，OpenAPI Schema 说明同步为「最多 10 篇 / 最多 10 项」；前端表格增加最多 10 条兜底。
   - 管理总览的两张排行卡片统一 `height: 100%`，表格行高固定 40px、容器最小高度统一，保证两侧即使数据条数不同高度也完全一致。

24. **v3.2.3-beta.1 / beta.2 管理后台更新**：
   - 友链管理页筛选区新增「展示状态」下拉框（展示中 / 已隐藏），支持与审核状态、关键词组合筛选。
   - `CrudPage` 与 `Articles` 的 ProTable `options` 关闭默认 `reload` 图标，管理列表页只保留自定义「刷新」按钮，消除重复刷新入口。

25. **v3.2.3 管理总览两周访问对比**：
   - `StatsOverview` 新增 `week_compare`（含 `WeekCompare` / `WeekCompareDay` Schema）：以 `Asia/Shanghai` 当前周周一为一周开始，输出本周与上周周一至周日 7 天的 PV / UV 明细及两周合计、去重 UV，即使 `days=7` 也会补齐上周数据；OpenAPI 新增 2 个 Schema（共 73 个 Schema）。
   - 管理总览右侧改为上下两张卡片：上方保留「时段访问分布（今日 / 昨日）」，下方新增「两周访问对比（本周 / 上周）」分组条形图（周一至周日 7 组，每组对比本周/上周 PV 柱状高度；悬停 Tooltip 显示日期、PV、UV 与变化，下方保留本周/上周合计与环比）；左侧「每日访问统计」通过弹性网格与右侧两张卡片整体高度保持一致。

26. **v3.2.4-beta.1 ~ beta.3 管理总览高度固定与右侧卡片调整**：
   - beta.1：`.dash-stats-grid` 桌面端固定高度 720px；每日访问统计卡片绝对定位铺满左栏，表格区域自适应滚动，默认近 14 天可完整显示 14 条记录且无纵向滚动；近 30 天保持内部滚动。右侧堆叠区固定同高：时段卡片按内容固定，周对比卡片 `flex: 1` 填充剩余高度，图表绘图区使用弹性网格自适应；窄桌面（992–1180px）收紧图例/柱宽/汇总字号，保证 992px 以上左右高度完全一致且内容不溢出；移动端仍为单列自适应布局。
   - beta.2：实测 14 条记录表格内容高度为 587px（表头 39px + 14 行约 548px），加上卡片头部与内边距共 105px，将 `.dash-stats-grid` 固定高度从 720px 收紧为 **692px**，底部多余 28px 空白归零，恰好完整展示 14 条记录；右侧两张卡片同步收缩到 692px 总高（时段卡片 361.7px + 间距 16px + 周对比卡片 314.3px），`week` 图表绘图区自动缩减但仍保留完整刻度、柱子、标签与汇总，992px 以上左右高度保持完全一致。
   - beta.3：右侧堆叠区改为 `grid-template-rows: 314px minmax(0, 1fr)`，时段卡片高度由 362px 缩减为 314px（小时图高度 142px），省出的高度分配给周对比卡片（314px → 362px，绘图区约 170px），并移除标题栏「周一为一周开始」说明小字；同时将周对比图例与绘图区间距调整为 14px、卡片底部内边距调整为 24px，使右侧两张卡片底部统计距边框与顶部内容间距一致（约 24px）；总高度仍保持 692px，992px 以上左右对齐、移动端单列自适应。

27. **站点文章写作规范配置与 Agent 工具**：
   - `site_article_guidelines` 默认值通过 `internal/server/article_guidelines_default.md` + `//go:embed` 内置于代码（优化后的 izone 博客文章写作规范 Agent Prompt），无需数据库迁移；读取时与 `site_config.config_data` 合并，用户保存后以数据库值为准，可清空覆盖。
   - 公开接口 `GET /api/v1/site/article-guidelines` 返回 `{ site_article_guidelines, purpose, precedence }`；`GET /api/v1/site/config`、`GET/PUT /api/v1/admin/site-config` 同步暴露/支持更新字段；管理后台「站点配置」页新增文章写作规范编辑框与公开可读提示。
   - 新增 MCP 工具 `get_article_guidelines`（站点配置分类，只读），`get_site_config`/`update_site_config` 纳入字段；MCP `initialize.instructions` 与 `create_article`/`update_article` 描述、REST 文章创建/更新接口说明均提示先读取该规范，明确其仅为参考建议、用户明确要求优先。OpenAPI 新增 `ArticleGuidelines` Schema（共 74 个 Schema、90 个操作、59 个路径），MCP 共 55 个工具（只读 24 / 写入 31）。

28. **v3.3.0 站点导航页面（方案 B · 启动台）**：
   - 新增迁移 `017_navigation.sql`：创建 `nav_categories`（名称、颜色、描述、排序、显隐）与 `nav_links`（分类外键、名称、URL、图标、简介、常用推荐、显隐、排序、时间戳）两表及索引；采用独立于友链/个人外链的站点收藏模型。
   - 后端新增 `internal/store/navigation.go`、`internal/server/navigation.go` 与路由：公开 `GET /api/v1/navigation` 返回启用的分类及站点聚合；后台 `/api/v1/admin/nav-categories`、`/api/v1/admin/nav-links` 提供分类/站点 CRUD（URL 校验 http(s)、颜色校验 `#RRGGBB`、分类重名校验、有站点的分类禁止删除）。
   - 公共前台新增 `/nav/` 页面：深色 Launchpad 启动台风格（午夜墨蓝底、搜索优先、分类侧栏、常用快捷条与三列站点卡片），支持 `/` 与 `⌘K` 聚焦搜索、分类筛选、`Esc` 清空搜索；图标支持上传/URL 图片并自动回退到名称缩写和主题色块；桌面/平板/手机自适应。
   - 管理后台新增「其他内容 → 导航页面」`/admin/nav`：4 个独立统计卡片（参考管理总览）、左侧分类列表（拖拽排序、隐藏标记、编辑/新增/删除）、右侧站点表格（搜索/分类/展示状态筛选、图标预览、18px 首列左边距、排序值、常用推荐、展示开关、编辑/删除），分类与站点弹窗表单支持图标上传/URL 预览；亮/暗主题与 1440/1280/1024/768/390 响应式验证通过；管理台提供「前台菜单」启用开关（`site_nav_enabled`），仅控制前台导航菜单显示，不影响 `/nav/` 页面与数据接口访问。
   - 同步 REST/MCP 文档与 OpenAPI：MCP 新增 `navigation` 分类 10 个工具（导航分类与导航站点 CRUD），MCP 工具总数 65（只读 28 / 写入 37，14 个分类）；REST 端点总数 101（17 个分类），OpenAPI 64 个路径 / 101 个操作 / 80 个 Schema。

29. **v3.3.1-beta.1 导航页面关闭行为与开关文案调整**：
   - `site_nav_enabled` 关闭后，除前台菜单隐藏「导航」入口外，`/nav/` 路由渲染标准 404 页面（使用站点常规主题与 404 组件）；`GET /api/v1/navigation` 数据接口与后台导航管理不受影响；重新开启后恢复菜单入口与导航页面。
   - 管理台开关名称由「前台菜单」改为「启用导航」，提示文案与成功提示同步更新；修复顶部操作区在 390px 宽度下的换行与横向溢出。

30. **v3.3.1-beta.2 导航页主题、禁用页与图标/后台优化**：
   - 导航页移除固定深色变量覆盖，全面改用站点主题变量，亮色 / 暗色 / 随系统主题与其它页面保持一致；禁用导航时菜单隐藏且 `/nav/` 显示「当前页面未开放」提示页（EmptyState，非 404），`GET /api/v1/navigation` 数据接口与后台管理不受影响。
   - 图标已设置且加载成功时统一使用白色背景，兼容透明图标；未设置或加载失败继续使用名称缩写与主题色块（前台与后台一致）。
   - 后台导航站点表格支持点击站点图标/名称/域名在新标签页打开对应站点；管理总览下方排行卡片改用与上方相同的 15:9 CSS Grid 与间距，四张卡片列宽和边界在 1440/1280/1024 完全对齐。

31. **v3.4.0-beta.1 导航管理页双模式与默认展示模式**：
   - 管理后台「导航页面」（`/admin/nav`）新增「展示模式 / 管理模式」切换，按钮顺序为展示模式在左、管理模式在右，页面默认进入展示模式。
   - 展示模式按与 `GET /api/v1/navigation` 相同的可见性规则渲染与前台 `/nav/` 一致的 Launchpad 页面（仅启用分类与启用站点、跳过空分类，按分类/站点排序），支持搜索、分类筛选、常用推荐、`/` 与 `⌘K` 聚焦搜索、`Esc` 清空搜索、站点外链打开及图标白底/缩写回退，并跟随管理后台亮/暗/随系统主题；不显示关闭状态提示条。
   - 管理模式保留原有分类拖拽排序、分类/站点 CRUD、排序、显隐、常用推荐与「启用导航」开关；展示模式只保留模式切换与「启用导航」开关，隐藏新建分类/站点按钮。
   - 同步更新 `AGENTS.md`、PRD、TDD 文档说明。

32. **v3.4.0-beta.2 侧边栏统计调整**：
   - 前台「博客空间」统计卡片移除「便签」统计，改为「文章 / 专题 / 分类 / 标签」四项，顺序固定为先分类后标签。
   - 后端 `GET /api/v1/site/sidebar` 返回的 `SiteStats` 字段由 `article/subject/tag/note` 调整为 `article/subject/category/tag`，分类数与标签数取自全部分类与标签；OpenAPI `SiteStats` Schema 同步更新（必填字段 `article/subject/category/tag`）。
   - 同步更新 PRD 中侧边栏统计说明与前端状态默认值。

33. **Agent 问题反馈闭环（MCP + 管理后台 + 审计）**：
   - 新增迁移 `018_agent_feedback.sql`：`agent_feedback`（分类/优先级/涉及工具/标题/详情/建议/状态/处理备注、提交用户与角色、令牌名称/前缀/角色、客户端/User-Agent/IP/平台版本快照、可选幂等键、时间戳）与 `audit_logs`（资源类型/ID、动作、可读摘要、操作者/凭据快照、时间）。
   - MCP 新增 `feedback` 分类 5 个工具（`list_feedback`/`get_feedback`/`submit_feedback`/`update_feedback`/`delete_feedback`）与系统分类概览工具 `get_overview`，工具总数 65 → 71（只读 31 / 写入 40，15 个分类）；`submit_feedback` 为写入工具但放行只读令牌（`AllowReadonly`），查询/提交所有有效令牌可用，更新状态/处理备注与删除仅管理角色可用。Agent 查询返回安全视图（隐藏提交人/凭据/IP/User-Agent，仅保留 `is_mine` 与时间）；提交支持固定分类与优先级枚举、Unicode 字符长度校验、敏感值拦截与可选 `idempotency_key` 幂等重放。
   - MCP 协议增强：`initialize.instructions` 增加推荐工作流、权限边界、工具目录刷新说明与反馈闭环/分类/优先级定义；`tools/list` 返回显式四类 annotations 与新工具 Schema（`additionalProperties: false`）；`tools/call` 成功返回文本 + `structuredContent`，失败返回 `structuredContent.error {code,message,hint}`，普通工具错误自动附加先 `list_feedback` 查重再 `submit_feedback` 的提示（反馈工具自身不递归）。
   - 管理后台新增「开发与对接 → 问题反馈」`/admin/feedback` 页面：支持关键词/分类/优先级/状态筛选与服务端分页、详情查看（含提交用户、令牌、客户端、IP、平台版本、User-Agent 等上下文）、状态与处理备注更新、单条删除与勾选批量删除（二次确认不可恢复、服务端去重并限制单次 100 条、删除逐条审计、清空选中并刷新）。
   - REST 新增 `GET /api/v1/admin/feedback`、`GET/PUT/DELETE /api/v1/admin/feedback/{id}`、`POST /api/v1/admin/feedback/batch-delete`（均要求管理角色并写审计）；文档同步：REST 端点 101 → 106（18 个分类），OpenAPI 64 → 67 个路径 / 101 → 106 个操作 / 80 → 86 个 Schema，MCP 文档 65 → 71 工具 / 14 → 15 个分类。

34. **写作提示词管理与审计日志闭环**：
   - 新增迁移 `019_article_prompts_and_audit.sql`：`article_prompts` 表（name、唯一 slug、description、完整 content、is_enabled、sort_order、created_at、updated_at；不绑定分类）与 `audit_logs` 查询索引。
   - MCP 新增 `article_prompts` 分类 5 个工具（`list_article_prompts`、`get_article_prompt` 按 `id`/`slug` 读取完整正文、`create_article_prompt`、`update_article_prompt`、`delete_article_prompt`）：所有有效令牌可读，仅管理角色可增删改，写操作记录审计；管理后台新增「开发与对接 → 写作提示词」`/admin/article-prompts` 管理与 5 个 REST 端点。MCP 工具总数 71 → 76（只读 33 / 写入 43，16 个分类，只读令牌可见 34 个）。
   - 新增后台「开发与对接 → 审计日志」`/admin/audit-logs` 与 `GET /api/v1/admin/audit-logs`、`POST /api/v1/admin/audit-logs/cleanup`：仅管理角色可用，支持资源类型/动作/关键词/时间范围筛选分页；支持按保留天数或截止日期清理、`dry_run` 预览匹配数量、二次确认、实际清理写入 `audit/cleanup` 审计记录。
   - 站点配置新增 `audit_log_retention_days`（默认 90，0 关闭自动清理，范围 0-3650，支持 REST 与 MCP `update_site_config`）：服务启动时自动清理一次并每 24 小时执行，关闭服务时停止后台清理协程；管理后台站点配置页可编辑。
   - 同步文档与 OpenAPI：REST 端点 106 → 113（20 个分类），OpenAPI 67 → 71 个路径 / 106 → 113 个操作 / 86 → 95 个 Schema。

35. **全资源审计接入与管理后台 / MCP 写入统一记录**：
   - 新增 `internal/server/audit_hooks.go`：`requireAuth` 对 `/api/v1/admin/` 下非白名单写入成功请求按路径解析资源类型/动作/ID，并结合响应 `id` 与资源名称/标题预取写入 `audit_logs`；MCP `tools/call` 成功返回后按工具映射自动写审计（问题反馈与写作提示词仍由 store 事务内写入，避免重复）。
   - 覆盖 20 种资源（`article`/`category`/`tag`/`subject`/`topic`/`note`/`friend_link`/`menu_link`/`nav_category`/`nav_link`/`evolution_work`/`article_prompt`/`feedback`/`about`/`site_config`/`image_host`/`image`/`token`/`auth`/`audit`）与 8 种动作（`create`/`update`/`delete`/`rotate`/`revoke`/`upload`/`change_password`/`cleanup`）；摘要含资源标签/ID/名称或标题（截断 80 字符），不记录正文、密码、密钥或令牌明文；后台审计日志页筛选选项与 OpenAPI 枚举同步扩展。
   - 新增 `internal/server/audit_hooks_internal_test.go` 与全资源 REST/MCP 审计回归测试，校验每个管理写入路径与 MCP 写入工具均有映射且敏感字段不入摘要。

36. **v3.5.0-beta.1 问题反馈、写作提示词与全站审计发布**：
   - 完成 Agent 问题反馈闭环：迁移 `018_agent_feedback.sql`（`agent_feedback` + `audit_logs`）、MCP 反馈/概览工具、管理后台 `/admin/feedback` 与 REST 接口，支持安全视图、提交上下文、幂等键、敏感值校验、状态/备注更新、单条与批量删除及逐条审计。
   - 完成写作提示词与审计日志闭环：迁移 `019_article_prompts_and_audit.sql`、`article_prompts` 表、MCP 5 个提示词工具、后台 `/admin/article-prompts`（Markdown 安全预览）、`/admin/audit-logs` 筛选分页、手动清理与保留天数配置驱动的自动清理 worker。
   - 全站管理 REST 与 MCP 写入统一接入审计（`internal/server/audit_hooks.go`，20 种资源 / 8 种动作，摘要含资源名称/标题且不记录正文、密码、密钥或令牌明文）；修复并统一写作提示词、问题反馈、审计日志页面的响应式布局与卡片内边距，优化问题反馈详情、提示词预览与日期快捷筛选。
   - 发布预发布版本 `v3.5.0-beta.1`，同步全部版本号声明与设计文档；当前 MCP 工具 76 个 / 16 个分类，REST 端点 113 个 / 20 个分类，OpenAPI 71 个路径 / 113 个操作 / 95 个 Schema。

37. **v3.5.0 正式版发布**：
   - 将 `v3.5.0-beta.1` 验证通过的问题反馈、写作提示词、审计日志与全站审计改动转为正式版 `v3.5.0`，移除预发布后缀并同步全部版本号声明（`VERSION`、`web`/`admin` package 与 lock、OpenAPI `info.version`、设计文档版本头）。
   - 复跑 `go vet ./...`、`go test ./...`、`web`/`admin` 构建与 Go 二进制构建；创建并推送 annotated tag `v3.5.0`，触发 Docker Hub 正式版镜像发布工作流，同时构建并部署生产镜像 `izone:3.5.0`。

38. **模型进化史页面启用开关**：
   - 站点配置新增布尔字段 `site_evolution_enabled`（默认 true），管理后台 `/admin/evolution-works` 增加「启用页面」开关（位于顶部最右侧），REST 与 MCP `update_site_config` 同步支持。
   - 关闭后前台 Navbar 隐藏「模型进化史」、移动端底部标签栏隐藏「模型」，`/evolution/` 显示「当前页面未开放」；`/api/v1/evolution-works`、作品访问与后台管理不受影响，行为与导航页面启用开关一致。

39. **v3.6.0-beta.1 管理体验与页面开关发布**：
   - 管理总览「每日访问统计」固定日期列宽 150px、其余列等分自适应并优化表头/单元格间距，1440+ 桌面端直接完整展示所有列；顶部内容统计新增「写作提示词」「问题反馈」卡片，统计数字居中显示，卡片网格按视口响应式排列。
   - 管理后台侧栏 Logo 区域（图标、站点名称及收起态图标）点击后直接在当前窗口跳转平台主页。
   - 站点配置新增 `site_evolution_enabled`（默认 true）：后台模型进化史页面顶部最右侧「启用页面」开关控制；关闭后前台 Navbar 隐藏「模型进化史」、移动端底部标签隐藏「模型」，`/evolution/` 显示「当前页面未开放」，数据接口与后台管理不受影响；REST 与 MCP `update_site_config` 同步支持。
   - 管理后台资源列表封面缺失或加载失败统一使用占位效果（`ResourceThumb`）：模型进化史作品封面、专题封面、友链 LOGO 与图片输入预览均不再显示破图；公共前台原有占位逻辑保持不变。
   - 发布预发布版本 `v3.6.0-beta.1`，同步全部版本号声明与文档。

40. **v3.6.0-beta.2 公共前台 Mermaid 暗色主题修复**：
   - 公共文章页 Mermaid 图表支持主题感知：暗色主题下使用与站点一致的深色配色，保存原始源码并在 `data-theme` 变化时按新主题重新渲染（亮色/暗色/随系统自动适配）。
   - 序列图的消息文字、参与者、注释与连线恢复清晰对比度；流程图节点与分组标签按实际底色自动选择深色或浅色文字，避免自定义浅色节点出现浅底白字；移除导致时间线图文字与主线变黑的配置。
   - 发布预发布版本 `v3.6.0-beta.2`，同步全部版本号声明与文档。

41. **v3.6.0-beta.3 文章 Markdown 原文导出**：
   - 文章大纲栏的「打印 / 保存为 PDF」按钮改为「下载 Markdown 原文」，图标切换为下载样式；点击后按当前文章 slug 下载 `<slug>.md`，内容与数据库原始 Markdown 完全一致。
   - 公开文章详情接口 `GET /api/v1/articles/{slug}` 新增 `?raw=1`：仅在传 `raw=1` 时返回原始 Markdown `body` 字段，普通详情请求继续不返回 `body` 以避免增加页面加载体积；草稿文章仍无法通过公开接口读取原文。
   - 同步 API 文档、OpenAPI 参数/响应 Schema、文档元数据与回归测试。
   - 发布预发布版本 `v3.6.0-beta.3`，同步全部版本号声明与文档。

42. **服务端 SEO HEAD 注入与真实 404**：
   - 公共前台 SPA fallback 改为按路由由 Go 读取内嵌 `index.html` 并注入服务端 SEO 头部：`title`、`meta description`/`keywords`/`robots`、`link rel=canonical`、Open Graph/Twitter 卡片（含文章发布时间、分类与标签）以及 JSON-LD（`WebSite`、文章 `BlogPosting`、列表页 `CollectionPage`），确保未执行 JS 的爬虫、社交分享与抓取工具也能获取完整元信息。
   - 文章、专题文章、分类、标签、专题详情按 slug/ID 校验存在性，草稿与不存在资源返回真实 HTTP 404，并标注 `noindex,follow`、输出无 canonical 的 SPA 404 页面；未知路径同样返回 404，搜索页与友链申请页默认 noindex，导航/模型进化史页面关闭时对应页面自动 noindex；HEAD 请求保留状态与头部且不返回响应体。
   - 新增 `internal/server/seo_meta.go`、`internal/server/seo_test.go` 覆盖首页、文章、专题文章、分类/标签/专题/静态页元信息与转义、真实 404、noindex 与 HEAD 行为。

43. **爬虫服务端正文直出（动态渲染）**：
   - 新增 `internal/server/seo_render.go`：仅对已知爬虫/社交预览/AI UA（Googlebot、Baiduspider、Bingbot、Twitterbot、facebookexternalhit、GPTBot 等）返回 Go 服务端渲染的完整正文 HTML；普通浏览器、微信内置浏览器、空 UA 等继续返回原有 Vue SPA 外壳与交互，不改动 `web/src` 组件、样式、路由和前端行为。
   - 爬虫直出覆盖首页、文章详情、专题文章详情、分类、标签、标签索引、专题索引、专题详情、归档、便签、关于、友链、导航、模型进化史页面；输出语义化 H1、正文 HTML、TOC、标签/分类/专题/上下篇/导航/页脚内链及完整 SEO 头部与 JSON-LD，且不加载 Vue 模块脚本。
   - 直出页复用同一数据库数据、`markdown.Render` 与 `buildSEOMeta`，保证内容/canonical/状态码一致；草稿与不存在资源继续返回 404；响应增加 `Vary: User-Agent` 避免缓存错用；`/search/`、`/friend/add/` 等 noindex 页面不做爬虫直出。
   - 新增 `internal/server/seo_crawler_test.go` 覆盖多类爬虫 UA 与普通浏览器 UA 分流、各路由直出内容与内链、草稿/404 不泄露和 API 回归。
   - 结合生产 NPM 访问日志补齐高流量家族（`meta-webindexer`、`ShapBot`、`ExaSearchBot`、`KeenableBot`、`SERankingBacklinksBot`、`MirendilBot`、`DataForSeoBot`、`ElevenlabsCrawler` 等）并增加 `bot`/`spider`/`crawler`/`crawl`/`slurp`/`indexer`/`fetcher`/`scraper` 通用词兜底，同时排除 `CUBOT` 等真实设备 UA 误判。

44. **v3.6.0-beta.4 服务端 SEO 与爬虫正文直出发布**：
   - 汇总第 42、43 项改动：公开页面服务端 SEO HEAD 注入与真实 404；已知爬虫/社交/AI UA 服务端直出正文、TOC 与站内链接；普通浏览器继续使用原 Vue SPA，不改动前端 UI。
   - 根据生产 NPM 访问日志补齐 Top 20 漏检爬虫家族并加入通用爬虫词兜底与真实设备 UA 排除规则，提升实际爬虫流量覆盖。
   - 发布预发布版本 `v3.6.0-beta.4`，同步全部版本号声明与文档。

45. **标签云页面样式统一与标签搜索**：
   - 标签云页面改用与其他列表页一致的 `section-head` 头部布局，移除独立面包屑与旧版 `panel__head` 视觉结构；顶部数量改为显示全部标签总数而不是当前页数量，并调整面板、搜索框与标签云间距。
   - 页面支持按标签名称、描述或 slug 实时搜索（大小写不敏感），支持清空搜索、匹配数量提示与空结果状态；一次性加载全部分页标签，避免 100 条之后的标签无法被找到。
   - 同步更新 `/tags/` 页面前端 meta 与服务端 SEO 标题/描述及爬虫直出模板，并补充回归测试。

46. **v3.6.0-beta.5 标签云页面与搜索发布**：
   - 汇总第 45 项改动：标签云页面统一 `section-head` 布局、显示全部标签总数、加载所有分页标签，并支持按名称/描述/slug 实时搜索、清空搜索与空状态。
   - 同步 `/tags/` 前端 meta、服务端 SEO 元信息与爬虫直出模板，补充回归测试。
   - 发布预发布版本 `v3.6.0-beta.5`，同步全部版本号声明与文档。

47. **管理总览本周访问对比改为同期口径**：
   - `WeekCompare` 新增 `elapsed_days`、`elapsed_current_pv`、`elapsed_previous_pv`、`elapsed_current_uv`、`elapsed_previous_uv`：按本周已过完整自然日（周一至昨日，不含今日实时数据）对比上周同一星期区间；原 `current_*`/`previous_*` 整周字段保留兼容。
   - 管理总览「两周访问对比」底部汇总改用「本周已过 / 上周同期 / 环比」同期数据；同步 OpenAPI、API 文档与 store 回归测试。

48. **v3.6.0 正式版发布**：
   - 正式发布 v3.6.0，汇总 v3.6.0-beta.1 至 beta.5 与同步口径修复：管理总览体验与页面开关/资源占位、Mermaid 暗色主题适配、文章 Markdown 原文导出、服务端 SEO 元信息/真实 404/爬虫正文直出与 UA 覆盖、标签云样式统一与标签搜索、总览本周已过/上周同期环比口径与边界验证。
   - 验证周一零完整日、周日、跨年周、上周同期为空、旧接口字段缺失等边界值后，创建 annotated tag `v3.6.0`；同步全部版本号声明。

49. **管理后台侧栏 GitHub 项目源码入口**：
   - 管理后台侧栏底部版本号前新增 GitHub 图标与「Github」文字链接，点击在新窗口打开 `https://github.com/Hopetree/izone`；侧栏收起态同步提供图标入口，保持亮/暗主题与窄侧栏单行布局。

50. **v3.6.1-beta.1 管理后台 GitHub 源码入口发布**：
   - 汇总第 49 项改动：管理后台侧栏底部版本号前展示 GitHub 图标与「Github」文字链接，新窗口跳转项目源码，版本前保留蓝色圆点。
   - 发布预发布版本 `v3.6.1-beta.1`，同步全部版本号声明与文档。

51. **生产 Agent 反馈问题修复**：
   - `list_articles`：`query` 关键词检索补充匹配 `slug`，并新增可选 `slug` 精确筛选；创建/更新文章返回回读后的 `topic_id`、`topic_order`、`topic_short_title`、`tag_ids` 等持久化字段。
   - `list_categories` / `list_tags`：默认返回全部分类/标签（含暂无已发布文章的条目），`with_counts=true` 时显式返回 `total_num`（无已发布文章为 0），`with_counts=false` 时省略数量；同步更新 MCP 工具描述与初始化说明。
   - `upload_image`：MCP 请求体上限提升至 32MB（匹配 20MB 原图 Base64 约 27MB），去除 Base64 空白、增加长度上限与截断/超限错误提示，并在工具描述注明 20MB 限制。
   - `create_tag` / `update_tag`：验证空 `description` 可正常创建/清空、重复创建不会覆盖已有标签描述，补齐工具说明与友好错误文案，新增反馈回归测试覆盖全部场景。

52. **v3.6.1-beta.2 生产 Agent 反馈修复发布**：
   - 汇总第 51 项改动：文章 slug 检索/精确筛选、分类/标签全量列表与零计数、`upload_image` 请求体与 Base64 上限提示、`create_tag` 空描述与不覆盖说明、`create_article` 专题字段回读及回归测试。
   - 发布预发布版本 `v3.6.1-beta.2`，同步全部版本号声明与文档。

53. **管理后台站点配置文章写作规范预览**：
   - 「站点配置」页的「文章写作规范（Agent Prompt）」字段新增「预览」按钮，点击打开与写作提示词预览一致的弹窗样式。
   - 预览读取表单当前内容（包含未保存编辑），通过 `POST /api/v1/admin/markdown/preview` 渲染 Markdown；无内容时显示空状态，加载失败给出明确提示并关闭弹窗。
   - 将预览 HTML 清洗逻辑提取到 `admin/src/utils.js` 的 `sanitizePreviewHtml`，与写作提示词预览共用。

54. **管理后台关于页面弹窗预览**：
   - 「关于页面」的「预览」按钮改为打开弹窗预览，读取当前编辑中的 Markdown 正文并渲染，支持加载态、空内容提示与错误处理；关闭弹窗后可继续编辑。
   - 提取共享 `MarkdownPreviewModal` 组件，站点配置文章写作规范与关于页面共用同一弹窗预览样式，并在弹窗内统一执行 HTML 清洗。

55. **v3.6.1-beta.3 管理后台弹窗预览发布**：
   - 汇总第 53、54 项改动：站点配置文章写作规范弹窗预览、关于页面弹窗预览及共享 `MarkdownPreviewModal` 组件。
   - 发布预发布版本 `v3.6.1-beta.3`，同步全部版本号声明与文档。

56. **模型进化史单行搜索筛选与排序**：
   - 过滤区由多行标签芯片改为单行工具栏：关键词搜索、输出平台下拉、输出模型下拉与排序下拉并排展示，桌面端保持一行。
   - 搜索覆盖标题、平台、模型、创作背景、事件标题、作品日期与事件日期；排序支持最新发布、最早发布、按标题、按平台、按模型；清除筛选同步重置搜索、筛选与排序。
   - 移动端搜索独占一行、筛选与排序三列均分，保持无横向溢出。

57. **模型进化史页头精简**：
   - 移除模型进化史页头的小标题 `MODEL EVOLUTION`，仅保留页面标题与说明。

58. **模型进化史自定义下拉选项**：
   - 输出平台、输出模型与排序下拉由原生 `select` 改为自定义选项面板：沿用管理台风格的圆角面板、选项悬停高亮、当前项勾选标记与展开箭头旋转。
   - 支持点击外部/失焦关闭、键盘方向键切换、Home/End、Enter/Space 选择与 Esc 取消，选项面板按可用宽度自适应并支持移动端右对齐避免溢出。

59. **模型进化史事件时间排序**：
   - 排序选项移除「按标题」，新增「最新事件」「最早事件」；按 `event_date` 排序，没有关联事件日期的作品统一排在末尾，同日期按作品日期倒序兜底。

60. **v3.6.1-beta.4 模型进化史交互优化发布**：
   - 汇总第 56–59 项改动：模型进化史过滤区改为单行搜索、平台、模型与排序工具栏；下拉选择改为管理台风格自定义选项面板；排序新增最新/最早事件并移除按标题；移除页头 `MODEL EVOLUTION` 英文眉题，保留页面标题与说明。
   - 发布预发布版本 `v3.6.1-beta.4`，同步全部版本号声明与文档。

61. **管理后台统一收紧顶部留白**：
   - ProLayout 内容区顶部内边距由 24px 收紧为 12px，PageContainer 页头与标题行顶部内边距清零、页头底部间距由 16px 收紧为 12px。
   - 移动端页头同步移除顶部内边距，所有后台页面统一使用同一套顶部间距，页面标题整体上移且不改变内容区左右与底部间距。

62. **v3.6.1-beta.5 管理后台顶部留白优化发布**：
   - 汇总第 61 项改动：后台全站顶部间距统一收紧，页面标题距顶部由约 44px 调整为约 16px，桌面与移动端一致。
   - 发布预发布版本 `v3.6.1-beta.5`，同步全部版本号声明与文档。

63. **管理总览时段访问卡片同期口径**：
   - `StatsOverview` 新增 `hourly_elapsed_hours`、`hourly_elapsed_today_pv`、`hourly_elapsed_yesterday_pv`：按已过完整小时（0 点至当前小时前一小时，不含当前进行中小时）汇总今日与昨日同时段 PV。
   - 管理总览「时段访问分布」卡片底部改为「今日已过 / 昨日同时 / 环比」同期口径，复用环比样式并补充窄右栏响应式字号。

64. **v3.6.1-beta.6 管理总览时段访问同期口径发布**：
   - 汇总第 63 项改动：时段访问分布卡片改为今日已过/昨日同时/环比，新增接口字段并同步 OpenAPI、接口文档与测试。
   - 发布预发布版本 `v3.6.1-beta.6`，同步全部版本号声明与文档。

65. **移动端分页组件优化**：
   - `PageCut` 在手机端保留与桌面端一致的页码按钮、省略号和当前页高亮样式；仅小屏手机（≤420px）减少页码显示范围为 5 位（含首尾页和省略号），其余宽度保留 7 位，充分利用横向空间。
   - 手机端（≤600px）「上一页 / 下一页」隐藏文字仅显示图标按钮，整体保持单行不换行、不溢出；超窄屏（≤360px）进一步收紧按钮宽度与间距。

66. **v3.6.1-beta.7 移动端分页优化发布**：
   - 汇总第 65 项改动：移动端分页保留 PC 风格与图标导航，按屏幕宽度自适应 5/7 位页码范围，减少两侧无效留白。
   - 发布预发布版本 `v3.6.1-beta.7`，同步全部版本号声明与文档。

67. **归档页按年份整组分页**：
   - 新增 `ListArchiveArticles`：先按年份倒序统计已发布文章数量，再按 `page_size` 目标容量贪心合并连续年份为页，保证同一年份的所有文章始终出现在同一页。
   - 单一年份文章数超过 `page_size` 时该年份独占一页且不拆分（允许页面文章数超过目标值）；`/api/v1/archive` 返回的 `total`、`pages` 与实际年份分页一致，OpenAPI 与接口文档同步说明。

68. **v3.6.1-beta.8 归档按年份整组分页发布**：
   - 汇总第 67 项改动：归档页分页按年份整组规划，同一年份不跨页拆分，单一年份可独占一页且不截断；补充分组算法与存储层回归测试。
   - 发布预发布版本 `v3.6.1-beta.8`，同步全部版本号声明与文档。

69. **归档分页改为最小页容量合并策略**：
   - 修复小年份单独成页问题：从最新年份开始累计，只要当前页文章数少于 `page_size` 就继续并入下一年份，直到达到或超过目标才结束当前页。
   - 末尾剩余不足目标的年份组合并入前一页；仅全部文章总数不足 `page_size` 时允许单页小于目标；单一年份超过目标时仍独占一页不拆分。
   - 同步更新 `/api/v1/archive` 接口文档、OpenAPI 描述与回归测试。

70. **v3.6.1-beta.9 归档最小页容量合并发布**：
   - 汇总第 69 项改动：归档按年份整组累计至 `page_size` 目标后再翻页，末尾不足目标并入前一页，解决小年份单独成页问题。
   - 发布预发布版本 `v3.6.1-beta.9`，同步全部版本号声明与文档。

71. **导航页面标题文案更新**：
   - 前台导航页与后台导航页面的展示预览中，标题由「今天要去哪里？」改为「好收藏要分享！」。

72. **v3.6.1 正式版发布**：
   - 汇总 v3.6.1-beta.1 至 beta.9 及导航标题更新：GitHub 源码入口、管理后台弹窗预览、Agent 反馈修复与 MCP 工具完善、模型进化史筛选/排序优化、后台顶部留白统一、总览时段访问同期环比、移动端分页优化、归档按年份最小页容量分页、导航页标题文案更新。
   - 发布正式版 `v3.6.1`，同步全部版本号声明与文档。

73. **v3.6.2-beta.1 导航标题文案精简发布**：
   - 导航页标题由「好收藏就是要分享！」改为「好收藏要分享！」，前台导航页与后台导航展示预览同步更新。
   - 发布预发布版本 `v3.6.2-beta.1`，同步全部版本号声明与文档。

## 4. 后续可选事项

- 登录限流、密码复杂度策略与安全审计等增强。
- 反向代理 HTTPS / systemd 等生产部署示例可按实际运维环境单独维护。
- MCP 工具可按使用反馈继续补充资源级细粒度参数或输出 Schema。
