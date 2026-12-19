# izone

TendCode 个人博客：**Go 单进程 + SQLite + Vue 3 公共前台 + React 管理后台**。前端构建产物内嵌到 Go 二进制，运行只需一个可执行文件或一个容器。

![TendCode 首页](docs/screenshots/homepage.jpg)

## 特性

- **后端**：Go 1.27 + Gin + `modernc.org/sqlite`（纯 Go，无 CGO），SQLite WAL + FTS5 trigram 全文搜索
- **公共前台**：Vue 3 + Vite，文章 / 分类 / 标签 / 专题 / 归档 / 搜索 / 便签 / 友链 / 模型进化史；Markdown 支持代码高亮与分组、提示块、Mermaid、TOC、图片灯箱
- **管理后台**：React 18 + Ant Design 5 + ProComponents，内容管理、模型进化史作品与封面上传、图床配置（本地 / S3 / GitHub / 自定义）、访问统计、修改密码
- **开放接口**：访问令牌（只读 / 管理，支持过期、轮换、吊销）、REST API `/api/v1`、OpenAPI `/openapi.json`、MCP 服务 `POST /mcp`（HTTP JSON-RPC 2.0，54 个工具）
- **体验**：亮色 / 暗色 / 随系统三态主题，桌面 / 平板 / 手机响应式，统一 Ant Design 图标体系；支持 RSS `/feed/`、Sitemap、robots.txt

## 页面预览

| 文章详情 | 专题文章 |
| --- | --- |
| ![文章详情](docs/screenshots/article-detail.jpg) | ![专题文章](docs/screenshots/subject-article.jpg) |

| 专题专栏 | 模型进化史 |
| --- | --- |
| ![专题专栏](docs/screenshots/subjects.jpg) | ![模型进化史](docs/screenshots/evolution.jpg) |

| 博客归档 | 管理后台登录 |
| --- | --- |
| ![博客归档](docs/screenshots/archive.jpg) | ![管理后台登录](docs/screenshots/admin-login.jpg) |

## 部署

### Docker Hub 镜像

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

### Docker Compose

```bash
cp docker-compose.example.yml docker-compose.yml
cp .env.example .env
# 按实际环境修改 docker-compose.yml 与 .env
docker compose up -d
```

`docker-compose.example.yml` 为参考模板；仓库 `.gitignore` 已忽略本地 `docker-compose.yml`。镜像内固定 `IZONE_ADDR=:8000`、`IZONE_DB_PATH=/app/data/izone.db`、`IZONE_MEDIA_DIR=/app/media`。

### 本地开发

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

## 文档

- 设计文档：`docs/design/`
- 版本与 tag 规范：`VERSIONING.md`
- 数据迁移脚本：`tools/import_legacy_mysql.py`

## 许可

[MIT License](LICENSE)
