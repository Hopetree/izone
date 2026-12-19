package store

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

const (
	TokenRoleReadonly = "readonly"
	TokenRoleAdmin    = "admin"
)

var (
	ErrTokenNotFound = errors.New("访问令牌不存在")
	ErrTokenRevoked  = errors.New("已吊销的令牌不能轮换")
	ErrTokenExpired  = errors.New("令牌已过期，请新建令牌")
)

// APIToken is a platform access token stored as a SHA-256 hash. The plaintext
// token is only returned once when it is created or rotated.
type APIToken struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	TokenPrefix string  `json:"token_prefix"`
	Role        string  `json:"role"`
	ExpiresAt   *string `json:"expires_at"`
	RevokedAt   *string `json:"revoked_at"`
	CreatedAt   string  `json:"created_at"`
	LastUsedAt  *string `json:"last_used_at"`
}

func scanAPIToken(scan func(dest ...any) error) (APIToken, error) {
	var t APIToken
	var expires, revoked, lastUsed sql.NullString
	err := scan(&t.ID, &t.Name, &t.TokenPrefix, &t.Role, &expires, &revoked, &t.CreatedAt, &lastUsed)
	if expires.Valid {
		v := expires.String
		t.ExpiresAt = &v
	}
	if revoked.Valid {
		v := revoked.String
		t.RevokedAt = &v
	}
	if lastUsed.Valid {
		v := lastUsed.String
		t.LastUsedAt = &v
	}
	return t, err
}

const apiTokenSelect = `SELECT id, name, token_prefix, role, expires_at, revoked_at, created_at, last_used_at FROM api_tokens`

func generateAPIToken() (plaintext, hash, prefix string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", "", err
	}
	plaintext = "izt_" + base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(plaintext))
	hash = hex.EncodeToString(sum[:])
	prefix = plaintext
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}
	return plaintext, hash, prefix, nil
}

func (s *Store) ListAPITokens() ([]APIToken, error) {
	rows, err := s.DB.Query(apiTokenSelect + ` ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []APIToken{}
	for rows.Next() {
		t, err := scanAPIToken(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) GetAPITokenByID(id int64) (*APIToken, error) {
	row := s.DB.QueryRow(apiTokenSelect+` WHERE id = ?`, id)
	t, err := scanAPIToken(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// CreateAPIToken generates a new token, stores only its hash, and returns the
// plaintext token together with the stored metadata.
func (s *Store) CreateAPIToken(name, role string, expiresAt *time.Time) (string, *APIToken, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", nil, errors.New("令牌名称不能为空")
	}
	if role != TokenRoleReadonly && role != TokenRoleAdmin {
		return "", nil, errors.New("令牌角色仅支持 readonly 或 admin")
	}
	plaintext, hash, prefix, err := generateAPIToken()
	if err != nil {
		return "", nil, err
	}
	now := Now()
	var expiresParam any
	var expiresStr *string
	if expiresAt != nil {
		v := expiresAt.In(shanghai).Format("2006-01-02 15:04:05")
		expiresParam = v
		expiresStr = &v
	}
	res, err := s.DB.Exec(`INSERT INTO api_tokens(name, token_hash, token_prefix, role, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`, name, hash, prefix, role, expiresParam, now)
	if err != nil {
		return "", nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return "", nil, err
	}
	return plaintext, &APIToken{
		ID: id, Name: name, TokenPrefix: prefix, Role: role,
		ExpiresAt: expiresStr, CreatedAt: now,
	}, nil
}

// GetAPITokenByToken looks up a token by its plaintext value using SHA-256.
func (s *Store) GetAPITokenByToken(token string) (*APIToken, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, nil
	}
	sum := sha256.Sum256([]byte(token))
	hash := hex.EncodeToString(sum[:])
	row := s.DB.QueryRow(apiTokenSelect+` WHERE token_hash = ?`, hash)
	t, err := scanAPIToken(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// RotateAPIToken replaces the token secret in place. The old plaintext becomes
// invalid immediately; name, role and expiry are preserved. Revoked or expired
// tokens cannot be rotated.
func (s *Store) RotateAPIToken(id int64) (string, *APIToken, error) {
	t, err := s.GetAPITokenByID(id)
	if err != nil {
		return "", nil, err
	}
	if t == nil {
		return "", nil, ErrTokenNotFound
	}
	if t.RevokedAt != nil {
		return "", nil, ErrTokenRevoked
	}
	if t.ExpiresAt != nil && Now() >= *t.ExpiresAt {
		return "", nil, ErrTokenExpired
	}
	plaintext, hash, prefix, err := generateAPIToken()
	if err != nil {
		return "", nil, err
	}
	if _, err := s.DB.Exec(`UPDATE api_tokens SET token_hash = ?, token_prefix = ?, last_used_at = NULL WHERE id = ?`, hash, prefix, id); err != nil {
		return "", nil, err
	}
	t.TokenPrefix = prefix
	t.LastUsedAt = nil
	return plaintext, t, nil
}

// RevokeAPIToken marks a token as revoked, immediately invalidating it while
// keeping the record for audit/visibility. Revoking an already revoked token is
// idempotent.
func (s *Store) RevokeAPIToken(id int64) (*APIToken, error) {
	t, err := s.GetAPITokenByID(id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, ErrTokenNotFound
	}
	if t.RevokedAt == nil {
		now := Now()
		if _, err := s.DB.Exec(`UPDATE api_tokens SET revoked_at = ? WHERE id = ?`, now, id); err != nil {
			return nil, err
		}
		t.RevokedAt = &now
	}
	return t, nil
}

func (s *Store) TouchAPIToken(id int64) error {
	_, err := s.DB.Exec(`UPDATE api_tokens SET last_used_at = ? WHERE id = ?`, Now(), id)
	return err
}

func (s *Store) DeleteAPIToken(id int64) (bool, error) {
	res, err := s.DB.Exec(`DELETE FROM api_tokens WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
