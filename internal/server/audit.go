package server

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Hopetree/izone/internal/store"
)

const defaultAuditRetentionDays = 90

func parseAuditRetentionDays(v any) (int, error) {
	switch x := v.(type) {
	case nil:
		return defaultAuditRetentionDays, nil
	case int:
		if x < 0 || x > 3650 {
			return 0, errors.New("audit_log_retention_days 必须在 0-3650 之间")
		}
		return x, nil
	case int64:
		if x < 0 || x > 3650 {
			return 0, errors.New("audit_log_retention_days 必须在 0-3650 之间")
		}
		return int(x), nil
	case float64:
		if x != float64(int(x)) || x < 0 || x > 3650 {
			return 0, errors.New("audit_log_retention_days 必须为 0-3650 的整数")
		}
		return int(x), nil
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(x))
		if err != nil || n < 0 || n > 3650 {
			return 0, errors.New("audit_log_retention_days 必须为 0-3650 的整数")
		}
		return n, nil
	default:
		return 0, errors.New("audit_log_retention_days 必须为整数")
	}
}

func auditRetentionDaysFromConfig(cfg map[string]any) int {
	v, exists := cfg["audit_log_retention_days"]
	if !exists {
		return defaultAuditRetentionDays
	}
	days, err := parseAuditRetentionDays(v)
	if err != nil {
		return defaultAuditRetentionDays
	}
	return days
}

func (s *Server) runExpiredAuditCleanup() {
	days := auditRetentionDaysFromConfig(s.siteConfig())
	if days <= 0 {
		return
	}
	cutoff := store.NowDateTime().AddDate(0, 0, -days).Format("2006-01-02 15:04:05")
	actor := store.AuditActor{Username: "system", Role: "system"}
	_, deleted, err := s.store.CleanupAuditLogs(cutoff, actor, "auto")
	if err != nil {
		log.Printf("audit auto cleanup failed: %v", err)
		return
	}
	if deleted > 0 {
		log.Printf("audit auto cleanup removed %d logs before %s (retention %d days)", deleted, cutoff, days)
	}
}

func (s *Server) runAuditCleanupWorker() {
	defer close(s.auditCleanupDone)
	s.runExpiredAuditCleanup()
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.runExpiredAuditCleanup()
		case <-s.auditCleanupStop:
			return
		}
	}
}

func (s *Server) closeAuditCleanupWorker() {
	s.auditCleanupOnce.Do(func() {
		if s.auditCleanupStop != nil {
			close(s.auditCleanupStop)
			<-s.auditCleanupDone
		}
	})
}

// ---------- Admin REST audit log handlers ----------

func (s *Server) handleAdminListAuditLogs(w http.ResponseWriter, r *http.Request) {
	page, pageSize, err := parsePageParams(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	q := r.URL.Query()
	filter := store.AuditFilter{
		Page: page, PageSize: pageSize,
		ResourceType: strings.TrimSpace(q.Get("resource_type")),
		Action:       strings.TrimSpace(q.Get("action")),
		Query:        strings.TrimSpace(q.Get("q")),
		From:         strings.TrimSpace(q.Get("from")),
		To:           strings.TrimSpace(q.Get("to")),
	}
	res, err := s.store.ListAuditLogs(filter)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleAdminCleanupAuditLogs(w http.ResponseWriter, r *http.Request) {
	var req struct {
		KeepDays *int   `json:"keep_days"`
		Before   string `json:"before"`
		DryRun   bool   `json:"dry_run"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	cutoff, err := store.ParseAuditCutoff(req.KeepDays, req.Before)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.DryRun {
		matched, err := s.store.CountAuditLogsBefore(cutoff)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"matched": matched, "deleted": 0, "cutoff": cutoff, "dry_run": true,
		})
		return
	}
	actor := feedbackActorFromPrincipal(s.currentPrincipal(r))
	matched, deleted, err := s.store.CleanupAuditLogs(cutoff, actor, "manual")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"matched": matched, "deleted": deleted, "cutoff": cutoff, "dry_run": false,
	})
}
