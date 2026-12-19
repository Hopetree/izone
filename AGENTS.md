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

- **文章封面图**：统一按 **5:3** 比例输出（建议 1000×600）。前台文章列表/推荐卡片容器与后台封面预览均使用 5:3；新增展示位置必须遵守该比例。
- **图标**：统一使用 Ant Design 图标体系。公共前台通过 `web/src/components/AppIcon.vue` 封装 `@ant-design/icons-vue`；Markdown 的 `icon:xxx` 通过 `internal/markdown/icons_data.go` 输出内联 SVG（不要恢复 Font Awesome 字体/CSS）。
- **主题**：公共前台与管理后台统一使用 localStorage key `izone_theme`（`light|dark|system`），CSS 通过 `html[data-theme]` 切换；新增组件颜色使用 CSS 变量。
- **响应式**：同一套前端适配桌面/平板/手机。当前导航在 `<1200px` 折叠为菜单；页面布局在 `<=1024/960/720/520px` 调整；修改 UI 后需在 Mac（1440×900）、iPad（1024×768 / 768×1024）、iPhone（390×844）视口验证无横向溢出。
- **Markdown**：渲染在 `internal/markdown/markdown.go`；支持提示块、代码分组、Mermaid、表格滚动、任务列表、TOC、`icon:xxx`；文章渲染缓存使用独立锁。
- **访问统计**：文章详情仅在 `?track=1` 时统计；非文章页面由前台 `router.js` 上报 `/api/v1/stats/pageview`。请求线程只做校验/30 分钟去重并入队，`analyticsRecorder` 后台 worker 每 500ms 或 128 条事件聚合单事务写入 SQLite；不要改回请求内多次同步写库。区间 UV 用 `COUNT(DISTINCT visitor_id)`。
- **认证与访问令牌**：管理员密码 bcrypt；Cookie `izone_admin` 为 HMAC-SHA256 签名 HttpOnly Cookie（30 天有效，HTTPS 自动 Secure）。平台访问令牌存 `api_tokens` 表（迁移 008/009，仅保存 SHA-256 哈希与展示前缀，支持 `expires_at` 过期时间、`revoked_at` 吊销时间、`readonly` 只读与 `admin` 管理两种角色，明文仅在创建或轮换响应返回一次）。支持轮换（原地替换哈希、旧令牌立即失效，已吊销/过期不可轮换）与吊销（记录 `revoked_at`、立即失效但保留记录，可幂等调用或删除）。请求通过 `Authorization: Bearer <token>` 或 `X-API-Token` 鉴权；管理 API 中只读令牌仅允许 GET（`POST /admin/markdown/preview` 为非变更特例放行），写入与令牌管理需要管理角色；MCP `tools/list` 按令牌角色过滤（只读令牌仅返回只读工具），`tools/call` 拒绝只读令牌调用写入工具。不要再使用环境变量配置 MCP Token。
- **MCP 与文档**：`POST /mcp` 为 HTTP JSON-RPC 2.0（无 SSE）；工具定义与 `/api/v1/admin/docs/mcp` 文档同源（`internal/server/mcp.go` / `docs.go`），REST 端点文档元数据在 `docs.go`。管理后台文档页使用 `CapabilityList` 按资源维度分类侧栏 + 能力表格（名称/分类/用途/权限/最低角色）展示，用途列完整换行不省略；新增/修改接口或 MCP 工具时同步更新文档元数据、权限/最低角色字段、`docs/design/04_API_接口文档.md` 与管理后台文档页验证。
- **面向 Agent 的 OpenAPI**：`GET /openapi.json`（及别名 `/api/v1/openapi.json`）由 `internal/server/openapi.go` 从同一份端点清单生成 OpenAPI 3.0.3 JSON，包含全部 81 个操作的路径/参数/requestBody/responses、`security`（AdminCookie/BearerToken）、`x-permission`/`x-min-role` 与 `components.schemas` 字段说明；MCP `tools/list` 提供字段级工具 Schema。新增/修改接口时同步维护 `openAPIOperationDetails`/`oaSchemas()` 并运行 `internal/server/openapi_test.go`（校验操作数量、响应说明、请求/响应 Schema 与 `$ref` 可解析）。
- **模型进化史**：清单/封面/单文件作品位于 `web/public/static/evolution/`；`/evolution/:slug/` 由 Go 读取内嵌文件并返回 CSP sandbox 响应。
- **前台构建产物**：`web/dist`、`admin/dist` 不提交（仅 `.gitkeep`），由 `npm run build` 生成后供 `go build` 内嵌。
- **上传**：图片上传最大 20MB，支持 png/jpg/jpeg/gif/webp/ico；媒体写入 `media/` 并映射 `/media/*`。MCP 的 `upload_image` 复用同一保存逻辑。

## Git 与工作流

- 主分支 `latest`；仓库有两个 remote（origin 为部署构建源）。
- **改完代码默认只保留在本地：不要主动 push 到远程，更不要主动部署生产。** 推送和部署只在用户明确要求时执行。
- commit message 遵循 conventional 格式 + 中文描述，如 `feat(blog): ...`、`fix(admin): ...`、`perf(stats): ...`、`chore: ...`。
- 改动后至少运行 `go test ./...`、`go vet ./...`（或 `make build`）；前端改动需重新构建对应工程再构建 Go 二进制并做页面冒烟验证。
- 文档（`README.md`、`docs/design/`）与代码行为保持一致；不要将运维敏感信息写入仓库文件。
