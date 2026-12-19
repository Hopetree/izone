package server

import (
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/Hopetree/izone/internal/store"
)

func (s *Server) handleEvolutionWorksPublic(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListEvolutionWorks()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) handleEvolutionWorkDetailPublic(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(strings.TrimSpace(r.PathValue("slug")))
	if slug == "" {
		writeError(w, http.StatusBadRequest, "无效的作品 slug")
		return
	}
	work, err := s.store.GetEvolutionWorkBySlug(slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if work == nil {
		writeError(w, http.StatusNotFound, "作品不存在")
		return
	}
	writeJSON(w, http.StatusOK, work)
}

// handleEvolutionArtifact serves the uploaded single-file HTML in a sandboxed
// document under the stable public slug URL /evolution/<slug>/.
func (s *Server) handleEvolutionArtifact(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(strings.TrimSpace(r.PathValue("slug")))
	if slug == "" {
		http.NotFound(w, r)
		return
	}
	work, err := s.store.GetEvolutionWorkBySlug(slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if work == nil {
		http.NotFound(w, r)
		return
	}
	_, html, err := s.store.GetEvolutionWorkArtifact(work.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if html == "" {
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
	_, _ = w.Write([]byte(html))
}

func (s *Server) handleAdminListEvolutionWorks(w http.ResponseWriter, r *http.Request) {
	s.handleEvolutionWorksPublic(w, r)
}

func (s *Server) handleAdminGetEvolutionWork(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效的作品 ID")
		return
	}
	work, err := s.store.GetEvolutionWork(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if work == nil {
		writeError(w, http.StatusNotFound, "作品不存在")
		return
	}
	writeJSON(w, http.StatusOK, work)
}

func validHTMLFilename(name string) bool {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(name)))
	return ext == ".html" || ext == ".htm"
}

func readEvolutionArtifact(r *http.Request) (filename, html string, provided bool, err error) {
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(store.EvolutionArtifactMaxBytes + 2<<20); err != nil {
			return "", "", false, errors.New("请求格式错误或文件过大（最大 5MB）")
		}
		file, header, ferr := r.FormFile("file")
		if errors.Is(ferr, http.ErrMissingFile) {
			return "", "", false, nil
		}
		if ferr != nil {
			return "", "", false, errors.New("读取作品文件失败")
		}
		defer file.Close()
		data, rerr := io.ReadAll(io.LimitReader(file, store.EvolutionArtifactMaxBytes+1))
		if rerr != nil {
			return "", "", false, errors.New("读取作品文件失败")
		}
		if len(data) > store.EvolutionArtifactMaxBytes {
			return "", "", false, errors.New("作品 HTML 文件不能超过 5MB")
		}
		name := filepath.Base(header.Filename)
		if name == "" || name == "." {
			name = "work.html"
		}
		if !validHTMLFilename(name) {
			return "", "", false, errors.New("作品文件仅支持 .html 或 .htm")
		}
		return name, string(data), true, nil
	}
	return "", "", false, nil
}

// parseEvolutionWorkForm accepts both multipart/form-data (with optional file)
// and application/json (with artifact_html).
func (s *Server) parseEvolutionWorkForm(r *http.Request, existing *store.EvolutionWork) (*store.EvolutionWork, error) {
	contentType := strings.ToLower(r.Header.Get("Content-Type"))
	w := &store.EvolutionWork{}
	newArtifact := false
	if strings.HasPrefix(contentType, "multipart/form-data") {
		filename, html, provided, err := readEvolutionArtifact(r)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(r.FormValue("title")) == "" && r.MultipartForm != nil && len(r.MultipartForm.Value) == 0 {
			return nil, errors.New("请求格式错误")
		}
		w.Slug = r.FormValue("slug")
		w.Title = r.FormValue("title")
		w.WorkDate = r.FormValue("work_date")
		w.Platform = r.FormValue("platform")
		w.Model = r.FormValue("model")
		w.Description = r.FormValue("description")
		w.EventTitle = r.FormValue("event_title")
		w.EventDate = r.FormValue("event_date")
		w.CoverImage = r.FormValue("cover_image")
		w.ArtifactFilename = r.FormValue("artifact_filename")
		if provided {
			w.ArtifactHTML = html
			w.ArtifactFilename = filename
			newArtifact = true
		}
	} else {
		var req struct {
			Slug             string `json:"slug"`
			Title            string `json:"title"`
			WorkDate         string `json:"work_date"`
			Platform         string `json:"platform"`
			Model            string `json:"model"`
			Description      string `json:"description"`
			EventTitle       string `json:"event_title"`
			EventDate        string `json:"event_date"`
			CoverImage       string `json:"cover_image"`
			ArtifactFilename string `json:"artifact_filename"`
			ArtifactHTML     string `json:"artifact_html"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return nil, errors.New("请求格式错误")
		}
		w.Slug, w.Title, w.WorkDate, w.Platform, w.Model = req.Slug, req.Title, req.WorkDate, req.Platform, req.Model
		w.Description, w.EventTitle, w.EventDate = req.Description, req.EventTitle, req.EventDate
		w.CoverImage, w.ArtifactFilename = req.CoverImage, req.ArtifactFilename
		if req.ArtifactHTML != "" {
			w.ArtifactHTML = req.ArtifactHTML
			newArtifact = true
		}
	}
	if existing != nil {
		w.ID = existing.ID
		if strings.TrimSpace(w.Slug) == "" {
			w.Slug = existing.Slug
		}
		if strings.TrimSpace(w.CoverImage) == "" {
			w.CoverImage = existing.CoverImage
		}
		if !newArtifact {
			w.ArtifactHTML = existing.ArtifactHTML
			w.ArtifactFilename = existing.ArtifactFilename
		}
	}
	if newArtifact {
		if w.ArtifactFilename == "" {
			w.ArtifactFilename = "work.html"
		}
		if !validHTMLFilename(w.ArtifactFilename) {
			return nil, errors.New("作品文件仅支持 .html 或 .htm")
		}
	}
	return w, nil
}

func (s *Server) handleAdminCreateEvolutionWork(w http.ResponseWriter, r *http.Request) {
	work, err := s.parseEvolutionWorkForm(r, nil)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := s.store.CreateEvolutionWork(work)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminUpdateEvolutionWork(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效的作品 ID")
		return
	}
	existing, err := s.store.GetEvolutionWork(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if existing == nil {
		writeError(w, http.StatusNotFound, "作品不存在")
		return
	}
	filename, html, err := s.store.GetEvolutionWorkArtifact(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	existing.ArtifactFilename = filename
	existing.ArtifactHTML = html
	work, err := s.parseEvolutionWorkForm(r, existing)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.UpdateEvolutionWork(work, id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminDeleteEvolutionWork(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效的作品 ID")
		return
	}
	deleted, err := s.store.DeleteEvolutionWork(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "作品不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
