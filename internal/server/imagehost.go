package server

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Hopetree/izone/internal/store"
)

const imageHostTimeout = 30 * time.Second

type imageUploadResult struct {
	URL      string `json:"url"`
	Markdown string `json:"markdown"`
	Provider string `json:"provider"`
	Path     string `json:"path,omitempty"`
	Filename string `json:"filename,omitempty"`
}

var imageHostProviders = map[string]bool{
	"local": true, "s3": true, "github": true, "custom": true,
}

func cfgString(cfg map[string]any, key string) string {
	if cfg == nil {
		return ""
	}
	switch v := cfg[key].(type) {
	case string:
		return strings.TrimSpace(v)
	case float64:
		if v == float64(int64(v)) {
			return fmt.Sprintf("%d", int64(v))
		}
		return fmt.Sprintf("%v", v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	default:
		if v == nil {
			return ""
		}
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

func cfgBool(cfg map[string]any, key string, def bool) bool {
	if cfg == nil {
		return def
	}
	if v, ok := cfg[key].(bool); ok {
		return v
	}
	if v, ok := cfg[key].(string); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "true", "1", "yes", "on":
			return true
		case "false", "0", "no", "off":
			return false
		}
	}
	return def
}

func cloneConfigMap(src map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range src {
		out[k] = v
	}
	return out
}

func parseConfigHeaders(cfg map[string]any) (map[string]string, error) {
	headers := map[string]string{}
	raw, ok := cfg["headers"]
	if !ok || raw == nil {
		return headers, nil
	}
	switch v := raw.(type) {
	case string:
		if strings.TrimSpace(v) == "" {
			return headers, nil
		}
		if err := json.Unmarshal([]byte(v), &headers); err != nil {
			return nil, errors.New("headers 需为合法 JSON 对象，如 {\"Authorization\":\"Bearer xxx\"}")
		}
	case map[string]any:
		for k, val := range v {
			headers[k] = strings.TrimSpace(fmt.Sprint(val))
		}
	case map[string]string:
		for k, val := range v {
			headers[k] = val
		}
	default:
		return nil, errors.New("headers 需为 JSON 对象")
	}
	return headers, nil
}

// normalizeImageHostConfig applies defaults and validates provider fields.
func normalizeImageHostConfig(provider string, cfg map[string]any) (map[string]any, error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if !imageHostProviders[provider] {
		return nil, errors.New("图床提供商仅支持 local、s3、github、custom")
	}
	out := cloneConfigMap(cfg)
	needURL := func(key, label string) error {
		raw := cfgString(out, key)
		if raw == "" {
			return fmt.Errorf("%s不能为空", label)
		}
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("%s需为合法的 http/https 地址", label)
		}
		return nil
	}
	switch provider {
	case "local":
		return map[string]any{}, nil
	case "s3":
		if err := needURL("endpoint", "S3 Endpoint"); err != nil {
			return nil, err
		}
		for key, label := range map[string]string{"bucket": "Bucket", "access_key": "Access Key", "secret_key": "Secret Key"} {
			if cfgString(out, key) == "" {
				return nil, fmt.Errorf("%s不能为空", label)
			}
		}
		if cfgString(out, "region") == "" {
			out["region"] = "us-east-1"
		}
		if cfgString(out, "path_prefix") == "" {
			out["path_prefix"] = "images"
		}
		out["path_prefix"] = strings.Trim(cfgString(out, "path_prefix"), "/")
		if raw := cfgString(out, "public_base_url"); raw != "" {
			if u, err := url.Parse(raw); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				return nil, errors.New("Public Base URL 需为合法的 http/https 地址")
			}
		}
		out["force_path_style"] = cfgBool(out, "force_path_style", true)
		for _, k := range []string{"endpoint", "bucket", "region", "access_key", "secret_key", "path_prefix", "public_base_url"} {
			if s := cfgString(out, k); s != "" {
				out[k] = s
			}
		}
	case "github":
		for key, label := range map[string]string{"owner": "Owner", "repo": "Repo", "token": "Token"} {
			if cfgString(out, key) == "" {
				return nil, fmt.Errorf("%s不能为空", label)
			}
		}
		if cfgString(out, "branch") == "" {
			out["branch"] = "main"
		}
		if cfgString(out, "path_prefix") == "" {
			out["path_prefix"] = "images"
		}
		out["path_prefix"] = strings.Trim(cfgString(out, "path_prefix"), "/")
		if cfgString(out, "api_base") == "" {
			out["api_base"] = "https://api.github.com"
		}
		if err := needURL("api_base", "GitHub API Base"); err != nil {
			return nil, err
		}
		if raw := cfgString(out, "custom_url"); raw != "" {
			if u, err := url.Parse(raw); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				return nil, errors.New("Custom URL 需为合法的 http/https 地址")
			}
		}
		for _, k := range []string{"owner", "repo", "branch", "path_prefix", "token", "custom_url", "api_base"} {
			if s := cfgString(out, k); s != "" {
				out[k] = s
			}
		}
	case "custom":
		if err := needURL("upload_url", "上传接口地址"); err != nil {
			return nil, err
		}
		if cfgString(out, "file_field") == "" {
			out["file_field"] = "file"
		}
		if cfgString(out, "response_url_path") == "" {
			out["response_url_path"] = "url"
		}
		if raw := cfgString(out, "public_url_prefix"); raw != "" {
			if u, err := url.Parse(raw); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				return nil, errors.New("Public URL Prefix 需为合法的 http/https 地址")
			}
		}
		headers, err := parseConfigHeaders(out)
		if err != nil {
			return nil, err
		}
		out["headers"] = headers
		if extra, ok := out["extra_fields"].(map[string]any); ok {
			out["extra_fields"] = extra
		}
		for _, k := range []string{"upload_url", "file_field", "response_url_path", "public_url_prefix"} {
			if s := cfgString(out, k); s != "" {
				out[k] = s
			}
		}
	}
	return out, nil
}

