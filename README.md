# izone (Go + SQLite 重构版)

TendCode 个人博客的 Go 重构版本：**Go 单进程 + SQLite + Vue 3 公共前台 + React 独立管理后台**。

- 公共前台：Vue 3 + Vite + Vue Router，构建产物 `web/dist` 内嵌进 Go 二进制
- 管理后台：独立 React 18 + Vite + Ant Design 5 + ProComponents（Ant Design Pro 风格）工程 `admin/`，构建产物 `admin/dist` 同样内嵌
- 最终运行时只有 Go 一个进程（Gin + `modernc.org/sqlite` 纯 Go，无需 CGO）
- 数据：SQLite（WAL）+ FTS5 trigram 全文搜索，不再需要 MySQL / Redis / Celery
- 接口：完整 REST API `/api/v1/...` + MCP 服务 `POST /mcp`（HTTP JSON-RPC 2.0，54 个工具），统一使用可设置过期时间与只读 / 管理角色的访问令牌认证
- 视觉：保留原页面排版结构（普通文章详情单栏、专题文章详情左中右三栏、列表 + 侧边栏、归档时间线等），CSS 变量设计系统，亮色 / 暗色 / 随系统三态主题，桌面 / 平板 / 手机全端响应式；图标统一使用 Ant Design 图标体系，站点品牌标识为午夜墨蓝「笔尖 T」徽记
- 封面图：文章封面统一按 **5:3** 比例设计输出（推荐尺寸 **500×300**），前后台封面容器均按 5:3 裁切展示

## 快速开始

```bash
# 需要 Node.js 20+ 与 Go 1.27.5+
make build          # 依次构建 web/、admin/，再 go build -o bin/izone .

cp .env.example .env   # 按需修改管理员密码、站点地址等
./bin/izone
```

启动后访问：

- 公共站点：http://localhost:8000/
- 管理后台：http://localhost:8000/admin/ （默认账号 `admin` / `admin123`，请通过环境变量修改）
- 接口文档：管理后台「开发与对接 → 接口文档」
- MCP 对接：管理后台「开发与对接 → MCP 对接」

开发时前后端分离调试：

```bash
go run .                         # 终端 1：Go API 服务 :8000

cd web && npm run dev            # 终端 2：公共前台 Vite :5173（已代理 /api /media /feed 等）
cd admin && npm run dev          # 终端 3：管理后台 Vite :5174（已代理 /api /media，base /admin/）
```

## 环境变量

配置从环境变量或项目根目录 `.env` 读取（环境变量优先）。

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `IZONE_ADDR` | 监听地址 | `:8000` |
| `IZONE_PORT` | Docker Compose 宿主机映射端口（仅 Compose 使用） | `8000` |
| `IZONE_DB_PATH` | SQLite 数据库文件 | `data/izone.db` |
| `IZONE_MEDIA_DIR` | 媒体/上传目录 | `media` |
| `IZONE_SITE_URL` | 站点完整地址（RSS/Sitemap/绝对链接/图床本地 URL/后台 Cookie Secure 判断） | `http://localhost:8000` |
| `IZONE_SECRET_KEY` | 管理后台会话 Cookie 签名密钥（生产务必修改） | `izone-dev-secret-change-me` |
| `IZONE_ADMIN_USER` | 首次启动创建的管理员用户名 | `admin` |
| `IZONE_ADMIN_PASSWORD` | 首次启动创建的管理员密码 | `admin123` |
| `IZONE_DEBUG` | 输出请求日志 | `false` |
| `IZONE_LOGO_NAME` / `IZONE_SITE_END_TITLE` 等 | 站点默认配置（可被后台站点配置覆盖） | 见 `internal/config/config.go` |

## 功能范围

### 公共站点

