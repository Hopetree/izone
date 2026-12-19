ALTER TABLE evolution_works ADD COLUMN slug TEXT NOT NULL DEFAULT '';

UPDATE evolution_works
SET slug = lower(
    CASE
        WHEN lower(artifact_filename) LIKE '%.html' THEN substr(artifact_filename, 1, length(artifact_filename) - 5)
        WHEN lower(artifact_filename) LIKE '%.htm' THEN substr(artifact_filename, 1, length(artifact_filename) - 4)
        ELSE artifact_filename
    END
)
WHERE slug = '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_evolution_works_slug ON evolution_works(slug);
