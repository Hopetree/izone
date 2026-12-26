package server

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Hopetree/izone/internal/config"
	"github.com/Hopetree/izone/internal/store"
	"github.com/gin-gonic/gin"
)

type Server struct {
	cfg          config.Config
	store        *store.Store
	webFS        fs.FS
	adminFS      fs.FS
	assetsFS     fs.FS
	mdMu         sync.Mutex
	viewMu       sync.Mutex
	mdCache      map[string]mdCacheEntry
	viewSeen     map[string]time.Time
	analytics    *analyticsRecorder
	tokenMu      sync.Mutex
	tokenTouched map[int64]time.Time

	auditCleanupStop chan struct{}
	auditCleanupDone chan struct{}
	auditCleanupOnce sync.Once
}

type mdCacheEntry struct {
	body       string
	toc        string
	hasMermaid bool
}

func New(cfg config.Config, st *store.Store, webFS, adminFS fs.FS) *Server {
	assetsFS, _ := fs.Sub(webFS, "assets")
	srv := &Server{
		cfg:              cfg,
		store:            st,
		webFS:            webFS,
		adminFS:          adminFS,
		assetsFS:         assetsFS,
		mdCache:          make(map[string]mdCacheEntry),
		viewSeen:         make(map[string]time.Time),
		analytics:        newAnalyticsRecorder(st),
		tokenTouched:     make(map[int64]time.Time),
		auditCleanupStop: make(chan struct{}),
		auditCleanupDone: make(chan struct{}),
	}
	if st != nil {
		go srv.runAuditCleanupWorker()
	} else {
		close(srv.auditCleanupDone)
	}
	return srv
}

// Close flushes queued analytics events and stops background workers; call during graceful shutdown.
func (s *Server) Close() {
	s.closeAuditCleanupWorker()
	if s.analytics != nil {
		s.analytics.Close()
	}
}

// ginAdapter lets existing http.HandlerFunc handlers run inside Gin while
// preserving path parameters (Gin params are copied to Request.PathValue).
func ginAdapter(s *Server, h http.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, p := range c.Params {
			c.Request.SetPathValue(p.Key, p.Value)
		}
		h(c.Writer, c.Request)
	}
}

func ginWrap(h http.Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}

