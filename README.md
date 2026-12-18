# izone (Go + SQLite 重构版)

TendCode 个人博客的 Go 重构版本：**Go 单进程 + SQLite + Vue 3 SPA**。

- 分支：`refactor/go-sqlite`（从 `latest` 切出；旧 Django 代码暂时保留作对照，功能对齐并完成数据迁移后再删除）
- 公共前台：Vue 3 + Vite + Vue Router，构建产物 embed 进 Go 二进制
- 管理后台：独立 React 18 + Vite + Ant Design 5 + ProComponents（Ant Design Pro 风格）子工程 `admin/`，构建产物同样 embed 进 Go 二进制
- 最终运行时只有 Go 一个进程（Gin + `modernc.org/sqlite` 纯 Go，无需 CGO）
- 数据：SQLite（WAL 模式）+ FTS5 trigram 中文全文搜索，不再需要 MySQL / Redis / Celery
- 视觉：保留原页面排版结构（普通文章详情单栏、专题文章详情左中右三栏、列表 + 侧边栏、归档时间线等），样式已重写为基于 CSS 变量的现代设计系统，支持亮色 / 暗色 / 随系统三态主题与响应式
- 图标 / 代码高亮：全站统一使用 Ant Design 图标（公共前台封装为 `AppIcon`，后台使用 `@ant-design/icons`，Markdown 的 `icon:xxx` 同样渲染为内联 SVG 图标）；代码配色使用 `monokai-3.css`，代码块带语言标签与复制按钮

## 快速开始

```bash
# 1. 构建公共前台 + 管理后台并编译 Go 二进制（需要 Node.js 20+ 与 Go 1.27.5+）
make build          # 依次构建 web/、admin/，再 go build -o bin/izone .

# 2. 运行（首次启动会自动创建 SQLite 表和管理员账号）
cp .env.example .env   # 按需修改管理员密码、站点地址
./bin/izone
```

开发时前后端分离调试：

```bash
# 终端 1：Go API 服务（:8000）
go run .

# 终端 2：公共前台 Vite 开发服务器（:5173，已代理 /api /media /feed 等）
cd web && npm run dev

# 管理后台开发（另开终端，:5174，已代理 /api /media）
cd admin && npm run dev
```

## 环境变量

配置从环境变量或项目根目录 `.env` 读取（环境变量优先）。

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `IZONE_ADDR` | 监听地址 | `:8000` |
| `IZONE_DB_PATH` | SQLite 数据库文件 | `data/izone.db` |
| `IZONE_MEDIA_DIR` | 媒体/上传目录 | `media` |
| `IZONE_SITE_URL` | 站点完整地址（RSS/Sitemap/绝对链接） | `http://localhost:8000` |
| `IZONE_SECRET_KEY` | 管理员 Cookie 签名密钥（生产务必修改） | `izone-dev-secret-change-me` |
| `IZONE_ADMIN_USER` | 首次启动创建的管理员用户名 | `admin` |
| `IZONE_ADMIN_PASSWORD` | 首次启动创建的管理员密码 | `admin123` |
| `IZONE_DEBUG` | 输出请求日志 | `false` |

## 保留的博客功能

- 文章：Markdown（代码高亮、提示块、代码分组、Mermaid、表格横向滚动、任务列表、TOC、`~~删除线~~`、`icon:xxx` 图标）、置顶、草稿/发布、封面图、摘要、slugs、SEO meta
- 分类、标签、专题 → 主题 → 文章
- 首页（时间/热度排序、三列图文推荐位、侧边栏）、分类页、标签页、标签云、归档、搜索、专题列表/专题页/专题文章页（三栏）
- 在线工具 `/tool/`：仅保留纯前端工具——正则表达式测试、Markdown 编辑器、综合所得年度汇算、利率计算器、Base64 编解码、JSON/YAML 互转、时间戳转换
- 模型进化史 `/evolution/`：按模型/系列筛选作品卡片，新窗口打开沙箱化单文件 HTML 作品（`/evolution/<slug>/`）
- 关于页、友情链接展示 + 在线申请（后台审核）、便签笔记
- 浏览量统计（访客 30 分钟去重）、昨日热榜
- RSS `/feed/`、`/sitemap.xml`、`robots.txt`
- 统一管理后台 `/admin/`：文章、分类、标签、专题、主题、便签、友链、个人外链、关于页面、站点配置、图片上传、Markdown 预览

