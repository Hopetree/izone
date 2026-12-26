# izone

TendCode 个人博客：**Go 单进程 + SQLite + Vue 3 公共前台 + React 管理后台**。前端构建产物内嵌到 Go 二进制，运行只需一个可执行文件或一个容器。

[![CI](https://github.com/Hopetree/izone/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/Hopetree/izone/actions/workflows/ci.yml)
[![Docker Release](https://github.com/Hopetree/izone/actions/workflows/docker-release.yml/badge.svg)](https://github.com/Hopetree/izone/actions/workflows/docker-release.yml)
[![Docker Hub](https://img.shields.io/badge/Docker%20Hub-hopetree%2Fizone-2496ED?style=flat-square&logo=docker&logoColor=white)](https://hub.docker.com/r/hopetree/izone)
[![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Vue](https://img.shields.io/badge/Vue-3-4FC08D?style=flat-square&logo=vuedotjs&logoColor=white)](https://vuejs.org/)
[![React](https://img.shields.io/badge/React-18-61DAFB?style=flat-square&logo=react&logoColor=black)](https://react.dev/)
[![SQLite](https://img.shields.io/badge/SQLite-3-003B57?style=flat-square&logo=sqlite&logoColor=white)](https://sqlite.org/)
[![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)](LICENSE)

![TendCode 首页](docs/screenshots/homepage.jpg)

## ✨ 特性

- **后端**：Go 1.27 + Gin + `modernc.org/sqlite`（纯 Go，无 CGO），SQLite WAL + FTS5 trigram 全文搜索
- **公共前台**：Vue 3 + Vite，文章 / 分类 / 标签 / 专题 / 归档 / 搜索 / 便签 / 友链 / 模型进化史；Markdown 支持代码高亮与分组、提示块、Mermaid、TOC、图片灯箱
- **管理后台**：React 18 + Ant Design 5 + ProComponents，内容管理、导航页面（分类 / 常用网站）、模型进化史作品与封面上传、Agent 问题反馈处理、写作提示词与审计日志、图床配置（本地 / S3 / GitHub / 自定义）、访问统计、修改密码
- **开放接口**：访问令牌（只读 / 管理，支持过期、轮换、吊销）、REST API `/api/v1`、OpenAPI `/openapi.json`、MCP 服务 `POST /mcp`（HTTP JSON-RPC 2.0，76 个工具，含写作提示词与 Agent 问题反馈闭环）
- **体验**：亮色 / 暗色 / 随系统三态主题，桌面 / 平板 / 手机响应式，统一 Ant Design 图标体系；支持 RSS `/feed/`、Sitemap、robots.txt；公开页面由 Go 服务端按路由注入 SEO 头部（标题、描述、canonical、OG/Twitter、JSON-LD）、对不存在资源返回真实 404，并对已知爬虫返回服务端直出的正文与内链 HTML（普通浏览器保持原 Vue SPA 不变）

## 📸 页面预览

| 文章详情页 | 归档页 |
| --- | --- |
| ![文章详情页](docs/screenshots/article-detail.jpg) | ![归档页](docs/screenshots/archive.jpg) |

| 友链页 | 管理员总览 |
| --- | --- |
| ![友链页](docs/screenshots/friends.jpg) | ![管理员总览](docs/screenshots/admin-dashboard.jpg) |

## 🚀 部署

### 🐳 Docker Hub 镜像

```bash
docker pull hopetree/izone:latest

cp .env.example .env   # 按需修改 IZONE_SITE_URL、IZONE_SECRET_KEY、IZONE_ADMIN_PASSWORD 等

docker run -d --name izone --restart unless-stopped \
  -p 8000:8000 \
  --env-file .env \
  -e IZONE_ADDR=:8000 \
  -e IZONE_DB_PATH=/app/data/izone.db \
  -e IZONE_MEDIA_DIR=/app/media \
  -v izone-data:/app/data \
  -v izone-media:/app/media \
  hopetree/izone:latest
```

- 镜像仓库：`hopetree/izone:latest` 与正式版本标签（如 `hopetree/izone:<版本号>`）
- 推送正式版 Git tag（`vX.Y.Z`）后，由 `.github/workflows/docker-release.yml` 自动构建并推送 Docker Hub
- 数据与媒体使用命名卷 `izone-data`、`izone-media` 持久化；首次启动自动建表并创建管理员
- 生产环境请通过外层 Nginx / 反向代理提供 HTTPS，并保留原有 `/cdn/` 代理路由

### 📦 Docker Compose

仓库根目录已提供可直接使用的 `docker-compose.yml`：

```bash
# 直接使用默认配置启动（会自动拉取 Docker Hub 镜像 hopetree/izone:latest）
docker compose up -d

# 正式部署建议先创建 .env 并修改站点地址、密钥与管理员密码
cp .env.example .env
# 编辑 .env 后重新执行
docker compose up -d
```

- 未创建 `.env` 时使用默认值即可启动体验；正式部署务必修改 `IZONE_SITE_URL`、`IZONE_SECRET_KEY`、`IZONE_ADMIN_PASSWORD`
- 数据与媒体使用命名卷 `izone-data`、`izone-media` 持久化；容器内固定 `IZONE_ADDR=:8000`、`IZONE_DB_PATH=/app/data/izone.db`、`IZONE_MEDIA_DIR=/app/media`
- 常用维护命令：`docker compose pull && docker compose up -d` 更新镜像，`docker compose logs -f izone` 查看日志，`docker compose down` 停止并保留数据卷
- 如需从源码构建本地镜像：`docker build -t hopetree/izone:latest .` 后再执行 `docker compose up -d`

### 💻 本地开发

环境要求：Go 1.27.5+、Node.js 20+。

```bash
make build      # 构建 web、admin 并编译 bin/izone
make test       # go test ./...
cp .env.example .env
./bin/izone
```

启动后访问：

- 公共站点：<http://localhost:8000/>
- 管理后台：<http://localhost:8000/admin/>（默认 `admin` / `admin123`，请通过环境变量修改）

## 📚 文档

- 设计文档：`docs/design/`
- 版本与 tag 规范：`VERSIONING.md`
- 数据迁移脚本：`tools/import_legacy_mysql.py`

## 📄 许可

[MIT License](LICENSE)
