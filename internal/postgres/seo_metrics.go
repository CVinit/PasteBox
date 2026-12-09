package postgres

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pastebox/internal/app"
)

type SEOTrafficStore struct {
	pool          *pgxpool.Pool
	pruneMu       sync.Mutex
	lastPrunedDay string
}

func NewSEOTrafficStore(pool *pgxpool.Pool) *SEOTrafficStore {
	return &SEOTrafficStore{pool: pool}
}

func (s *SEOTrafficStore) RecordSEOTraffic(ctx context.Context, event app.SEOTrafficEvent) error {
	day := metricDay(event.Day)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin seo traffic tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if event.IsBot {
		if _, err := tx.Exec(ctx, `
INSERT INTO seo_daily_traffic (metric_day, bot_crawl_count, updated_at)
VALUES ($1, 1, now())
ON CONFLICT (metric_day) DO UPDATE SET
	bot_crawl_count = seo_daily_traffic.bot_crawl_count + 1,
	updated_at = now()
`, day); err != nil {
			return fmt.Errorf("record seo bot traffic: %w", err)
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO seo_daily_sources (metric_day, source, is_bot, visits)
VALUES ($1, $2, true, 1)
ON CONFLICT (metric_day, source, is_bot) DO UPDATE SET
	visits = seo_daily_sources.visits + 1
`, day, event.Source); err != nil {
			return fmt.Errorf("record seo bot source: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit seo bot traffic: %w", err)
		}
		return nil
	}

	var uvDelta int64
	if event.VisitorHash != "" {
		tag, err := tx.Exec(ctx, `
INSERT INTO seo_daily_visitors (metric_day, visitor_hash)
VALUES ($1, $2)
ON CONFLICT (metric_day, visitor_hash) DO NOTHING
`, day, event.VisitorHash)
		if err != nil {
			return fmt.Errorf("record seo daily visitor: %w", err)
		}
		uvDelta = tag.RowsAffected()
	}

	var googleDelta, organicDelta int64
	if event.IsGoogle {
		googleDelta = 1
	}
	if event.IsOrganic {
		organicDelta = 1
	}

	if _, err := tx.Exec(ctx, `
INSERT INTO seo_daily_traffic (metric_day, pv_count, uv_count, google_visits, organic_visits, updated_at)
VALUES ($1, 1, $2, $3, $4, now())
ON CONFLICT (metric_day) DO UPDATE SET
	pv_count = seo_daily_traffic.pv_count + 1,
	uv_count = seo_daily_traffic.uv_count + EXCLUDED.uv_count,
	google_visits = seo_daily_traffic.google_visits + EXCLUDED.google_visits,
	organic_visits = seo_daily_traffic.organic_visits + EXCLUDED.organic_visits,
	updated_at = now()
`, day, uvDelta, googleDelta, organicDelta); err != nil {
		return fmt.Errorf("record seo daily traffic: %w", err)
	}

	if _, err := tx.Exec(ctx, `
INSERT INTO seo_daily_sources (metric_day, source, is_bot, visits)
VALUES ($1, $2, false, 1)
ON CONFLICT (metric_day, source, is_bot) DO UPDATE SET
	visits = seo_daily_sources.visits + 1
`, day, event.Source); err != nil {
		return fmt.Errorf("record seo daily source: %w", err)
	}

	if event.Path != "" {
		if _, err := tx.Exec(ctx, `
INSERT INTO seo_daily_pages (metric_day, path, pv_count, google_visits, organic_visits)
VALUES ($1, $2, 1, $3, $4)
ON CONFLICT (metric_day, path) DO UPDATE SET
	pv_count = seo_daily_pages.pv_count + 1,
	google_visits = seo_daily_pages.google_visits + EXCLUDED.google_visits,
	organic_visits = seo_daily_pages.organic_visits + EXCLUDED.organic_visits
`, day, event.Path, googleDelta, organicDelta); err != nil {
			return fmt.Errorf("record seo daily page: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit seo traffic: %w", err)
	}

	s.maybePruneVisitors(ctx, day)
	return nil
}

func (s *SEOTrafficStore) maybePruneVisitors(ctx context.Context, day time.Time) {
	dayKey := day.Format("2006-01-02")
	s.pruneMu.Lock()
	if s.lastPrunedDay == dayKey {
		s.pruneMu.Unlock()
		return
	}
	s.lastPrunedDay = dayKey
	s.pruneMu.Unlock()

	cutoff := day.AddDate(0, 0, -35)
	_, _ = s.pool.Exec(ctx, `DELETE FROM seo_daily_visitors WHERE metric_day < $1`, cutoff)
}

func (s *SEOTrafficStore) SEOTrafficSummary(ctx context.Context, now time.Time) (app.SEOTrafficSummary, error) {
	today := metricDay(now)
	start7 := today.AddDate(0, 0, -6)
	start14 := today.AddDate(0, 0, -13)
	start30 := today.AddDate(0, 0, -29)

	summary := app.SEOTrafficSummary{
		Daily:      make([]app.SEODailyPoint, 0, 14),
		Sources:    []app.SEOSourceStat{},
		BotSources: []app.SEOSourceStat{},
		TopPages:   []app.SEOPageStat{},
	}

	rows, err := s.pool.Query(ctx, `
SELECT metric_day, pv_count, uv_count, google_visits, organic_visits, bot_crawl_count
FROM seo_daily_traffic
WHERE metric_day >= $1 AND metric_day <= $2
ORDER BY metric_day ASC
`, start30, today)
	if err != nil {
		return app.SEOTrafficSummary{}, fmt.Errorf("query seo daily traffic: %w", err)
	}
	defer rows.Close()

	byDay := map[string]app.SEODailyPoint{}
	todayKey := today.Format("2006-01-02")
	start7Key := start7.Format("2006-01-02")

	for rows.Next() {
		var d time.Time
		var pt app.SEODailyPoint
		if err := rows.Scan(&d, &pt.PV, &pt.UV, &pt.GoogleVisits, &pt.OrganicVisits, &pt.BotCrawls); err != nil {
			return app.SEOTrafficSummary{}, fmt.Errorf("scan seo daily traffic: %w", err)
		}
		key := d.UTC().Format("2006-01-02")
		pt.Day = key
		byDay[key] = pt

		summary.Last30Days.PV += pt.PV
		summary.Last30Days.UV += pt.UV
		summary.Last30Days.GoogleVisits += pt.GoogleVisits
		summary.Last30Days.OrganicVisits += pt.OrganicVisits
		summary.Last30Days.BotCrawls += pt.BotCrawls

		if key >= start7Key {
			summary.Last7Days.PV += pt.PV
			summary.Last7Days.UV += pt.UV
			summary.Last7Days.GoogleVisits += pt.GoogleVisits
			summary.Last7Days.OrganicVisits += pt.OrganicVisits
			summary.Last7Days.BotCrawls += pt.BotCrawls
		}
		if key == todayKey {
			summary.Today.PV += pt.PV
			summary.Today.UV += pt.UV
			summary.Today.GoogleVisits += pt.GoogleVisits
			summary.Today.OrganicVisits += pt.OrganicVisits
			summary.Today.BotCrawls += pt.BotCrawls
		}
	}
	if err := rows.Err(); err != nil {
		return app.SEOTrafficSummary{}, fmt.Errorf("iterate seo daily traffic: %w", err)
	}

	for i := 0; i < 14; i++ {
		key := start14.AddDate(0, 0, i).Format("2006-01-02")
		if pt, ok := byDay[key]; ok {
			summary.Daily = append(summary.Daily, pt)
		} else {
			summary.Daily = append(summary.Daily, app.SEODailyPoint{Day: key})
		}
	}

	sourceRows, err := s.pool.Query(ctx, `
SELECT source, is_bot, COALESCE(SUM(visits), 0) AS total_visits
FROM seo_daily_sources
WHERE metric_day >= $1 AND metric_day <= $2
GROUP BY source, is_bot
ORDER BY total_visits DESC, source ASC
`, start30, today)
	if err != nil {
		return app.SEOTrafficSummary{}, fmt.Errorf("query seo daily sources: %w", err)
	}
	defer sourceRows.Close()
	for sourceRows.Next() {
		var src string
		var isBot bool
		var visits int64
		if err := sourceRows.Scan(&src, &isBot, &visits); err != nil {
			return app.SEOTrafficSummary{}, fmt.Errorf("scan seo daily sources: %w", err)
		}
		if visits <= 0 {
			continue
		}
		if isBot {
			summary.BotSources = append(summary.BotSources, app.SEOSourceStat{Source: src, Visits: visits})
		} else {
			summary.Sources = append(summary.Sources, app.SEOSourceStat{Source: src, Visits: visits})
		}
	}
	if err := sourceRows.Err(); err != nil {
		return app.SEOTrafficSummary{}, fmt.Errorf("iterate seo daily sources: %w", err)
	}

	pageRows, err := s.pool.Query(ctx, `
SELECT path, COALESCE(SUM(pv_count), 0) AS total_pv, COALESCE(SUM(google_visits), 0) AS total_gv, COALESCE(SUM(organic_visits), 0) AS total_organic
FROM seo_daily_pages
WHERE metric_day >= $1 AND metric_day <= $2
GROUP BY path
ORDER BY total_pv DESC, total_organic DESC, path ASC
LIMIT 15
`, start30, today)
	if err != nil {
		return app.SEOTrafficSummary{}, fmt.Errorf("query seo daily pages: %w", err)
	}
	defer pageRows.Close()
	for pageRows.Next() {
		var stat app.SEOPageStat
		if err := pageRows.Scan(&stat.Path, &stat.PV, &stat.GoogleVisits, &stat.OrganicVisits); err != nil {
			return app.SEOTrafficSummary{}, fmt.Errorf("scan seo daily pages: %w", err)
		}
		if stat.PV > 0 {
			summary.TopPages = append(summary.TopPages, stat)
		}
	}
	if err := pageRows.Err(); err != nil {
		return app.SEOTrafficSummary{}, fmt.Errorf("iterate seo daily pages: %w", err)
	}

	return summary, nil
}
