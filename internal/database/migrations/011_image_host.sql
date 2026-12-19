CREATE TABLE IF NOT EXISTS image_host_config (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    provider TEXT NOT NULL DEFAULT 'local',
    config_data TEXT NOT NULL DEFAULT '{}',
    updated_at TEXT NOT NULL
);