func (s *Server) Handler() http.Handler {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()
		if s.cfg.Debug {
			fmt.Printf("%s %s %d %s\n", c.Request.Method, c.Request.URL.RequestURI(), c.Writer.Status(), time.Since(start).Round(time.Millisecond))
		}
	})
	a := func(h http.HandlerFunc) gin.HandlerFunc { return ginAdapter(s, h) }

	api := r.Group("/api/v1")
	{
		// ---------- public API ----------
		api.GET("/site/config", a(s.handleSiteConfig))
		api.GET("/site/article-guidelines", a(s.handleArticleGuidelines))
		api.GET("/site/sidebar", a(s.handleSidebar))
		api.GET("/menu-links", a(s.handleMenuLinks))
		api.GET("/navigation", a(s.handleNavigation))
		api.GET("/topics", a(s.handleTopics))
		api.GET("/evolution-works", a(s.handleEvolutionWorksPublic))
		api.GET("/evolution-works/:slug", a(s.handleEvolutionWorkDetailPublic))
		api.GET("/articles", a(s.handleArticles))
		api.GET("/articles/:slug", a(s.handleArticleDetail))
		api.GET("/archive", a(s.handleArchive))
		api.GET("/categories", a(s.handleCategories))
		api.GET("/categories/:slug", a(s.handleCategoryDetail))
		api.GET("/tags", a(s.handleTags))
		api.GET("/tags/:slug", a(s.handleTagDetail))
		api.GET("/subjects", a(s.handleSubjects))
		api.GET("/subjects/:id", a(s.handleSubjectDetail))
		api.GET("/search", a(s.handleSearch))
		api.GET("/notes", a(s.handleNotes))
		api.GET("/friend-links", a(s.handleFriendLinks))
		api.POST("/friend-links/apply", a(s.handleFriendApply))
		api.GET("/about", a(s.handleAbout))
		api.POST("/stats/pageview", a(s.handleTrackPageView))

		// ---------- admin API ----------
		api.POST("/admin/login", a(s.handleAdminLogin))
		api.POST("/admin/logout", a(s.handleAdminLogout))
		api.GET("/admin/me", a(s.requireAdmin(s.handleAdminMe)))
		api.PUT("/admin/password", a(s.requireAdmin(s.handleAdminChangePassword)))
		api.GET("/admin/dashboard", a(s.requireAdmin(s.handleAdminDashboard)))
		api.GET("/admin/stats/overview", a(s.requireAdmin(s.handleAdminStatsOverview)))
		api.POST("/admin/markdown/preview", a(s.requireReadable(s.handleAdminMarkdownPreview)))
		api.POST("/admin/upload", a(s.requireAdmin(s.handleAdminUpload)))

		api.GET("/admin/articles", a(s.requireAdmin(s.handleAdminListArticles)))
		api.POST("/admin/articles", a(s.requireAdmin(s.handleAdminCreateArticle)))
		api.GET("/admin/articles/:id", a(s.requireAdmin(s.handleAdminGetArticle)))
		api.PUT("/admin/articles/:id", a(s.requireAdmin(s.handleAdminUpdateArticle)))
		api.DELETE("/admin/articles/:id", a(s.requireAdmin(s.handleAdminDeleteArticle)))

		api.GET("/admin/subjects", a(s.requireAdmin(s.handleAdminListSubjects)))
		api.POST("/admin/subjects", a(s.requireAdmin(s.handleAdminCreateSubject)))
		api.GET("/admin/subjects/:id", a(s.requireAdmin(s.handleAdminGetSubject)))
		api.PUT("/admin/subjects/:id", a(s.requireAdmin(s.handleAdminUpdateSubject)))
		api.DELETE("/admin/subjects/:id", a(s.requireAdmin(s.handleAdminDeleteSubject)))

		api.GET("/admin/categories", a(s.requireAdmin(s.handleAdminListCategories)))
		api.POST("/admin/categories", a(s.requireAdmin(s.handleAdminCreateCategory)))
		api.GET("/admin/categories/:id", a(s.requireAdmin(s.handleAdminGetCategory)))
		api.PUT("/admin/categories/:id", a(s.requireAdmin(s.handleAdminUpdateCategory)))
		api.DELETE("/admin/categories/:id", a(s.requireAdmin(s.handleAdminDeleteCategory)))

		api.GET("/admin/tags", a(s.requireAdmin(s.handleAdminListTags)))
		api.POST("/admin/tags", a(s.requireAdmin(s.handleAdminCreateTag)))
		api.GET("/admin/tags/:id", a(s.requireAdmin(s.handleAdminGetTag)))
		api.PUT("/admin/tags/:id", a(s.requireAdmin(s.handleAdminUpdateTag)))
		api.DELETE("/admin/tags/:id", a(s.requireAdmin(s.handleAdminDeleteTag)))

		api.GET("/admin/topics", a(s.requireAdmin(s.handleAdminListTopics)))
		api.POST("/admin/topics", a(s.requireAdmin(s.handleAdminCreateTopic)))
		api.GET("/admin/topics/:id", a(s.requireAdmin(s.handleAdminGetTopic)))
		api.PUT("/admin/topics/:id", a(s.requireAdmin(s.handleAdminUpdateTopic)))
		api.DELETE("/admin/topics/:id", a(s.requireAdmin(s.handleAdminDeleteTopic)))

		api.GET("/admin/notes", a(s.requireAdmin(s.handleAdminListNotes)))
		api.POST("/admin/notes", a(s.requireAdmin(s.handleAdminCreateNote)))
		api.GET("/admin/notes/:id", a(s.requireAdmin(s.handleAdminGetNote)))
		api.PUT("/admin/notes/:id", a(s.requireAdmin(s.handleAdminUpdateNote)))
		api.DELETE("/admin/notes/:id", a(s.requireAdmin(s.handleAdminDeleteNote)))

		api.GET("/admin/friend-links", a(s.requireAdmin(s.handleAdminListFriendLinks)))
		api.POST("/admin/friend-links", a(s.requireAdmin(s.handleAdminCreateFriendLink)))
		api.GET("/admin/friend-links/:id", a(s.requireAdmin(s.handleAdminGetFriendLink)))
		api.PUT("/admin/friend-links/:id", a(s.requireAdmin(s.handleAdminUpdateFriendLink)))
		api.DELETE("/admin/friend-links/:id", a(s.requireAdmin(s.handleAdminDeleteFriendLink)))

		api.GET("/admin/menu-links", a(s.requireAdmin(s.handleAdminListMenuLinks)))
		api.POST("/admin/menu-links", a(s.requireAdmin(s.handleAdminCreateMenuLink)))
		api.GET("/admin/menu-links/:id", a(s.requireAdmin(s.handleAdminGetMenuLink)))
		api.PUT("/admin/menu-links/:id", a(s.requireAdmin(s.handleAdminUpdateMenuLink)))
		api.DELETE("/admin/menu-links/:id", a(s.requireAdmin(s.handleAdminDeleteMenuLink)))

		api.GET("/admin/nav-categories", a(s.requireAdmin(s.handleAdminListNavCategories)))
		api.POST("/admin/nav-categories", a(s.requireAdmin(s.handleAdminCreateNavCategory)))
		api.GET("/admin/nav-categories/:id", a(s.requireAdmin(s.handleAdminGetNavCategory)))
		api.PUT("/admin/nav-categories/:id", a(s.requireAdmin(s.handleAdminUpdateNavCategory)))
		api.DELETE("/admin/nav-categories/:id", a(s.requireAdmin(s.handleAdminDeleteNavCategory)))
		api.GET("/admin/nav-links", a(s.requireAdmin(s.handleAdminListNavLinks)))
		api.POST("/admin/nav-links", a(s.requireAdmin(s.handleAdminCreateNavLink)))
		api.GET("/admin/nav-links/:id", a(s.requireAdmin(s.handleAdminGetNavLink)))
		api.PUT("/admin/nav-links/:id", a(s.requireAdmin(s.handleAdminUpdateNavLink)))
		api.DELETE("/admin/nav-links/:id", a(s.requireAdmin(s.handleAdminDeleteNavLink)))

		api.GET("/admin/about", a(s.requireAdmin(s.handleAdminGetAbout)))
		api.PUT("/admin/about", a(s.requireAdmin(s.handleAdminUpdateAbout)))
		api.GET("/admin/site-config", a(s.requireAdmin(s.handleAdminGetSiteConfig)))
		api.PUT("/admin/site-config", a(s.requireAdmin(s.handleAdminUpdateSiteConfig)))
		api.GET("/admin/image-host", a(s.requireAdminOnly(s.handleAdminGetImageHost)))
		api.PUT("/admin/image-host", a(s.requireAdminOnly(s.handleAdminUpdateImageHost)))
		api.GET("/admin/evolution-works", a(s.requireAdmin(s.handleAdminListEvolutionWorks)))
		api.POST("/admin/evolution-works", a(s.requireAdmin(s.handleAdminCreateEvolutionWork)))
		api.GET("/admin/evolution-works/:id", a(s.requireAdmin(s.handleAdminGetEvolutionWork)))
		api.PUT("/admin/evolution-works/:id", a(s.requireAdmin(s.handleAdminUpdateEvolutionWork)))
		api.DELETE("/admin/evolution-works/:id", a(s.requireAdmin(s.handleAdminDeleteEvolutionWork)))
		api.GET("/admin/docs/api", a(s.requireAdmin(s.handleAdminAPIDocs)))
		api.GET("/admin/docs/mcp", a(s.requireAdmin(s.handleAdminMCPDocs)))
		api.GET("/admin/tokens", a(s.requireAdminOnly(s.handleAdminListTokens)))
		api.POST("/admin/tokens", a(s.requireAdminOnly(s.handleAdminCreateToken)))
		api.POST("/admin/tokens/:id/rotate", a(s.requireAdminOnly(s.handleAdminRotateToken)))
		api.POST("/admin/tokens/:id/revoke", a(s.requireAdminOnly(s.handleAdminRevokeToken)))
		api.DELETE("/admin/tokens/:id", a(s.requireAdminOnly(s.handleAdminDeleteToken)))
		api.GET("/admin/feedback", a(s.requireAdminOnly(s.handleAdminListFeedback)))
		api.GET("/admin/feedback/:id", a(s.requireAdminOnly(s.handleAdminGetFeedback)))
		api.PUT("/admin/feedback/:id", a(s.requireAdminOnly(s.handleAdminUpdateFeedback)))
		api.DELETE("/admin/feedback/:id", a(s.requireAdminOnly(s.handleAdminDeleteFeedback)))
		api.POST("/admin/feedback/batch-delete", a(s.requireAdminOnly(s.handleAdminBatchDeleteFeedback)))

		api.GET("/admin/article-prompts", a(s.requireAdmin(s.handleAdminListArticlePrompts)))
		api.POST("/admin/article-prompts", a(s.requireAdmin(s.handleAdminCreateArticlePrompt)))
		api.GET("/admin/article-prompts/:id", a(s.requireAdmin(s.handleAdminGetArticlePrompt)))
		api.PUT("/admin/article-prompts/:id", a(s.requireAdmin(s.handleAdminUpdateArticlePrompt)))
		api.DELETE("/admin/article-prompts/:id", a(s.requireAdmin(s.handleAdminDeleteArticlePrompt)))

		api.GET("/admin/audit-logs", a(s.requireAdminOnly(s.handleAdminListAuditLogs)))
		api.POST("/admin/audit-logs/cleanup", a(s.requireAdminOnly(s.handleAdminCleanupAuditLogs)))
	}

	// ---------- MCP (JSON-RPC 2.0 over HTTP) ----------
	r.POST("/mcp", a(s.handleMCP))
	r.GET("/mcp", a(s.handleMCPGet))

	// ---------- SEO endpoints ----------
	r.GET("/feed/", a(s.handleRSS))
	r.GET("/sitemap.xml", a(s.handleSitemap))
	r.GET("/robots.txt", a(s.handleRobots))
	r.GET("/favicon.ico", a(s.handleFavicon))
	r.GET("/openapi.json", a(s.handleOpenAPI))
	r.GET("/api/v1/openapi.json", a(s.handleOpenAPI))
	r.GET("/evolution/:slug", a(s.handleEvolutionArtifact))
	r.GET("/evolution/:slug/", a(s.handleEvolutionArtifact))
	r.HEAD("/evolution/:slug", a(s.handleEvolutionArtifact))
	r.HEAD("/evolution/:slug/", a(s.handleEvolutionArtifact))

	// ---------- media ----------
	r.GET("/media/*filepath", ginWrap(http.StripPrefix("/media/", s.mediaHandler())))
	r.GET("/cdn/*filepath", ginWrap(http.StripPrefix("/cdn/", s.cdnHandler())))
	r.HEAD("/media/*filepath", ginWrap(http.StripPrefix("/media/", s.mediaHandler())))
	r.HEAD("/cdn/*filepath", ginWrap(http.StripPrefix("/cdn/", s.cdnHandler())))

	// ---------- SPA fallback ----------
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			writeError(c.Writer, http.StatusNotFound, "接口不存在")
			return
		}
		s.handleSPA(c.Writer, c.Request)
	})

	return r
}

