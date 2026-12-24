package server

import (
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Hopetree/izone/internal/config"
	"github.com/Hopetree/izone/internal/database"
	"github.com/Hopetree/izone/internal/store"
)

func TestAuditCleanupWorkerRunsOnStartupWithRetention(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "audit-worker.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	st := store.New(db)
	if _, err := st.EnsureAdmin("admin", "pass"); err != nil {
		t.Fatalf("ensure admin: %v", err)
	}
	if err := st.SaveSiteConfig(map[string]any{"audit_log_retention_days": 90}); err != nil {
		t.Fatalf("save site config: %v", err)
	}
	if _, err := st.DB.Exec(`INSERT INTO audit_logs(resource_type, resource_id, action, summary, actor_user_id, actor_username, actor_role, token_id, token_name, token_prefix, created_at)
		VALUES ('article_prompt', 1, 'create', '过期日志', 0, 'admin', 'admin', 0, '', '', '2000-01-01 00:00:00')`); err != nil {
		t.Fatalf("seed old audit: %v", err)
	}
	if _, err := st.DB.Exec(`INSERT INTO audit_logs(resource_type, resource_id, action, summary, actor_user_id, actor_username, actor_role, token_id, token_name, token_prefix, created_at)
		VALUES ('article_prompt', 2, 'create', '保留日志', 0, 'admin', 'admin', 0, '', '', ?)`, store.Now()); err != nil {
		t.Fatalf("seed recent audit: %v", err)
	}
	cfg := config.Config{SiteURL: "http://example.test", AdminUser: "admin", SecretKey: "test-secret"}
	srv := New(cfg, st, fstest.MapFS{}, fstest.MapFS{})
	defer srv.Close()
	deadline := time.Now().Add(3 * time.Second)
	for {
		var oldCount, cleanupCount int
		_ = st.DB.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE summary='过期日志'`).Scan(&oldCount)
		_ = st.DB.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE resource_type='audit' AND action='cleanup' AND summary LIKE '%自动清理%'`).Scan(&cleanupCount)
		if oldCount == 0 && cleanupCount == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("auto cleanup did not run: old=%d cleanup=%d", oldCount, cleanupCount)
		}
		time.Sleep(10 * time.Millisecond)
	}
	var recent int
	_ = st.DB.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE summary='保留日志'`).Scan(&recent)
	if recent != 1 {
		t.Fatalf("recent audit log should be kept, got %d", recent)
	}
}
