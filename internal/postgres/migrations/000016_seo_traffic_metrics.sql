CREATE TABLE IF NOT EXISTS seo_daily_traffic (
    metric_day date PRIMARY KEY,
    pv_count bigint NOT NULL DEFAULT 0,
    uv_count bigint NOT NULL DEFAULT 0,
    google_visits bigint NOT NULL DEFAULT 0,
    organic_visits bigint NOT NULL DEFAULT 0,
    bot_crawl_count bigint NOT NULL DEFAULT 0,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS seo_daily_visitors (
    metric_day date NOT NULL,
    visitor_hash text NOT NULL,
    PRIMARY KEY (metric_day, visitor_hash)
);

CREATE INDEX IF NOT EXISTS seo_daily_visitors_day_idx
    ON seo_daily_visitors (metric_day);

CREATE TABLE IF NOT EXISTS seo_daily_sources (
    metric_day date NOT NULL,
    source text NOT NULL,
    is_bot boolean NOT NULL DEFAULT false,
    visits bigint NOT NULL DEFAULT 0,
    PRIMARY KEY (metric_day, source, is_bot)
);

CREATE INDEX IF NOT EXISTS seo_daily_sources_day_idx
    ON seo_daily_sources (metric_day);

CREATE TABLE IF NOT EXISTS seo_daily_pages (
    metric_day date NOT NULL,
    path text NOT NULL,
    pv_count bigint NOT NULL DEFAULT 0,
    google_visits bigint NOT NULL DEFAULT 0,
    organic_visits bigint NOT NULL DEFAULT 0,
    PRIMARY KEY (metric_day, path)
);

CREATE INDEX IF NOT EXISTS seo_daily_pages_day_idx
    ON seo_daily_pages (metric_day);