func (s *Server) mediaHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if strings.Contains(name, "..") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=604800")
		http.ServeFile(w, r, s.cfg.MediaDir+"/"+name)
	})
}

func (s *Server) cdnHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if strings.Contains(name, "..") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=604800")
		http.ServeFile(w, r, s.cfg.MediaDir+"/cdn/"+name)
	})
}

// handleSPA serves embedded Vite assets for the public site and the separate
// React admin app (/admin), falling back to their index.html files.
func (s *Server) handleSPA(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.NotFound(w, r)
		return
	}
	p := r.URL.Path

	// React admin app (React + Ant Design Pro), built with base "/admin/".
	if p == "/admin" || strings.HasPrefix(p, "/admin/") {
		rel := strings.TrimPrefix(strings.TrimPrefix(p, "/admin"), "/")
		if rel != "" && (strings.HasPrefix(rel, "assets/") || strings.Contains(rel[strings.LastIndex(rel, "/")+1:], ".")) {
			if _, err := fs.Stat(s.adminFS, rel); err != nil {
				http.NotFound(w, r)
				return
			}
			if strings.HasPrefix(rel, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				w.Header().Set("Cache-Control", "public, max-age=86400")
			}
			http.ServeFileFS(w, r, s.adminFS, rel)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, s.adminFS, "index.html")
		return
	}

	// Public Vue SPA.
	if strings.HasPrefix(p, "/static/") || strings.HasPrefix(p, "/assets/") {
		if _, err := fs.Stat(s.webFS, strings.TrimPrefix(p, "/")); err != nil {
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(p, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=86400")
		}
		http.FileServer(http.FS(s.webFS)).ServeHTTP(w, r)
		return
	}
	last := p
	if idx := strings.LastIndex(p, "/"); idx >= 0 {
		last = p[idx+1:]
	}
	if strings.Contains(last, ".") && !strings.HasPrefix(p, "/article/") && !strings.HasPrefix(p, "/subject/article/") {
		http.NotFound(w, r)
		return
	}
	meta, status := s.buildSEOMeta(r)
	s.serveSPAHTML(w, r, meta, status)
}

