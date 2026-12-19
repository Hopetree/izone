package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds runtime configuration. Everything is driven by environment
// variables (or .env style defaults) so the whole blog stays a single Go
// process with a SQLite database and a media directory.
type Config struct {
	Addr          string
	DBPath        string
	MediaDir      string
	WebDistDir    string
	SiteURL       string
	SecretKey     string
	AdminUser     string
	AdminPassword string
	MCPToken      string
	Debug         bool

	// Defaults used when the site_config table is empty.
	SiteLogoName    string
	SiteBaseTitle   string
	SiteEndTitle    string
	SiteDescription string
	SiteKeywords    string
	SiteCreateDate  string
	SiteGithub      string
	SiteICPNumber   string
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// loadDotEnv loads KEY=VALUE pairs from .env (if present) without overriding
// variables already present in the environment.
func loadDotEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}

func Load() Config {
	loadDotEnv(".env")
	siteURL := strings.TrimRight(env("IZONE_SITE_URL", "http://localhost:8000"), "/")
	return Config{
		Addr:          env("IZONE_ADDR", ":8000"),
		DBPath:        env("IZONE_DB_PATH", filepath.Join("data", "izone.db")),
		MediaDir:      env("IZONE_MEDIA_DIR", "media"),
		WebDistDir:    env("IZONE_WEB_DIST", filepath.Join("web", "dist")),
		SiteURL:       siteURL,
		SecretKey:     env("IZONE_SECRET_KEY", "izone-dev-secret-change-me"),
		AdminUser:     env("IZONE_ADMIN_USER", "admin"),
		AdminPassword: env("IZONE_ADMIN_PASSWORD", "admin123"),
		MCPToken:      env("IZONE_MCP_TOKEN", ""),
		Debug:         strings.EqualFold(env("IZONE_DEBUG", "false"), "true") || env("IZONE_DEBUG", "false") == "1",

		SiteLogoName:    env("IZONE_LOGO_NAME", "TendCode"),
		SiteBaseTitle:   "TendCode是一个使用Go搭建的博客",
		SiteEndTitle:    env("IZONE_SITE_END_TITLE", "TendCode_编程笔记"),
		SiteDescription: env("IZONE_SITE_DESCRIPTION", "TendCode是一个个人技术博客，分享编程学习心得与运维实践。"),
		SiteKeywords:    env("IZONE_SITE_KEYWORDS", "TendCode,个人博客,编程笔记"),
		SiteCreateDate:  env("IZONE_SITE_CREATE_DATE", "2018-03-28"),
		SiteGithub:      env("IZONE_GITHUB", "https://github.com/Hopetree"),
		SiteICPNumber:   env("IZONE_BEIAN", "ICP备案信息"),
	}
}

func (c Config) SecretBytes() []byte {
	if strings.HasPrefix(c.SecretKey, "hex:") {
		return []byte(c.SecretKey[4:])
	}
	return []byte(c.SecretKey)
}

func ParseBoolEnv(key string, fallback bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}