- 首页：时间/热度排序、三列图文推荐位（移动端横向滑动）、侧边栏统计/昨日热榜/分类/标签云、分页列表
- 文章详情：单栏阅读、代码高亮与复制、代码分组、提示块、Mermaid、图片灯箱、版权声明、上下篇
- 专题：专题列表、专题详情、专题文章三栏阅读页（移动端折叠专题目录）、打印/导出 PDF
- 分类 / 标签 / 标签云 / 归档 / 站内搜索
- 便签笔记、友情链接展示与在线申请、关于页面
- 模型进化史 `/evolution/`：作品元数据、作品封面与单文件 HTML 存储在数据库（后台可上传 .html/.htm 与封面图；封面通过图床上传，建议截取作品首屏完整一屏 SVG 效果，列表按 16:10 完整展示不裁切；支持独立访问 `slug`、作品标题、作品日期、输出平台、输出模型、创作背景、可选事件标题与事件日期，`slug` 默认取作品原文件名去掉扩展名且全局唯一；`description` 记录作品创建背景（例如为验证本次模型而创建），前台展示在事件下方；中文长度校验：标题 ≤10、背景 ≤80、事件标题 ≤20，英文字母按 0.5 计）；前台按输出平台/模型筛选简洁封面卡片，点击卡片新窗口打开沙箱化单文件 HTML 作品 `/evolution/<slug>/`
- RSS `/feed/`、`/sitemap.xml`、`robots.txt`

### 管理后台

- 后台页面登录认证（HttpOnly 签名 Cookie，30 天有效；HTTPS 自动 Secure；仅作为后台内部会话，不作为对外 API 文档认证方式）
- 修改密码：侧栏菜单「修改密码」页面校验当前密码后更新登录密码（新密码至少 8 个字符、最多 72 字节且不能与当前密码相同），对应 `PUT /api/v1/admin/password` 与 MCP `change_password`，只读令牌不可调用
- 总览：内容统计、今日/昨日/区间访问统计、每日明细、小时分布、页面分布、热门文章排行；左侧菜单底部展示当前构建版本号（构建时读取根目录 `VERSION`，必须与 Git tag 一致）
- 文章管理（Markdown 编辑/预览、封面 5:3 预览）、分类、标签、专题、主题、便签、友链、个人外链、模型进化史（HTML 作品与首屏封面上传/编辑、slug 与创作背景维护）
- 关于页面与站点配置
- 图床配置：支持本地存储（默认）、S3 兼容对象存储（AWS / R2 / MinIO 等）、GitHub 仓库图床与自定义上传接口；可配置后台上传测试，密钥读取脱敏、留空保存保持原值
- 访问令牌管理：创建 / 轮换 / 吊销 / 删除访问令牌，支持设置过期时间与只读 / 管理角色，明文令牌仅在创建或轮换时显示一次
- 接口文档与 MCP 对接文档页面（对接方式 + 按功能分类的能力清单，仅展示访问令牌认证）
- 亮/暗/随系统主题（与公共前台共享 `izone_theme`），全端自适应；移动端公共前台提供底部标签栏与安全区适配，管理后台文档能力清单在手机上切换为卡片列表

### 已移除的功能

评论与用户注册/OAuth/通知、在线工具、导航网站、个人简历、流程图、端口大全、脚本分享平台、FeedHub/RSSHub 聚合、运动看板、时间线、打赏、独立管理台 `/console/`、死链页面、百度推送、友链自动巡检、首页轮播图、专题状态字段、文章关键词、项目页、Celery/Redis/MySQL 运行依赖。

## 访问统计

- 文章阅读由详情接口 `?track=1` 统计；非文章页面由前台路由切换上报 `/api/v1/stats/pageview`
- 访客 Cookie + 30 分钟内存去重；管理员与常见爬虫 UA 不计入
- 事件入内存队列（cap 8192），后台单 worker 每 500ms 或 128 条聚合后单事务写入 SQLite，不阻塞用户请求；优雅关闭时刷新队列
- 统计表：`article_daily_views`、`page_daily_views`、`daily_visitors`、`visit_hourly`；区间 UV 为区间内去重访客

## REST API 与 MCP