func maskImageHostConfig(provider string, cfg map[string]any) (map[string]any, bool) {
	masked := cloneConfigMap(cfg)
	hasSecret := false
	switch provider {
	case "s3":
		if cfgString(masked, "secret_key") != "" {
			hasSecret = true
		}
		delete(masked, "secret_key")
	case "github":
		if cfgString(masked, "token") != "" {
			hasSecret = true
		}
		delete(masked, "token")
	case "custom":
		switch h := masked["headers"].(type) {
		case map[string]any:
			if len(h) > 0 {
				hasSecret = true
			}
		case map[string]string:
			if len(h) > 0 {
				hasSecret = true
			}
		}
		delete(masked, "headers")
	}
	return masked, hasSecret
}

func (s *Server) handleAdminGetImageHost(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.store.GetImageHostConfig()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	masked, hasSecret := maskImageHostConfig(cfg.Provider, cfg.Config)
	writeJSON(w, http.StatusOK, map[string]any{
		"provider":   cfg.Provider,
		"config":     masked,
		"has_secret": hasSecret,
		"updated_at": cfg.UpdatedAt,
	})
}

func (s *Server) handleAdminUpdateImageHost(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Provider string         `json:"provider"`
		Config   map[string]any `json:"config"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	if provider == "" {
		provider = "local"
	}
	if req.Config == nil {
		req.Config = map[string]any{}
	}
	existing, err := s.store.GetImageHostConfig()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	cfg := cloneConfigMap(req.Config)
	if provider == existing.Provider {
		if provider == "s3" && cfgString(cfg, "secret_key") == "" {
			cfg["secret_key"] = existing.Config["secret_key"]
		}
		if provider == "github" && cfgString(cfg, "token") == "" {
			cfg["token"] = existing.Config["token"]
		}
		if provider == "custom" {
			if _, ok := cfg["headers"]; !ok {
				cfg["headers"] = existing.Config["headers"]
			}
			if _, ok := cfg["extra_fields"]; !ok {
				if extra, exists := existing.Config["extra_fields"]; exists {
					cfg["extra_fields"] = extra
				}
			}
		}
	}
	normalized, err := normalizeImageHostConfig(provider, cfg)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.SaveImageHostConfig(provider, normalized); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	saved, err := s.store.GetImageHostConfig()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	masked, hasSecret := maskImageHostConfig(saved.Provider, saved.Config)
	writeJSON(w, http.StatusOK, map[string]any{
		"provider":   saved.Provider,
		"config":     masked,
		"has_secret": hasSecret,
		"updated_at": saved.UpdatedAt,
	})
}

func imageMimeType(ext string) string {
	switch ext {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".ico":
		return "image/x-icon"
	}
	return "application/octet-stream"
}

func markdownAltFilename(filename, alt string) string {
	alt = strings.TrimSpace(alt)
	if alt == "" {
		base := filepath.Base(filename)
		ext := filepath.Ext(base)
		alt = strings.TrimSuffix(base, ext)
	}
	if alt == "" {
		alt = "image"
	}
	alt = strings.NewReplacer("[", "\\[", "]", "\\]", "\n", " ", "\r", " ").Replace(alt)
	return alt
}

func resolveURLWithSite(siteURL, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw
	}
	base := strings.TrimRight(siteURL, "/")
	if base == "" {
		return raw
	}
	if strings.HasPrefix(raw, "/") {
		return base + raw
	}
	return base + "/" + raw
}

// uploadImage writes an image to the currently configured image host (local by
// default) and returns both direct URL and Markdown image link.
func (s *Server) uploadImage(ctx context.Context, filename string, data []byte, alt string) (*imageUploadResult, error) {
	ext, err := imageFileExt(filename)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, errors.New("上传文件为空")
	}
	if len(data) > maxUploadBytes {
		return nil, errors.New("上传文件过大（最大 20MB）")
	}
	cfg, err := s.store.GetImageHostConfig()
	if err != nil {
		return nil, err
	}
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if provider == "" {
		provider = "local"
	}
	baseName := filepath.Base(filename)
	var publicURL, path string
	switch provider {
	case "local":
		res, err := s.saveUploadedBytes(filename, data)
		if err != nil {
			return nil, err
		}
		publicURL = resolveURLWithSite(s.cfg.SiteURL, res["url"])
		path = res["path"]
	case "s3":
		publicURL, path, err = uploadToS3(ctx, cfg.Config, filename, ext, data)
		if err != nil {
			return nil, err
		}
	case "github":
		publicURL, path, err = uploadToGitHub(ctx, cfg.Config, filename, ext, data)
		if err != nil {
			return nil, err
		}
	case "custom":
		publicURL, path, err = uploadToCustom(ctx, cfg.Config, filename, ext, data, s.cfg.SiteURL)
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("未知图床提供商：%s", provider)
	}
	mdAlt := markdownAltFilename(filename, alt)
	return &imageUploadResult{
		URL:      publicURL,
		Markdown: fmt.Sprintf("![%s](%s)", mdAlt, publicURL),
		Provider: provider,
		Path:     path,
		Filename: baseName,
	}, nil
}

func imageObjectKey(cfg map[string]any, ext string) string {
	prefix := strings.Trim(cfgString(cfg, "path_prefix"), "/")
	now := store.NowDateTime()
	dir := now.Format("2006/01/02")
	key := dir + "/" + randomHex(16) + ext
	if prefix != "" {
		key = prefix + "/" + key
	}
	return key
}

func httpDoJSON(ctx context.Context, req *http.Request, timeout time.Duration) (*http.Response, []byte, error) {
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req.WithContext(ctx))
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp, body, nil
}

// ---------- S3-compatible storage (AWS SigV4) ----------

func awsURIEncodePath(path string) string {
	segments := strings.Split(path, "/")
	for i, seg := range segments {
		segments[i] = awsURIEncode(seg)
	}
	return strings.Join(segments, "/")
}

func awsURIEncode(s string) string {
	const hexChars = "0123456789ABCDEF"
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' || c == '~' {
			sb.WriteByte(c)
		} else {
			sb.WriteByte('%')
			sb.WriteByte(hexChars[c>>4])
			sb.WriteByte(hexChars[c&0x0F])
		}
	}
	return sb.String()
}

func sha256HexBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

func uploadToS3(ctx context.Context, cfg map[string]any, filename, ext string, data []byte) (string, string, error) {
	endpoint := strings.TrimRight(cfgString(cfg, "endpoint"), "/")
	bucket := cfgString(cfg, "bucket")
	region := cfgString(cfg, "region")
	if region == "" {
		region = "us-east-1"
	}
	accessKey := cfgString(cfg, "access_key")
	secretKey := cfgString(cfg, "secret_key")
	if endpoint == "" || bucket == "" || accessKey == "" || secretKey == "" {
		return "", "", errors.New("S3 图床配置不完整")
	}
	u, err := url.Parse(endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", "", errors.New("S3 Endpoint 无效")
	}
	key := imageObjectKey(cfg, ext)
	pathStyle := cfgBool(cfg, "force_path_style", true)
	host := u.Host
	basePath := strings.TrimRight(u.EscapedPath(), "/")
	var canonicalURI string
	if pathStyle {
		canonicalURI = basePath + "/" + awsURIEncode(bucket) + "/" + awsURIEncodePath(key)
	} else {
		host = bucket + "." + u.Host
		canonicalURI = basePath + "/" + awsURIEncodePath(key)
	}
	payloadHash := sha256HexBytes(data)
	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	canonicalHeaders := "host:" + host + "\n" + "x-amz-content-sha256:" + payloadHash + "\n" + "x-amz-date:" + amzDate + "\n"
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"
	canonicalRequest := "PUT\n" + canonicalURI + "\n\n" + canonicalHeaders + "\n" + signedHeaders + "\n" + payloadHash
	credentialScope := dateStamp + "/" + region + "/s3/aws4_request"
	stringToSign := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + credentialScope + "\n" + sha256HexBytes([]byte(canonicalRequest))
	kDate := hmacSHA256([]byte("AWS4"+secretKey), dateStamp)
	kRegion := hmacSHA256(kDate, region)
	kService := hmacSHA256(kRegion, "s3")
	kSigning := hmacSHA256(kService, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(kSigning, stringToSign))
	authHeader := "AWS4-HMAC-SHA256 Credential=" + accessKey + "/" + credentialScope + ", SignedHeaders=" + signedHeaders + ", Signature=" + signature
	req, err := http.NewRequest(http.MethodPut, u.Scheme+"://"+host+canonicalURI, bytes.NewReader(data))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", authHeader)
	req.Header.Set("x-amz-content-sha256", payloadHash)
	req.Header.Set("x-amz-date", amzDate)
	req.Header.Set("Content-Type", imageMimeType(ext))
	resp, body, err := httpDoJSON(ctx, req, imageHostTimeout)
	if err != nil {
		return "", "", fmt.Errorf("上传到 S3 失败：%w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return "", "", fmt.Errorf("上传到 S3 失败（HTTP %d）：%s", resp.StatusCode, msg)
	}
	publicBase := strings.TrimRight(cfgString(cfg, "public_base_url"), "/")
	if publicBase != "" {
		return publicBase + "/" + awsURIEncodePath(key), key, nil
	}
	if pathStyle {
		return endpoint + "/" + awsURIEncode(bucket) + "/" + awsURIEncodePath(key), key, nil
	}
	return u.Scheme + "://" + bucket + "." + u.Host + basePath + "/" + awsURIEncodePath(key), key, nil
}

// ---------- GitHub repository storage ----------

func uploadToGitHub(ctx context.Context, cfg map[string]any, filename, ext string, data []byte) (string, string, error) {
	owner := cfgString(cfg, "owner")
	repo := cfgString(cfg, "repo")
	branch := cfgString(cfg, "branch")
	if branch == "" {
		branch = "main"
	}
	token := cfgString(cfg, "token")
	if owner == "" || repo == "" || token == "" {
		return "", "", errors.New("GitHub 图床配置不完整")
	}
	apiBase := strings.TrimRight(cfgString(cfg, "api_base"), "/")
	if apiBase == "" {
		apiBase = "https://api.github.com"
	}
	key := imageObjectKey(cfg, ext)
	apiURL := apiBase + "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo) + "/contents/" + awsURIEncodePath(key)
	payload := map[string]any{
		"message": "upload " + filepath.Base(filename),
		"content": base64.StdEncoding.EncodeToString(data),
		"branch":  branch,
	}
	rawPayload, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPut, apiURL, bytes.NewReader(rawPayload))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "izone-image-host")
	req.Header.Set("Content-Type", "application/json")
	resp, body, err := httpDoJSON(ctx, req, imageHostTimeout)
	if err != nil {
		return "", "", fmt.Errorf("上传到 GitHub 失败：%w", err)
	}
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return "", "", fmt.Errorf("上传到 GitHub 失败（HTTP %d）：%s", resp.StatusCode, msg)
	}
	if custom := strings.TrimRight(cfgString(cfg, "custom_url"), "/"); custom != "" {
		return custom + "/" + awsURIEncodePath(key), key, nil
	}
	return "https://raw.githubusercontent.com/" + owner + "/" + repo + "/" + branch + "/" + awsURIEncodePath(key), key, nil
}

// ---------- Custom HTTP uploader (PicGo-style webhook / self-hosted endpoint) ----------

func nestedJSONValue(root any, path string) (string, bool) {
	cur := root
	for _, part := range strings.Split(path, ".") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		m, ok := cur.(map[string]any)
		if !ok {
			return "", false
		}
		cur, ok = m[part]
		if !ok {
			return "", false
		}
	}
	switch v := cur.(type) {
	case string:
		if strings.TrimSpace(v) == "" {
			return "", false
		}
		return strings.TrimSpace(v), true
	case float64:
		return fmt.Sprintf("%v", v), true
	default:
		return "", false
	}
}

func uploadToCustom(ctx context.Context, cfg map[string]any, filename, ext string, data []byte, siteURL string) (string, string, error) {
	uploadURL := cfgString(cfg, "upload_url")
	if uploadURL == "" {
		return "", "", errors.New("自定义上传接口地址不能为空")
	}
	fileField := cfgString(cfg, "file_field")
	if fileField == "" {
		fileField = "file"
	}
	headers, err := parseConfigHeaders(cfg)
	if err != nil {
		return "", "", err
	}
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	if extra, ok := cfg["extra_fields"].(map[string]any); ok {
		keys := make([]string, 0, len(extra))
		for k := range extra {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			_ = writer.WriteField(k, fmt.Sprint(extra[k]))
		}
	}
	part, err := writer.CreateFormFile(fileField, filepath.Base(filename))
	if err != nil {
		return "", "", err
	}
	if _, err := part.Write(data); err != nil {
		return "", "", err
	}
	if err := writer.Close(); err != nil {
		return "", "", err
	}
	objectName := time.Now().Format("20060102150405") + "-" + randomHex(8) + ext
	req, err := http.NewRequest(http.MethodPost, uploadURL, &buf)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, body, err := httpDoJSON(ctx, req, imageHostTimeout)
	if err != nil {
		return "", "", fmt.Errorf("上传到自定义图床失败：%w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return "", "", fmt.Errorf("上传到自定义图床失败（HTTP %d）：%s", resp.StatusCode, msg)
	}
	var decoded any
	if err := json.Unmarshal(body, &decoded); err != nil {
		return "", "", errors.New("自定义图床响应不是合法 JSON")
	}
	var rawURL string
	if s, ok := decoded.(string); ok {
		rawURL = strings.TrimSpace(s)
	} else {
		path := cfgString(cfg, "response_url_path")
		if path == "" {
			path = "url"
		}
		rawURL, _ = nestedJSONValue(decoded, path)
	}
	if rawURL == "" {
		return "", "", errors.New("自定义图床响应中未找到图片 URL，请检查 response_url_path")
	}
	prefix := strings.TrimRight(cfgString(cfg, "public_url_prefix"), "/")
	if prefix != "" && !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = prefix + "/" + strings.TrimLeft(rawURL, "/")
	} else {
		rawURL = resolveURLWithSite(siteURL, rawURL)
	}
	return rawURL, objectName, nil
}
