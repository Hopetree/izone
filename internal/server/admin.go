package server

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/Hopetree/izone/internal/markdown"
	"github.com/Hopetree/izone/internal/store"
)

func (s *Server) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	u, err := s.store.GetUserByUsername(strings.TrimSpace(req.Username))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if u == nil || !store.CheckPassword(u.PasswordHash, req.Password) {
		writeError(w, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	s.setAdminCookie(w, u)
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	s.clearAdminCookie(w)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleAdminMe(w http.ResponseWriter, r *http.Request) {
	p := s.currentPrincipal(r)
	if p == nil {
		writeError(w, http.StatusUnauthorized, "请先登录管理后台或使用有效的访问令牌")
		return
	}
	writeJSON(w, http.StatusOK, p.User)
}

func validatePasswordChange(current, next string) error {
	if strings.TrimSpace(current) == "" {
		return errors.New("请输入当前密码")
	}
	if len([]rune(strings.TrimSpace(next))) < 8 {
		return errors.New("新密码至少需要 8 个字符")
	}
	if len([]byte(next)) > 72 {
		return errors.New("新密码不能超过 72 字节")
	}
	if current == next {
		return errors.New("新密码不能与当前密码相同")
	}
	return nil
}

func (s *Server) changeAdminPassword(userID int64, current, next string) error {
	if err := validatePasswordChange(current, next); err != nil {
		return err
	}
	u, err := s.store.GetUserByID(userID)
	if err != nil {
		return err
	}
	if u == nil {
		return errors.New("管理员账号不存在")
	}
	if !store.CheckPassword(u.PasswordHash, current) {
		return errors.New("当前密码不正确")
	}
	return s.store.UpdateUserPassword(u.ID, next)
}

func (s *Server) handleAdminChangePassword(w http.ResponseWriter, r *http.Request) {
	p := s.currentPrincipal(r)
	if p == nil || p.User == nil {
		writeError(w, http.StatusUnauthorized, "请先登录管理后台或使用有效的访问令牌")
		return
	}
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := s.changeAdminPassword(p.User.ID, req.CurrentPassword, req.NewPassword); err != nil {
		switch err.Error() {
		case "请输入当前密码", "新密码至少需要 8 个字符", "新密码不能超过 72 字节", "新密码不能与当前密码相同", "当前密码不正确":
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleAdminDashboard(w http.ResponseWriter, r *http.Request) {
	counts, err := s.store.DashboardCounts()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, counts)
}

func (s *Server) handleAdminStatsOverview(w http.ResponseWriter, r *http.Request) {
	days := queryInt(r, "days", 14)
	if days < 1 {
		days = 14
	}
	if days > 90 {
		days = 90
	}
	stats, err := s.store.StatsOverview(days)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (s *Server) handleAdminMarkdownPreview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Body string `json:"body"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	res := markdown.Render(req.Body)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleAdminUpload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+2<<20)
	if err := r.ParseMultipartForm(maxUploadBytes + 2<<20); err != nil {
		writeError(w, http.StatusBadRequest, "上传文件过大或格式错误")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		file, header, err = r.FormFile("image")
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "请选择图片文件")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxUploadBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "读取上传文件失败")
		return
	}
	if len(data) > maxUploadBytes {
		writeError(w, http.StatusBadRequest, "上传文件过大（最大 20MB）")
		return
	}
	result, err := s.uploadImage(r.Context(), header.Filename, data, r.FormValue("alt"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// ---------- admin articles ----------

func (s *Server) handleAdminListArticles(w http.ResponseWriter, r *http.Request) {
	publishFilter := -1
	switch strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status"))) {
	case "published", "1", "true":
		publishFilter = 1
	case "draft", "0", "false":
		publishFilter = 0
	}
	categoryID := int64(queryInt(r, "category_id", 0))
	sortKey := strings.TrimSpace(r.URL.Query().Get("sort"))
	res, err := s.store.AdminListArticles(queryInt(r, "page", 1), queryInt(r, "page_size", 20), r.URL.Query().Get("q"), categoryID, publishFilter, sortKey)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func validateArticle(a *store.AdminArticle) error {
	if strings.TrimSpace(a.Title) == "" {
		return errors.New("标题不能为空")
	}
	if strings.TrimSpace(a.Body) == "" {
		return errors.New("正文不能为空")
	}
	if a.CategoryID <= 0 {
		return errors.New("请选择分类")
	}
	if strings.ContainsAny(a.Slug, " /?#") {
		return errors.New("slug 不能包含空格或特殊字符")
	}
	return nil
}

func (s *Server) handleAdminCreateArticle(w http.ResponseWriter, r *http.Request) {
	var a store.AdminArticle
	if err := decodeJSON(r, &a); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := validateArticle(&a); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := s.store.SaveArticle(&a, 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, friendlyDBError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminGetArticle(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	a, err := s.store.GetArticleForAdmin(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if a == nil {
		writeError(w, http.StatusNotFound, "文章不存在")
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) handleAdminUpdateArticle(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	existing, err := s.store.GetArticleForAdmin(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if existing == nil {
		writeError(w, http.StatusNotFound, "文章不存在")
		return
	}
	var a store.AdminArticle
	if err := decodeJSON(r, &a); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := validateArticle(&a); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := s.store.SaveArticle(&a, id); err != nil {
		writeError(w, http.StatusBadRequest, friendlyDBError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminDeleteArticle(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	if err := s.store.DeleteArticle(id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func friendlyDBError(err error) string {
	msg := err.Error()
	lower := strings.ToLower(msg)
	if strings.Contains(lower, "unique constraint failed") {
		if strings.Contains(lower, "slug") {
			return "slug 已存在，请更换"
		}
		return "名称或唯一字段已存在"
	}
	if strings.Contains(lower, "foreign key constraint failed") {
		return "关联的分类或专题不存在"
	}
	return msg
}

// ---------- admin categories ----------

func (s *Server) handleAdminListCategories(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListCategories(false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleAdminCreateCategory(w http.ResponseWriter, r *http.Request) {
	var c store.Category
	if err := decodeJSON(r, &c); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(c.Name) == "" {
		writeError(w, http.StatusBadRequest, "名称不能为空")
		return
	}
	id, err := s.store.SaveCategory(&c, 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, friendlyDBError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminGetCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	c, err := s.store.GetCategoryByID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if c == nil {
		writeError(w, http.StatusNotFound, "分类不存在")
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) handleAdminUpdateCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	var c store.Category
	if err := decodeJSON(r, &c); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(c.Name) == "" {
		writeError(w, http.StatusBadRequest, "名称不能为空")
		return
	}
	if _, err := s.store.SaveCategory(&c, id); err != nil {
		writeError(w, http.StatusBadRequest, friendlyDBError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminDeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	if err := s.store.DeleteCategory(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---------- admin tags ----------

func (s *Server) handleAdminListTags(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListTags(false, 0)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleAdminCreateTag(w http.ResponseWriter, r *http.Request) {
	var t store.Tag
	if err := decodeJSON(r, &t); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(t.Name) == "" {
		writeError(w, http.StatusBadRequest, "名称不能为空")
		return
	}
	id, err := s.store.SaveTag(&t, 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, friendlyDBError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminGetTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	t, err := s.store.GetTagByID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if t == nil {
		writeError(w, http.StatusNotFound, "标签不存在")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleAdminUpdateTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	var t store.Tag
	if err := decodeJSON(r, &t); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(t.Name) == "" {
		writeError(w, http.StatusBadRequest, "名称不能为空")
		return
	}
	if _, err := s.store.SaveTag(&t, id); err != nil {
		writeError(w, http.StatusBadRequest, friendlyDBError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminDeleteTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	if err := s.store.DeleteTag(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---------- admin subjects ----------

func (s *Server) handleAdminListSubjects(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListSubjects(false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleAdminCreateSubject(w http.ResponseWriter, r *http.Request) {
	var sub store.Subject
	if err := decodeJSON(r, &sub); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(sub.Name) == "" {
		writeError(w, http.StatusBadRequest, "名称不能为空")
		return
	}
	id, err := s.store.SaveSubject(&sub, 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, friendlyDBError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminGetSubject(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	sub, err := s.store.GetSubject(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if sub == nil {
		writeError(w, http.StatusNotFound, "专题不存在")
		return
	}
	writeJSON(w, http.StatusOK, sub)
}

func (s *Server) handleAdminUpdateSubject(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	var sub store.Subject
	if err := decodeJSON(r, &sub); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(sub.Name) == "" {
		writeError(w, http.StatusBadRequest, "名称不能为空")
		return
	}
	if _, err := s.store.SaveSubject(&sub, id); err != nil {
		writeError(w, http.StatusBadRequest, friendlyDBError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminDeleteSubject(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	if err := s.store.DeleteSubject(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---------- admin topics ----------

func (s *Server) handleAdminListTopics(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListTopics(int64(queryInt(r, "subject_id", 0)))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleAdminCreateTopic(w http.ResponseWriter, r *http.Request) {
	var t store.Topic
	if err := decodeJSON(r, &t); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(t.Name) == "" || t.SubjectID <= 0 {
		writeError(w, http.StatusBadRequest, "名称和所属专题必填")
		return
	}
	id, err := s.store.SaveTopic(&t, 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, friendlyDBError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminGetTopic(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	t, err := s.store.GetTopic(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if t == nil {
		writeError(w, http.StatusNotFound, "主题不存在")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleAdminUpdateTopic(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	var t store.Topic
	if err := decodeJSON(r, &t); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(t.Name) == "" || t.SubjectID <= 0 {
		writeError(w, http.StatusBadRequest, "名称和所属专题必填")
		return
	}
	if _, err := s.store.SaveTopic(&t, id); err != nil {
		writeError(w, http.StatusBadRequest, friendlyDBError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminDeleteTopic(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	if err := s.store.DeleteTopic(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---------- admin notes ----------

type adminNoteReq struct {
	Title     string `json:"title"`
	Content   string `json:"content"`
	Tags      string `json:"tags"`
	IsPublish bool   `json:"is_publish"`
}

func (s *Server) handleAdminListNotes(w http.ResponseWriter, r *http.Request) {
	notes, err := s.store.ListNotes(true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	type item struct {
		store.Note
		Tags string `json:"tags"`
	}
	out := make([]item, 0, len(notes))
	for _, n := range notes {
		n.TagsRaw = strings.Join(n.Tags, ",")
		out = append(out, item{Note: n, Tags: n.TagsRaw})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleAdminCreateNote(w http.ResponseWriter, r *http.Request) {
	var req adminNoteReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "标题不能为空")
		return
	}
	n := store.Note{Title: req.Title, Content: req.Content, TagsRaw: req.Tags, IsPublish: req.IsPublish}
	id, err := s.store.SaveNote(&n, 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminGetNote(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	n, err := s.store.GetNote(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if n == nil {
		writeError(w, http.StatusNotFound, "笔记不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id": n.ID, "title": n.Title, "content": n.Content,
		"tags": strings.Join(n.Tags, ","), "is_publish": n.IsPublish,
		"created_at": n.CreatedAt, "updated_at": n.UpdatedAt,
	})
}

func (s *Server) handleAdminUpdateNote(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	var req adminNoteReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "标题不能为空")
		return
	}
	n := store.Note{Title: req.Title, Content: req.Content, TagsRaw: req.Tags, IsPublish: req.IsPublish}
	if _, err := s.store.SaveNote(&n, id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminDeleteNote(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	if err := s.store.DeleteNote(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---------- admin friend links ----------

func (s *Server) handleAdminListFriendLinks(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListFriendLinksAdmin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func validateFriendLink(f *store.FriendLink) error {
	if strings.TrimSpace(f.Name) == "" || strings.TrimSpace(f.Link) == "" {
		return errors.New("名称和链接不能为空")
	}
	if !strings.HasPrefix(f.Link, "http://") && !strings.HasPrefix(f.Link, "https://") {
		return errors.New("链接必须以 http:// 或 https:// 开头")
	}
	return nil
}

func (s *Server) handleAdminCreateFriendLink(w http.ResponseWriter, r *http.Request) {
	var f store.FriendLink
	if err := decodeJSON(r, &f); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := validateFriendLink(&f); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := s.store.SaveFriendLink(&f, 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminGetFriendLink(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	f, err := s.store.GetFriendLink(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if f == nil {
		writeError(w, http.StatusNotFound, "友链不存在")
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) handleAdminUpdateFriendLink(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	var f store.FriendLink
	if err := decodeJSON(r, &f); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := validateFriendLink(&f); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := s.store.SaveFriendLink(&f, id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminDeleteFriendLink(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	if err := s.store.DeleteFriendLink(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---------- admin menu links ----------

func (s *Server) handleAdminListMenuLinks(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListMenuLinks(false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleAdminCreateMenuLink(w http.ResponseWriter, r *http.Request) {
	var m store.MenuLink
	if err := decodeJSON(r, &m); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(m.Name) == "" || strings.TrimSpace(m.Link) == "" {
		writeError(w, http.StatusBadRequest, "名称和链接不能为空")
		return
	}
	id, err := s.store.SaveMenuLink(&m, 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminGetMenuLink(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	m, err := s.store.GetMenuLink(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if m == nil {
		writeError(w, http.StatusNotFound, "外链不存在")
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (s *Server) handleAdminUpdateMenuLink(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	var m store.MenuLink
	if err := decodeJSON(r, &m); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(m.Name) == "" || strings.TrimSpace(m.Link) == "" {
		writeError(w, http.StatusBadRequest, "名称和链接不能为空")
		return
	}
	if _, err := s.store.SaveMenuLink(&m, id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleAdminDeleteMenuLink(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "无效 ID")
		return
	}
	if err := s.store.DeleteMenuLink(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---------- admin about / site config ----------

func (s *Server) handleAdminGetAbout(w http.ResponseWriter, r *http.Request) {
	body, updated, err := s.store.AboutBlog()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"body": body, "updated_at": updated})
}

func (s *Server) handleAdminUpdateAbout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Body string `json:"body"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := s.store.SaveAboutBlog(req.Body); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleAdminGetSiteConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.siteConfig())
}

func (s *Server) handleAdminUpdateSiteConfig(w http.ResponseWriter, r *http.Request) {
	var data map[string]any
	if err := decodeJSON(r, &data); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	stored, err := s.store.SiteConfig()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	for _, computed := range []string{"site_url", "site_create_date_info", "site_create_year", "this_year", "site_cnzz_protocol", "site_la51_protocol", "site_verification"} {
		delete(data, computed)
		delete(stored, computed)
	}
	if raw, ok := data["audit_log_retention_days"]; ok {
		days, err := parseAuditRetentionDays(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		data["audit_log_retention_days"] = days
	}
	for k, v := range data {
		stored[k] = v
	}
	if err := s.store.SaveSiteConfig(stored); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