- 所有 REST API 前缀为 `/api/v1`，管理接口与 MCP 统一使用访问令牌 `Authorization: Bearer <访问令牌>`（也兼容 `X-API-Token`）；管理后台页面会话由内部 Cookie 维护，不作为对外接口文档的认证方式
- 访问令牌在管理后台「开发与对接 → 访问令牌」页面创建，可设置过期时间（7/30/90/365 天、自定义时间或永不过期）与只读 / 管理两种角色；数据库仅保存 SHA-256 哈希，明文令牌只在创建或轮换时显示一次；支持轮换（旧令牌立即失效）与吊销（立即失效并保留吊销记录）
- 只读令牌仅可调用只读接口与只读 MCP 工具；管理令牌可调用全部接口、执行写入与管理令牌
- MCP 端点：`POST /mcp`，HTTP JSON-RPC 2.0（`initialize` / `notifications/*` / `ping` / `tools/list` / `tools/call`）；`tools/list` 会按当前令牌角色过滤工具
- MCP 工具共 54 个（只读 23 / 写入 31，13 个分类）：文章(5)、分类与标签(10)、专题与主题(10)、便签/友链/外链(15)、模型进化史(5)、关于页面与站点配置(4)、图床(1)、系统与统计(4，含 `change_password`)
- 实时文档见管理后台 `/admin/api-docs`（89 个接口能力 / 16 个分类）与 `/admin/mcp-docs`（MCP 54 个工具 / 13 个分类），按资源维度分类展示并标注权限与最低角色；静态说明见 `docs/design/04_API_接口文档.md`
- 图片上传：`POST /api/v1/admin/upload` 与 MCP `upload_image` 使用当前图床配置，返回 `{url, markdown, provider, path, filename}`（直接访问 URL 与 Markdown 图片链接）；图床配置通过后台「站点设置 → 图床配置」或 `GET/PUT /api/v1/admin/image-host`（仅管理令牌）读写
- 面向 AI Agent 的 REST API JSON：`GET /openapi.json`（OpenAPI 3.0.3，同时提供 `/api/v1/openapi.json`），包含全部 89 个操作的路径、查询/路径参数、请求体字段、响应结构、安全认证方案与字段说明；MCP 侧通过 `POST /mcp` 的 `tools/list` 读取工具清单与输入 Schema。模型进化史创建/更新包含 `slug`、`cover_image`、`description`（创作背景）等字段，后台与 MCP 工具 Schema 均标注字段用途与填写说明（`upload_image` 可先上传封面，`description` 为创建背景而非作品内容描述）
- 文档分工：管理后台文档页面向人类了解平台能力与对接方式；`/openapi.json` 与 MCP `tools/list` 面向 Agent 读取字段级参数、请求与响应说明

## 数据迁移

```bash
# 从旧 MySQL 导入保留数据，保留原 ID/slug；不导入评论、用户等已砍功能
IZONE_MYSQL_HOST=127.0.0.1 IZONE_MYSQL_PORT=3306 IZONE_MYSQL_NAME=izone \
IZONE_MYSQL_USER=root IZONE_MYSQL_PASSWORD=python \
python3 tools/import_legacy_mysql.py --sqlite data/izone.db

# 媒体文件直接复用旧 media/ 目录（无需转换）
```

迁移脚本通过 `mysql --default-character-set=utf8mb4` 读取旧库（环境变量 `IZONE_MYSQL_HOST/PORT/NAME/USER/PASSWORD`）。脚本会先创建/补齐内嵌 SQL 迁移（已应用的迁移会跳过，可安全对已有库再次导入数据），导入的分类、标签、专题、主题、文章、文章标签、便签、友链、关于页、站点配置与个人外链会保留原 ID、slug、时间与累计阅读量；旧默认封面/Logo 路径会转为空字符串由前台样式化占位，`author_id` 关联管理员 `id=1`（首次启动 Go 服务会自动创建）。执行前建议备份目标 `.db` 文件；导入后旧的 `/media/...` 路径和专题 ID（`/subject/<pk>/`）保持可用。

> **`/cdn/...` 资源**：历史文章正文与部分文章封面引用 `/cdn/...`（绝对地址或相对路径），生产媒体备份只包含 `media/` 目录，不包含 `media/cdn/`。部署采用保留 Nginx/CDN 对 `/cdn/` 的原有代理/回源路由方案；后续新上传的图床图片也使用同一 `/cdn` 前缀访问（S3 图床的「公开访问域名」可填写带路径的同域地址，例如 `https://your-domain/cdn`）。旧每日 PV/UV 流水表不迁移，文章累计阅读量保留，新访问统计从切换后开始累计。

## Docker Compose 部署（参考模板）

