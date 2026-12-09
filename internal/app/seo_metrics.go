package app

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	SEOSourceGoogle     = "google"
	SEOSourceBing       = "bing"
	SEOSourceBaidu      = "baidu"
	SEOSourceDuckDuckGo = "duckduckgo"
	SEOSourceAISearch   = "ai_search"
	SEOSourceSocial     = "social"
	SEOSourceDirect     = "direct"
	SEOSourceReferral   = "referral"

	SEOBotGoogle = "bot_google"
	SEOBotBing   = "bot_bing"
	SEOBotBaidu  = "bot_baidu"
	SEOBotAI     = "bot_ai"
	SEOBotOther  = "bot_other"
)

type SEOTrafficEvent struct {
	Day         time.Time
	Path        string
	VisitorHash string
	Source      string
	IsBot       bool
	IsGoogle    bool
	IsOrganic   bool
}

type SEOTrafficWindow struct {
	PV            int64 `json:"pv"`
	UV            int64 `json:"uv"`
	GoogleVisits  int64 `json:"googleVisits"`
	OrganicVisits int64 `json:"organicVisits"`
	BotCrawls     int64 `json:"botCrawls"`
}

type SEODailyPoint struct {
	Day           string `json:"day"`
	PV            int64  `json:"pv"`
	UV            int64  `json:"uv"`
	GoogleVisits  int64  `json:"googleVisits"`
	OrganicVisits int64  `json:"organicVisits"`
	BotCrawls     int64  `json:"botCrawls"`
}

type SEOSourceStat struct {
	Source string `json:"source"`
	Visits int64  `json:"visits"`
}

type SEOPageStat struct {
	Path          string `json:"path"`
	PV            int64  `json:"pv"`
	GoogleVisits  int64  `json:"googleVisits"`
	OrganicVisits int64  `json:"organicVisits"`
}

type SEOTrafficSummary struct {
	Today         SEOTrafficWindow `json:"today"`
	Last7Days     SEOTrafficWindow `json:"last7Days"`
	Last30Days    SEOTrafficWindow `json:"last30Days"`
	Daily         []SEODailyPoint  `json:"daily"`
	Sources       []SEOSourceStat  `json:"sources"`
	BotSources    []SEOSourceStat  `json:"botSources"`
	TopPages      []SEOPageStat    `json:"topPages"`
	IndexedRoutes int              `json:"indexedRoutes"`
}

type SEOTrafficStore interface {
	RecordSEOTraffic(ctx context.Context, event SEOTrafficEvent) error
	SEOTrafficSummary(ctx context.Context, now time.Time) (SEOTrafficSummary, error)
}

func IsOrganicSEOSource(source string) bool {
	switch source {
	case SEOSourceGoogle, SEOSourceBing, SEOSourceBaidu, SEOSourceDuckDuckGo, SEOSourceAISearch:
		return true
	default:
		return false
	}
}

func normalizeSEODay(day time.Time) time.Time {
	if day.IsZero() {
		day = time.Now().UTC()
	}
	y, m, d := day.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *Service) Now() time.Time {
	if s == nil || s.now == nil {
		return time.Now().UTC()
	}
	return s.now().UTC()
}

func (s *Service) RecordSEOTrafficWithContext(ctx context.Context, event SEOTrafficEvent) error {
	if s == nil || s.seoTraffic == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if event.Day.IsZero() {
		event.Day = s.Now()
	}
	event.Day = normalizeSEODay(event.Day)
	event.Path = strings.TrimSpace(event.Path)
	event.Source = strings.TrimSpace(event.Source)
	if event.Source == "" {
		if event.IsBot {
			event.Source = SEOBotOther
		} else {
			event.Source = SEOSourceDirect
		}
	}
	if !event.IsBot {
		event.IsGoogle = event.Source == SEOSourceGoogle
		event.IsOrganic = IsOrganicSEOSource(event.Source)
	}
	return s.seoTraffic.RecordSEOTraffic(ctx, event)
}

func (s *Service) AdminSEOTrafficWithContext(ctx context.Context, actorID string, indexedRoutes int) (SEOTrafficSummary, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	s.mu.Lock()
	err := s.requireAdminLocked(ctx, actorID)
	now := s.now().UTC()
	store := s.seoTraffic
	s.mu.Unlock()
	if err != nil {
		return SEOTrafficSummary{}, err
	}
	var summary SEOTrafficSummary
	if store != nil {
		summary, err = store.SEOTrafficSummary(ctx, now)
		if err != nil {
			return SEOTrafficSummary{}, err
		}
	}
	if summary.Daily == nil {
		summary.Daily = []SEODailyPoint{}
	}
	if summary.Sources == nil {
		summary.Sources = []SEOSourceStat{}
	}
	if summary.BotSources == nil {
		summary.BotSources = []SEOSourceStat{}
	}
	if summary.TopPages == nil {
		summary.TopPages = []SEOPageStat{}
	}
	summary.IndexedRoutes = indexedRoutes
	return summary, nil
}

type memorySEODayBucket struct {
	pv            int64
	uv            int64
	googleVisits  int64
	organicVisits int64
	botCrawls     int64
	visitors      map[string]struct{}
	sources       map[string]int64
	botSources    map[string]int64
	pages         map[string]*SEOPageStat
}

type memorySEOTrafficStore struct {
	mu   sync.Mutex
	days map[string]*memorySEODayBucket
}

