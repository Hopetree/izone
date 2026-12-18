package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Hopetree/izone/internal/config"
	"github.com/Hopetree/izone/internal/database"
	"github.com/Hopetree/izone/internal/server"
	"github.com/Hopetree/izone/internal/store"
)

//go:embed all:web/dist all:admin/dist
var embeddedWeb embed.FS

func main() {
	cfg := config.Load()
	if err := os.MkdirAll(cfg.MediaDir, 0o755); err != nil {
		log.Fatalf("create media dir: %v", err)
	}
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	st := store.New(db)
	created, err := st.EnsureAdmin(cfg.AdminUser, cfg.AdminPassword)
	if err != nil {
		log.Fatalf("ensure admin: %v", err)
	}
	if created {
		log.Printf("已创建管理员账号 %q（默认密码来自 IZONE_ADMIN_PASSWORD，请尽快修改环境变量）", cfg.AdminUser)
	}

	webFS, err := fs.Sub(embeddedWeb, "web/dist")
	if err != nil {
		log.Fatalf("embedded web dist: %v", err)
	}
	adminFS, err := fs.Sub(embeddedWeb, "admin/dist")
	if err != nil {
		log.Fatalf("embedded admin dist: %v", err)
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.New(cfg, st, webFS, adminFS).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	log.Printf("izone (Go + SQLite) listening on %s", cfg.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