### 已砍掉的功能

评论与用户注册/OAuth/通知、导航网站、个人简历、流程图、端口大全、脚本分享平台、FeedHub/RSSHub 聚合、运动看板、时间线、打赏、独立管理台 `/console/`、死链页面、百度推送、友链自动巡检、Celery/Redis/MySQL 运行依赖、Django REST API 旧实现（新 REST API 已重写，见下）。首页轮播图与专题状态字段也已移除（迁移 005/006/007）。

## REST API 与 MCP

所有资源均提供 JSON API（前缀 `/api/v1/`）：

- 公开接口：`site/config`、`site/sidebar`、`articles`、`articles/{slug}`、`archive`、`categories`、`categories/{slug}`、`tags`、`tags/{slug}`、`subjects`、`subjects/{id}`、`topics`、`search`、`notes`、`menu-links`、`friend-links`、`friend-links/apply`、`about`
- 管理接口（登录 Cookie 鉴权）：`admin/login`、`admin/logout`、`admin/me`、`admin/dashboard`、`admin/upload`、`admin/markdown/preview`，以及 `admin/` 下 articles、categories、tags、subjects、topics、notes、friend-links、menu-links、about、site-config 的完整 CRUD

> MCP 管理接口按约定放在重构尾期实现：计划在现有资源 API 之上提供全部资源的 MCP 工具（工具列表 / 资源读取 / 增删改），设计记录见 `docs/design/05_Go_SQLite_refactor.md`。

## 数据迁移（重构完成后单独执行）

```bash
# 仅导入保留的博客数据，保留原 ID/slug；不导入评论、用户等已砍功能
python3 tools/import_legacy_mysql.py --sqlite data/izone.db

# 媒体文件直接复用旧 media/ 目录（无需转换）
```

迁移脚本通过 `mysql` 命令行读取旧库（环境变量 `IZONE_MYSQL_HOST/PORT/NAME/USER/PASSWORD`，默认连接本地 `izone` 库），目标 SQLite 表结构由脚本自动应用。执行前建议备份旧库和目标 `.db` 文件；导入后旧的 `/media/...` 路径和专题 ID（`/subject/<pk>/`）保持可用。

## 项目结构

```
main.go                       # Go 入口（embed web/dist）
internal/
  config/                     # 环境变量 / .env
  database/                   # SQLite 初始化与内嵌 SQL 迁移（migrations/*.sql）
  markdown/                   # goldmark + Chroma + 博客自定义扩展
  store/                      # 数据模型与查询
  server/                     # HTTP API、鉴权、SPA/媒体/静态、SEO
web/                          # Vue 3 公共前台 SPA
  public/static/blog/         # 图片、Mermaid、代码高亮配色等静态资源
  public/static/evolution/    # 模型进化史作品、封面与 catalog.json
  src/styles/public.css       # 公共前台全新设计系统（明暗主题 CSS 变量）
  src/views/                  # 公开页面（含在线工具、模型进化史）
admin/                        # React + Ant Design Pro 独立管理后台（base /admin/）
  src/pages/                  # 登录、总览、文章编辑、各资源 CRUD
tools/import_legacy_mysql.py  # 旧 MySQL → SQLite 迁移脚本
docs/design/05_Go_SQLite_refactor.md  # 重构范围与架构决策记录
```

旧的 Django 代码（`izone/`、`apps/`、`templates/` 等）暂时保留，仅作参照，后续会在确认后删除。

## 许可

[MIT License](LICENSE)
