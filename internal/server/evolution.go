package server

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

type evolutionCatalog struct {
	Series map[string]string `json:"series"`
	Items  []struct {
		Slug string `json:"slug"`
		File string `json:"file"`
	} `json:"items"`
}

// handleEvolutionDetail serves an embedded single-file artifact for a catalog
// slug in a sandboxed document, preserving the old /evolution/<slug>/ behavior.
func (s *Server) handleEvolutionDetail(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.PathValue("slug"))
	if slug == "" {
		http.NotFound(w, r)
		return
	}
	raw, err := fs.ReadFile(s.webFS, "static/evolution/catalog.json")
	if err != nil {
		writeError(w, http.StatusNotFound, "模型进化史清单不存在")
		return
	}
	var catalog evolutionCatalog
	if err := json.Unmarshal(raw, &catalog); err != nil {
		writeError(w, http.StatusInternalServerError, "模型进化史清单解析失败")
		return
	}
	var file string
	for _, item := range catalog.Items {
		if item.Slug == slug {
			file = item.File
			break
		}
	}
	if file == "" {
		http.NotFound(w, r)
		return
	}
	clean := path.Clean("/" + strings.TrimPrefix(file, "/"))
	rel := strings.TrimPrefix(clean, "/")
	if rel == "" || strings.Contains(rel, "..") {
		http.NotFound(w, r)
		return
	}
	body, err := fs.ReadFile(s.webFS, path.Join("static/evolution/artifacts", rel))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Disposition", "inline")
	w.Header().Set("Content-Security-Policy", "sandbox allow-scripts allow-forms allow-modals allow-popups allow-presentation")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}