根目录提供部署参考模板 `docker-compose.example.yml`，**不作为正式部署文件直接使用**。部署时复制为本地 `docker-compose.yml`（已加入 `.gitignore`，不提交）并按实际环境修改（多阶段镜像内嵌公共前台与管理后台，Alpine 非 root 运行，数据与媒体使用命名卷持久化）。

```bash
cp docker-compose.example.yml docker-compose.yml
cp .env.example .env   # 生产务必修改 IZONE_SECRET_KEY、IZONE_ADMIN_PASSWORD、IZONE_SITE_URL 等
docker compose up -d --build
docker compose ps
docker compose logs -f izone
```

- 复制后的本地 `docker-compose.yml` 可按部署环境自由调整（端口、卷、资源限制、网络等），不再提交到仓库。
- 首次启动自动建表并创建管理员；`.env` 中的 `IZONE_SITE_URL`、`IZONE_SECRET_KEY`、`IZONE_ADMIN_*`、站点默认配置等会传入容器。
- 宿主机映射端口由 `.env` 的 `IZONE_PORT` 控制（默认 `8000`）；容器内固定 `IZONE_ADDR=:8000`、`IZONE_DB_PATH=/app/data/izone.db`、`IZONE_MEDIA_DIR=/app/media`。
- 持久化卷：`izone-data` 挂载 `/app/data`（SQLite 数据库），`izone-media` 挂载 `/app/media`（上传与媒体文件）；容器通过 `wget /robots.txt` 做健康检查，重启策略 `unless-stopped`。
- 修改 `.env` 后执行 `docker compose up -d` 重建容器使环境变量生效；更新代码后执行 `docker compose up -d --build`。
- Compose 只运行 `izone` 应用服务；生产环境仍由外层 Nginx 反向代理提供 HTTPS 并保留 `/cdn/` 的原有代理/回源路由。

直接使用 Docker 命令（备用）：

```bash
docker build -t izone:latest .
docker run -d -p 8000:8000 \
  -v izone-data:/app/data -v izone-media:/app/media \
  -e IZONE_SITE_URL=https://your-domain -e IZONE_SECRET_KEY=change-me \
  izone:latest
```

多阶段构建会依次完成公共前台与管理后台构建、Go 静态编译，并打包为 Alpine 运行镜像。

## 项目结构

```
main.go                         # Go 入口（embed web/dist + admin/dist，优雅关闭）
internal/
  config/                       # 环境变量 / .env
  database/                     # SQLite 初始化与内嵌 SQL 迁移（migrations/*.sql）
  markdown/                     # goldmark + Chroma + 博客自定义扩展 + 内联图标数据
  store/                        # 数据模型、查询与统计聚合
  server/                       # Gin 路由、公开/管理 API、MCP、文档元数据、统计队列、上传、SEO
web/                            # Vue 3 公共前台 SPA
  public/static/                # 必要静态资源（Mermaid、Favicon/品牌 Logo、模型进化史种子封面）
  src/styles/public.css         # 公共前台设计系统（明暗主题 + 响应式）
  src/views/                    # 页面
admin/                          # React + Ant Design Pro 独立管理后台（base /admin/）
  src/pages/                    # 总览、文章、CRUD、模型进化史、站点设置、图床配置、接口文档、MCP 对接
docs/design/                    # PRD / TDD / ERD / API 文档 / 重构记录
tools/import_legacy_mysql.py    # 旧 MySQL → SQLite 迁移脚本
Dockerfile                      # 多阶段构建
docker-compose.example.yml    # Docker Compose 部署参考模板（复制为本地 docker-compose.yml 后按需修改）
VERSION                         # 版本号唯一来源（与管理后台显示及 git tag 一致）
.github/workflows/ci.yml        # 版本校验 + 前端构建 + Go 测试 + 二进制构建
.github/workflows/docker-release.yml # 正式版 tag 触发构建并推送镜像到 Docker Hub
```

旧 Django 代码已清理完毕。详细设计文档见 `docs/design/`，版本与 tag 规则见根目录 `VERSIONING.md`（`docs/design/06_版本与发布规范.md` 保留为历史说明）。

## 许可

[MIT License](LICENSE)