func (s *Server) serveSPAHTML(w http.ResponseWriter, r *http.Request, meta seoMeta, status int) {
	index, err := fs.ReadFile(s.webFS, "index.html")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	body := []byte(renderSEOIndex(string(index), meta))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	if r.Method == http.MethodHead {
		// 标记响应已写入，避免 Gin 对 HEAD 404 追加默认文本响应体。
		_, _ = w.Write(nil)
		return
	}
	_, _ = w.Write(body)
}

func (s *Server) handleFavicon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFileFS(w, r, s.webFS, "static/blog/img/favicon.ico")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 8<<20))
	return dec.Decode(dst)
}

func queryInt(r *http.Request, key string, def int) int {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func queryBool(r *http.Request, key string) bool {
	v := strings.ToLower(strings.TrimSpace(r.URL.Query().Get(key)))
	return v == "1" || v == "true" || v == "yes"
}

func queryInt64List(r *http.Request, key string) ([]int64, error) {
	ids := make([]int64, 0)
	seen := map[int64]bool{}
	for _, raw := range r.URL.Query()[key] {
		for _, part := range strings.Split(raw, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			id, err := strconv.ParseInt(part, 10, 64)
			if err != nil || id <= 0 {
				return nil, fmt.Errorf("invalid %s", key)
			}
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	return ids, nil
}

func pathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}
