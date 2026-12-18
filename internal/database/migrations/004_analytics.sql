CREATE TABLE IF NOT EXISTS page_daily_views (
    date TEXT NOT NULL,
    page TEXT NOT NULL,
    views INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (date, page)
);
CREATE INDEX IF NOT EXISTS idx_page_daily_views_date ON page_daily_views(date);

CREATE TABLE IF NOT EXISTS daily_visitors (
    date TEXT NOT NULL,
    visitor_id TEXT NOT NULL,
    PRIMARY KEY (date, visitor_id)
);
CREATE INDEX IF NOT EXISTS idx_daily_visitors_date ON daily_visitors(date);

CREATE TABLE IF NOT EXISTS visit_hourly (
    date TEXT NOT NULL,
    hour INTEGER NOT NULL,
    views INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (date, hour)
);
