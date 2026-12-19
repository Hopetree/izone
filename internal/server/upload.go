package server

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/Hopetree/izone/internal/store"
)

const maxUploadBytes = 20 << 20

var allowedImageExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".ico": true,
}

func imageFileExt(filename string) (string, error) {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	if !allowedImageExts[ext] {
		return "", errors.New("仅支持 png/jpg/jpeg/gif/webp/ico 图片")
	}
	return ext, nil
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

// saveUploadedBytes stores an image under media/upload/YYYY/MM/DD/ and returns
// the relative media URL and path. It is used by the built-in local image host.
func (s *Server) saveUploadedBytes(filename string, data []byte) (map[string]string, error) {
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
	now := store.NowDateTime()
	relDir := filepath.Join("upload", now.Format("2006"), now.Format("01"), now.Format("02"))
	absDir := filepath.Join(s.cfg.MediaDir, relDir)
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return nil, err
	}
	name := randomHex(16) + ext
	dstPath := filepath.Join(absDir, name)
	if err := os.WriteFile(dstPath, data, 0o644); err != nil {
		return nil, err
	}
	rel := "/media/" + filepath.ToSlash(filepath.Join(relDir, name))
	return map[string]string{
		"url":  rel,
		"path": filepath.ToSlash(filepath.Join(relDir, name)),
	}, nil
}
