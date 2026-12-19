package server

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Hopetree/izone/internal/store"
)

const maxUploadBytes = 20 << 20

// saveUploadedImage validates and stores an uploaded image under media/upload/...
// and returns the public URL and relative path.
func (s *Server) saveUploadedImage(filename string, src io.Reader) (map[string]string, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	allowed := map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".ico": true}
	if !allowed[ext] {
		return nil, errors.New("仅支持 png/jpg/jpeg/gif/webp/ico 图片")
	}
	now := store.NowDateTime()
	relDir := filepath.Join("upload", now.Format("2006"), now.Format("01"), now.Format("02"))
	absDir := filepath.Join(s.cfg.MediaDir, relDir)
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return nil, err
	}
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	name := hex.EncodeToString(buf) + ext
	dstPath := filepath.Join(absDir, name)
	dst, err := os.Create(dstPath)
	if err != nil {
		return nil, err
	}
	n, copyErr := io.Copy(dst, io.LimitReader(src, maxUploadBytes+1))
	closeErr := dst.Close()
	if copyErr != nil {
		_ = os.Remove(dstPath)
		return nil, copyErr
	}
	if closeErr != nil {
		_ = os.Remove(dstPath)
		return nil, closeErr
	}
	if n > maxUploadBytes {
		_ = os.Remove(dstPath)
		return nil, errors.New("上传文件过大（最大 20MB）")
	}
	if n == 0 {
		_ = os.Remove(dstPath)
		return nil, errors.New("上传文件为空")
	}
	rel := "/media/" + filepath.ToSlash(filepath.Join(relDir, name))
	return map[string]string{
		"url":  rel,
		"path": filepath.ToSlash(filepath.Join(relDir, name)),
	}, nil
}
