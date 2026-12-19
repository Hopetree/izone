package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

type ImageHostConfig struct {
	Provider  string         `json:"provider"`
	Config    map[string]any `json:"config"`
	UpdatedAt string         `json:"updated_at,omitempty"`
}

func (s *Store) GetImageHostConfig() (*ImageHostConfig, error) {
	var provider, raw, updated string
	err := s.DB.QueryRow(`SELECT provider, config_data, updated_at FROM image_host_config WHERE id = 1`).Scan(&provider, &raw, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return &ImageHostConfig{Provider: "local", Config: map[string]any{}}, nil
	}
	if err != nil {
		return nil, err
	}
	cfg := map[string]any{}
	if strings.TrimSpace(raw) != "" {
		if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
			cfg = map[string]any{}
		}
	}
	return &ImageHostConfig{Provider: provider, Config: cfg, UpdatedAt: updated}, nil
}

func (s *Store) SaveImageHostConfig(provider string, config map[string]any) error {
	if config == nil {
		config = map[string]any{}
	}
	raw, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(`INSERT INTO image_host_config(id, provider, config_data, updated_at) VALUES (1, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET provider = excluded.provider, config_data = excluded.config_data, updated_at = excluded.updated_at`,
		provider, string(raw), Now())
	return err
}
