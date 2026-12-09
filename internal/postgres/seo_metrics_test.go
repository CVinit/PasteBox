package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pastebox/internal/app"
)

func TestSEOTrafficStoreAggregatesPVUVGVAndBotCrawls(t *testing.T) {
	databaseURL := os.Getenv("PASTEBOX_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASTEBOX_TEST_DATABASE_URL to run PostgreSQL SEO traffic integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := ApplyMigrations(ctx, databaseURL); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	t.Cleanup(pool.Close)

	day := time.Date(2032, time.March, 15, 10, 0, 0, 0, time.UTC)
	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanCancel()
		_, _ = pool.Exec(cleanCtx, `DELETE FROM seo_daily_traffic WHERE metric_day = $1`, metricDay(day))
		_, _ = pool.Exec(cleanCtx, `DELETE FROM seo_daily_visitors WHERE metric_day = $1`, metricDay(day))
		_, _ = pool.Exec(cleanCtx, `DELETE FROM seo_daily_sources WHERE metric_day = $1`, metricDay(day))
		_, _ = pool.Exec(cleanCtx, `DELETE FROM seo_daily_pages WHERE metric_day = $1`, metricDay(day))
	})

	store := NewSEOTrafficStore(pool)

	if err := store.RecordSEOTraffic(ctx, app.SEOTrafficEvent{
		Day:         day,
		Path:        "/",
		VisitorHash: "vis_hash_1",
		Source:      app.SEOSourceGoogle,
		IsGoogle:    true,
		IsOrganic:   true,
	}); err != nil {
		t.Fatalf("record google visit: %v", err)
	}
	if err := store.RecordSEOTraffic(ctx, app.SEOTrafficEvent{
		Day:         day,
		Path:        "/clipboard",
		VisitorHash: "vis_hash_1",
		Source:      app.SEOSourceDirect,
	}); err != nil {
		t.Fatalf("record repeat visitor pageview: %v", err)
	}
	if err := store.RecordSEOTraffic(ctx, app.SEOTrafficEvent{
		Day:    day,
		Path:   "/sitemap.xml",
		Source: app.SEOBotGoogle,
		IsBot:  true,
	}); err != nil {
		t.Fatalf("record bot crawl: %v", err)
	}

	summary, err := store.SEOTrafficSummary(ctx, day)
	if err != nil {
		t.Fatalf("read seo traffic summary: %v", err)
	}
	if summary.Today.PV != 2 || summary.Today.UV != 1 || summary.Today.GoogleVisits != 1 || summary.Today.OrganicVisits != 1 || summary.Today.BotCrawls != 1 {
		t.Fatalf("unexpected today summary: %#v", summary.Today)
	}
	if len(summary.Sources) != 2 || len(summary.BotSources) != 1 || len(summary.TopPages) != 2 {
		t.Fatalf("unexpected breakdowns: sources=%#v bots=%#v pages=%#v", summary.Sources, summary.BotSources, summary.TopPages)
	}
}
