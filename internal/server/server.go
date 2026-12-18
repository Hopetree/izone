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
)

type Server struct {
	cfg        config.Config
	store      *store.Store
	webFS      fs.FS
	assetsFS   fs.FS
	mu         sync.Mutex
	mdCache    map[string]mdCacheEntry
	viewSeen   map[string]time.Time
	clientIPMu sync.Mutex
}

type mdCacheEntry struct {
	body       string
	toc        string
	hasMermaid bool
}

func New(cfg config.Config, st *store.Store, webFS fs.FS) *Server {
	assetsFS, _ := fs.Sub(webFS, "assets")
	return &Server{
		cfg:      cfg,
		store:    st,
		webFS:    webFS,
		assetsFS: assetsFS,
		mdCache:  make(map[string]mdCacheEntry),
		viewSeen: make(map[string]time.Time),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// ---------- public API ----------
	mux.HandleFunc("GET /api/v1/site/config", s.handleSiteConfig)
	mux.HandleFunc("GET /api/v1/site/sidebar", s.handleSidebar)
	mux.HandleFunc("GET /api/v1/menu-links", s.handleMenuLinks)
	mux.HandleFunc("GET /api/v1/carousels", s.handleCarousels)
	mux.HandleFunc("GET /api/v1/keywords", s.handleKeywords)
	mux.HandleFunc("GET /api/v1/topics", s.handleTopics)
	mux.HandleFunc("GET /api/v1/articles", s.handleArticles)
	mux.HandleFunc("GET /api/v1/articles/{slug}", s.handleArticleDetail)
	mux.HandleFunc("GET /api/v1/archive", s.handleArchive)
	mux.HandleFunc("GET /api/v1/categories", s.handleCategories)
	mux.HandleFunc("GET /api/v1/categories/{slug}", s.handleCategoryDetail)
	mux.HandleFunc("GET /api/v1/tags", s.handleTags)
	mux.HandleFunc("GET /api/v1/tags/{slug}", s.handleTagDetail)
	mux.HandleFunc("GET /api/v1/subjects", s.handleSubjects)
	mux.HandleFunc("GET /api/v1/subjects/{id}", s.handleSubjectDetail)
	mux.HandleFunc("GET /api/v1/search", s.handleSearch)
	mux.HandleFunc("GET /api/v1/notes", s.handleNotes)
	mux.HandleFunc("GET /api/v1/projects", s.handleProjects)
	mux.HandleFunc("GET /api/v1/friend-links", s.handleFriendLinks)
	mux.HandleFunc("POST /api/v1/friend-links/apply", s.handleFriendApply)
	mux.HandleFunc("GET /api/v1/about", s.handleAbout)

	// ---------- admin API ----------
	mux.HandleFunc("POST /api/v1/admin/login", s.handleAdminLogin)
	mux.HandleFunc("POST /api/v1/admin/logout", s.handleAdminLogout)
	mux.HandleFunc("GET /api/v1/admin/me", s.requireAdmin(s.handleAdminMe))
	mux.HandleFunc("GET /api/v1/admin/dashboard", s.requireAdmin(s.handleAdminDashboard))
	mux.HandleFunc("POST /api/v1/admin/markdown/preview", s.requireAdmin(s.handleAdminMarkdownPreview))
	mux.HandleFunc("POST /api/v1/admin/upload", s.requireAdmin(s.handleAdminUpload))

	mux.HandleFunc("GET /api/v1/admin/articles", s.requireAdmin(s.handleAdminListArticles))
	mux.HandleFunc("POST /api/v1/admin/articles", s.requireAdmin(s.handleAdminCreateArticle))
	mux.HandleFunc("GET /api/v1/admin/articles/{id}", s.requireAdmin(s.handleAdminGetArticle))
	mux.HandleFunc("PUT /api/v1/admin/articles/{id}", s.requireAdmin(s.handleAdminUpdateArticle))
	mux.HandleFunc("DELETE /api/v1/admin/articles/{id}", s.requireAdmin(s.handleAdminDeleteArticle))

	mux.HandleFunc("GET /api/v1/admin/categories", s.requireAdmin(s.handleAdminListCategories))
	mux.HandleFunc("POST /api/v1/admin/categories", s.requireAdmin(s.handleAdminCreateCategory))
	mux.HandleFunc("GET /api/v1/admin/categories/{id}", s.requireAdmin(s.handleAdminGetCategory))
	mux.HandleFunc("PUT /api/v1/admin/categories/{id}", s.requireAdmin(s.handleAdminUpdateCategory))
	mux.HandleFunc("DELETE /api/v1/admin/categories/{id}", s.requireAdmin(s.handleAdminDeleteCategory))

	mux.HandleFunc("GET /api/v1/admin/tags", s.requireAdmin(s.handleAdminListTags))
	mux.HandleFunc("POST /api/v1/admin/tags", s.requireAdmin(s.handleAdminCreateTag))
	mux.HandleFunc("GET /api/v1/admin/tags/{id}", s.requireAdmin(s.handleAdminGetTag))
	mux.HandleFunc("PUT /api/v1/admin/tags/{id}", s.requireAdmin(s.handleAdminUpdateTag))
	mux.HandleFunc("DELETE /api/v1/admin/tags/{id}", s.requireAdmin(s.handleAdminDeleteTag))

	mux.HandleFunc("GET /api/v1/admin/keywords", s.requireAdmin(s.handleAdminListKeywords))
	mux.HandleFunc("POST /api/v1/admin/keywords", s.requireAdmin(s.handleAdminCreateKeyword))
	mux.HandleFunc("PUT /api/v1/admin/keywords/{id}", s.requireAdmin(s.handleAdminUpdateKeyword))
	mux.HandleFunc("DELETE /api/v1/admin/keywords/{id}", s.requireAdmin(s.handleAdminDeleteKeyword))

	mux.HandleFunc("GET /api/v1/admin/subjects", s.requireAdmin(s.handleAdminListSubjects))
	mux.HandleFunc("POST /api/v1/admin/subjects", s.requireAdmin(s.handleAdminCreateSubject))
	mux.HandleFunc("GET /api/v1/admin/subjects/{id}", s.requireAdmin(s.handleAdminGetSubject))
	mux.HandleFunc("PUT /api/v1/admin/subjects/{id}", s.requireAdmin(s.handleAdminUpdateSubject))
	mux.HandleFunc("DELETE /api/v1/admin/subjects/{id}", s.requireAdmin(s.handleAdminDeleteSubject))

	mux.HandleFunc("GET /api/v1/admin/topics", s.requireAdmin(s.handleAdminListTopics))
	mux.HandleFunc("POST /api/v1/admin/topics", s.requireAdmin(s.handleAdminCreateTopic))
	mux.HandleFunc("GET /api/v1/admin/topics/{id}", s.requireAdmin(s.handleAdminGetTopic))
	mux.HandleFunc("PUT /api/v1/admin/topics/{id}", s.requireAdmin(s.handleAdminUpdateTopic))
	mux.HandleFunc("DELETE /api/v1/admin/topics/{id}", s.requireAdmin(s.handleAdminDeleteTopic))

	mux.HandleFunc("GET /api/v1/admin/notes", s.requireAdmin(s.handleAdminListNotes))
	mux.HandleFunc("POST /api/v1/admin/notes", s.requireAdmin(s.handleAdminCreateNote))
	mux.HandleFunc("GET /api/v1/admin/notes/{id}", s.requireAdmin(s.handleAdminGetNote))
	mux.HandleFunc("PUT /api/v1/admin/notes/{id}", s.requireAdmin(s.handleAdminUpdateNote))
	mux.HandleFunc("DELETE /api/v1/admin/notes/{id}", s.requireAdmin(s.handleAdminDeleteNote))

	mux.HandleFunc("GET /api/v1/admin/projects", s.requireAdmin(s.handleAdminListProjects))
	mux.HandleFunc("POST /api/v1/admin/projects", s.requireAdmin(s.handleAdminCreateProject))
	mux.HandleFunc("GET /api/v1/admin/projects/{id}", s.requireAdmin(s.handleAdminGetProject))
	mux.HandleFunc("PUT /api/v1/admin/projects/{id}", s.requireAdmin(s.handleAdminUpdateProject))
	mux.HandleFunc("DELETE /api/v1/admin/projects/{id}", s.requireAdmin(s.handleAdminDeleteProject))

	mux.HandleFunc("GET /api/v1/admin/carousels", s.requireAdmin(s.handleAdminListCarousels))
	mux.HandleFunc("POST /api/v1/admin/carousels", s.requireAdmin(s.handleAdminCreateCarousel))
	mux.HandleFunc("GET /api/v1/admin/carousels/{id}", s.requireAdmin(s.handleAdminGetCarousel))
	mux.HandleFunc("PUT /api/v1/admin/carousels/{id}", s.requireAdmin(s.handleAdminUpdateCarousel))
	mux.HandleFunc("DELETE /api/v1/admin/carousels/{id}", s.requireAdmin(s.handleAdminDeleteCarousel))

	mux.HandleFunc("GET /api/v1/admin/friend-links", s.requireAdmin(s.handleAdminListFriendLinks))
	mux.HandleFunc("POST /api/v1/admin/friend-links", s.requireAdmin(s.handleAdminCreateFriendLink))
	mux.HandleFunc("GET /api/v1/admin/friend-links/{id}", s.requireAdmin(s.handleAdminGetFriendLink))
	mux.HandleFunc("PUT /api/v1/admin/friend-links/{id}", s.requireAdmin(s.handleAdminUpdateFriendLink))
	mux.HandleFunc("DELETE /api/v1/admin/friend-links/{id}", s.requireAdmin(s.handleAdminDeleteFriendLink))

	mux.HandleFunc("GET /api/v1/admin/menu-links", s.requireAdmin(s.handleAdminListMenuLinks))
	mux.HandleFunc("POST /api/v1/admin/menu-links", s.requireAdmin(s.handleAdminCreateMenuLink))
	mux.HandleFunc("GET /api/v1/admin/menu-links/{id}", s.requireAdmin(s.handleAdminGetMenuLink))
	mux.HandleFunc("PUT /api/v1/admin/menu-links/{id}", s.requireAdmin(s.handleAdminUpdateMenuLink))
	mux.HandleFunc("DELETE /api/v1/admin/menu-links/{id}", s.requireAdmin(s.handleAdminDeleteMenuLink))

	mux.HandleFunc("GET /api/v1/admin/about", s.requireAdmin(s.handleAdminGetAbout))
	mux.HandleFunc("PUT /api/v1/admin/about", s.requireAdmin(s.handleAdminUpdateAbout))
	mux.HandleFunc("GET /api/v1/admin/site-config", s.requireAdmin(s.handleAdminGetSiteConfig))
	mux.HandleFunc("PUT /api/v1/admin/site-config", s.requireAdmin(s.handleAdminUpdateSiteConfig))

	// ---------- SEO endpoints ----------
	mux.HandleFunc("GET /feed/", s.handleRSS)
	mux.HandleFunc("GET /sitemap.xml", s.handleSitemap)
	mux.HandleFunc("GET /robots.txt", s.handleRobots)
	mux.HandleFunc("GET /favicon.ico", s.handleFavicon)

	// ---------- dynamic/static handlers ----------
	mux.Handle("/media/", http.StripPrefix("/media/", s.mediaHandler()))
	mux.Handle("/cdn/", http.StripPrefix("/cdn/", s.cdnHandler()))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "接口不存在")
	})
	mux.HandleFunc("/", s.handleSPA)

	return s.loggingMiddleware(mux)
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		if s.cfg.Debug {
			fmt.Printf("%s %s %s\n", r.Method, r.URL.RequestURI(), time.Since(start).Round(time.Millisecond))
		}
	})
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

// handleSPA serves embedded Vite assets and falls back to index.html for
// client-side routes such as /article/foo/ or /admin/articles.
func (s *Server) handleSPA(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.NotFound(w, r)
		return
	}
	p := r.URL.Path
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
	// Missing asset-like paths should 404 instead of returning HTML.
	last := p
	if idx := strings.LastIndex(p, "/"); idx >= 0 {
		last = p[idx+1:]
	}
	if strings.Contains(last, ".") && !strings.HasPrefix(p, "/article/") && !strings.HasPrefix(p, "/subject/article/") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFileFS(w, r, s.webFS, "index.html")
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

func pathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}