func newMemorySEOTrafficStore() *memorySEOTrafficStore {
	return &memorySEOTrafficStore{
		days: map[string]*memorySEODayBucket{},
	}
}

func (m *memorySEOTrafficStore) bucketLocked(dayKey string) *memorySEODayBucket {
	b, ok := m.days[dayKey]
	if !ok {
		b = &memorySEODayBucket{
			visitors:   map[string]struct{}{},
			sources:    map[string]int64{},
			botSources: map[string]int64{},
			pages:      map[string]*SEOPageStat{},
		}
		m.days[dayKey] = b
	}
	return b
}

func (m *memorySEOTrafficStore) RecordSEOTraffic(_ context.Context, event SEOTrafficEvent) error {
	day := normalizeSEODay(event.Day)
	dayKey := day.Format("2006-01-02")
	cutoffKey := day.AddDate(0, 0, -40).Format("2006-01-02")

	m.mu.Lock()
	defer m.mu.Unlock()

	for k := range m.days {
		if k < cutoffKey {
			delete(m.days, k)
		}
	}

	b := m.bucketLocked(dayKey)
	if event.IsBot {
		b.botCrawls++
		b.botSources[event.Source]++
		return nil
	}

	b.pv++
	if event.VisitorHash != "" {
		if _, seen := b.visitors[event.VisitorHash]; !seen {
			b.visitors[event.VisitorHash] = struct{}{}
			b.uv++
		}
	}
	if event.IsGoogle {
		b.googleVisits++
	}
	if event.IsOrganic {
		b.organicVisits++
	}
	b.sources[event.Source]++
	if event.Path != "" {
		page, ok := b.pages[event.Path]
		if !ok {
			page = &SEOPageStat{Path: event.Path}
			b.pages[event.Path] = page
		}
		page.PV++
		if event.IsGoogle {
			page.GoogleVisits++
		}
		if event.IsOrganic {
			page.OrganicVisits++
		}
	}
	return nil
}

func (m *memorySEOTrafficStore) SEOTrafficSummary(_ context.Context, now time.Time) (SEOTrafficSummary, error) {
	today := normalizeSEODay(now)
	todayKey := today.Format("2006-01-02")
	start7Key := today.AddDate(0, 0, -6).Format("2006-01-02")
	start14 := today.AddDate(0, 0, -13)
	start30Key := today.AddDate(0, 0, -29).Format("2006-01-02")

	m.mu.Lock()
	defer m.mu.Unlock()

	summary := SEOTrafficSummary{
		Daily:      make([]SEODailyPoint, 0, 14),
		Sources:    []SEOSourceStat{},
		BotSources: []SEOSourceStat{},
		TopPages:   []SEOPageStat{},
	}

	sources30 := map[string]int64{}
	botSources30 := map[string]int64{}
	pages30 := map[string]*SEOPageStat{}

	for dayKey, b := range m.days {
		if dayKey > todayKey || dayKey < start30Key {
			continue
		}
		addWindow := func(w *SEOTrafficWindow) {
			w.PV += b.pv
			w.UV += b.uv
			w.GoogleVisits += b.googleVisits
			w.OrganicVisits += b.organicVisits
			w.BotCrawls += b.botCrawls
		}
		addWindow(&summary.Last30Days)
		if dayKey >= start7Key {
			addWindow(&summary.Last7Days)
		}
		if dayKey == todayKey {
			addWindow(&summary.Today)
		}
		for src, count := range b.sources {
			sources30[src] += count
		}
		for src, count := range b.botSources {
			botSources30[src] += count
		}
		for path, page := range b.pages {
			agg, ok := pages30[path]
			if !ok {
				agg = &SEOPageStat{Path: path}
				pages30[path] = agg
			}
			agg.PV += page.PV
			agg.GoogleVisits += page.GoogleVisits
			agg.OrganicVisits += page.OrganicVisits
		}
	}

	for i := 0; i < 14; i++ {
		d := start14.AddDate(0, 0, i)
		key := d.Format("2006-01-02")
		point := SEODailyPoint{Day: key}
		if b, ok := m.days[key]; ok {
			point.PV = b.pv
			point.UV = b.uv
			point.GoogleVisits = b.googleVisits
			point.OrganicVisits = b.organicVisits
			point.BotCrawls = b.botCrawls
		}
		summary.Daily = append(summary.Daily, point)
	}

	summary.Sources = sortedSEOSourceStats(sources30)
	summary.BotSources = sortedSEOSourceStats(botSources30)
	summary.TopPages = sortedSEOPageStats(pages30, 15)
	return summary, nil
}

func sortedSEOSourceStats(counts map[string]int64) []SEOSourceStat {
	out := make([]SEOSourceStat, 0, len(counts))
	for src, visits := range counts {
		if visits > 0 {
			out = append(out, SEOSourceStat{Source: src, Visits: visits})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Visits == out[j].Visits {
			return out[i].Source < out[j].Source
		}
		return out[i].Visits > out[j].Visits
	})
	return out
}

func sortedSEOPageStats(pages map[string]*SEOPageStat, limit int) []SEOPageStat {
	out := make([]SEOPageStat, 0, len(pages))
	for _, p := range pages {
		if p.PV > 0 {
			out = append(out, *p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].PV == out[j].PV {
			if out[i].OrganicVisits == out[j].OrganicVisits {
				return out[i].Path < out[j].Path
			}
			return out[i].OrganicVisits > out[j].OrganicVisits
		}
		return out[i].PV > out[j].PV
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}
