package app

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"pastebox/internal/plans"
)

type batchCountingContentStores struct {
	*memoryContentStores
	pasteByIDCalls          atomic.Int32
	pasteSummaryByIDCalls   atomic.Int32
	pasteSummariesCalls     atomic.Int32
	perPasteAttachmentCalls atomic.Int32
	batchAttachmentCalls    atomic.Int32
	perPasteShareCalls      atomic.Int32
	batchShareCalls         atomic.Int32
}

func (s *batchCountingContentStores) PasteByID(ctx context.Context, id string) (Paste, error) {
	s.pasteByIDCalls.Add(1)
	return s.memoryContentStores.PasteByID(ctx, id)
}

func (s *batchCountingContentStores) ListPastesByUserPage(ctx context.Context, userID string, limit int, offset int) ([]Paste, error) {
	rows, err := s.memoryContentStores.ListPastesByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if offset >= len(rows) {
		return []Paste{}, nil
	}
	end := offset + limit
	if end > len(rows) {
		end = len(rows)
	}
	return rows[offset:end], nil
}

func (s *batchCountingContentStores) ListPastesPage(ctx context.Context, limit int, offset int) ([]Paste, error) {
	rows, err := s.memoryContentStores.ListPastes(ctx)
	if err != nil {
		return nil, err
	}
	return slicePastesForPage(rows, limit, offset), nil
}

func (s *batchCountingContentStores) PasteSummaryByID(_ context.Context, id string) (PasteSummary, error) {
	s.pasteSummaryByIDCalls.Add(1)
	paste, ok := s.pastes[id]
	if !ok {
		return PasteSummary{}, ErrStoreNotFound
	}
	return PasteSummary{ID: paste.ID, Title: paste.Title, Status: paste.Status, UpdatedAt: paste.UpdatedAt}, nil
}

func (s *batchCountingContentStores) PasteSummariesByIDs(_ context.Context, ids []string) (map[string]PasteSummary, error) {
	s.pasteSummariesCalls.Add(1)
	out := map[string]PasteSummary{}
	for _, id := range ids {
		if paste, ok := s.pastes[id]; ok {
			out[id] = PasteSummary{ID: paste.ID, Title: paste.Title, Status: paste.Status, UpdatedAt: paste.UpdatedAt}
		}
	}
	return out, nil
}

func (s *batchCountingContentStores) ListAttachmentsByPaste(ctx context.Context, pasteID string) ([]Attachment, error) {
	s.perPasteAttachmentCalls.Add(1)
	return s.memoryContentStores.ListAttachmentsByPaste(ctx, pasteID)
}

func (s *batchCountingContentStores) ListAttachmentsByPastes(_ context.Context, pasteIDs []string) (map[string][]Attachment, error) {
	s.batchAttachmentCalls.Add(1)
	want := map[string]struct{}{}
	for _, id := range pasteIDs {
		want[id] = struct{}{}
	}
	out := map[string][]Attachment{}
	for _, att := range s.attachments {
		if _, ok := want[att.PasteID]; ok {
			out[att.PasteID] = append(out[att.PasteID], att)
		}
	}
	return out, nil
}

func (s *batchCountingContentStores) ListSharesByPaste(_ context.Context, pasteID string) ([]Share, error) {
	s.perPasteShareCalls.Add(1)
	var out []Share
	for _, share := range s.shares {
		if share.PasteID == pasteID {
			out = append(out, share)
		}
	}
	return out, nil
}

func (s *batchCountingContentStores) ListSharesByPastes(_ context.Context, pasteIDs []string) (map[string][]Share, error) {
	s.batchShareCalls.Add(1)
	want := map[string]struct{}{}
	for _, id := range pasteIDs {
		want[id] = struct{}{}
	}
	out := map[string][]Share{}
	for _, share := range s.shares {
		if _, ok := want[share.PasteID]; ok {
			out[share.PasteID] = append(out[share.PasteID], share)
		}
	}
	return out, nil
}

type batchCountingAuthStores struct {
	*memoryAuthStores
	perUserOAuthCalls atomic.Int32
	batchOAuthCalls   atomic.Int32
}

func (s *batchCountingAuthStores) OAuthIdentitiesByUser(ctx context.Context, userID string) ([]OAuthIdentity, error) {
	s.perUserOAuthCalls.Add(1)
	return s.memoryAuthStores.OAuthIdentitiesByUser(ctx, userID)
}

func (s *batchCountingAuthStores) OAuthIdentitiesByUsers(ctx context.Context, userIDs []string) (map[string][]OAuthIdentity, error) {
	s.batchOAuthCalls.Add(1)
	out := map[string][]OAuthIdentity{}
	for _, id := range userIDs {
		items, err := s.memoryAuthStores.OAuthIdentitiesByUser(ctx, id)
		if err != nil {
			return nil, err
		}
		out[id] = items
	}
	return out, nil
}

func TestBatchStoresEliminateNPlusOneQueriesInListsAdminAndShareStatus(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	auth := &batchCountingAuthStores{memoryAuthStores: newMemoryAuthStores()}
	content := &batchCountingContentStores{memoryContentStores: newMemoryContentStores()}

	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth: AuthStores{
			Users:           auth,
			Sessions:        auth,
			Tokens:          auth,
			LoginFailures:   auth,
			OAuthIdentities: auth,
		},
		Content: ContentStores{
			Pastes:      content,
			Attachments: content,
			ObjectRefs:  content,
			Shares:      content,
		},
		DailyMetrics: newMemoryDailyMetricStore(),
	})

	admin, err := svc.SeedAdminWithContext(context.Background(), "admin-batch@example.com", "admin-password-123")
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	owner := registerTestUser(t, svc, "batch-owner@example.com")
	_ = registerTestUser(t, svc, "batch-other@example.com")

	for i := 0; i < 4; i++ {
		p := createTestPaste(t, svc, owner.User.ID, PasteInput{
			Title:            fmt.Sprintf("paste-%d", i),
			Text:             "hello",
			ExpiresInSeconds: 3600,
		})
		if _, err := svc.AddAttachment(owner.User.ID, p.ID, fmt.Sprintf("f-%d.txt", i), "text/plain", []byte("body")); err != nil {
			t.Fatalf("add attachment %d: %v", i, err)
		}
		createTestShare(t, svc, owner.User.ID, p.ID, ShareInput{ExpiresInSeconds: 3600})
	}

	content.perPasteAttachmentCalls.Store(0)
	content.batchAttachmentCalls.Store(0)
	pastes, err := svc.ListPastesWithContext(context.Background(), owner.User.ID, ListOptions{})
	if err != nil || len(pastes) != 4 {
		t.Fatalf("list pastes: got %d (%v)", len(pastes), err)
	}
	if content.batchAttachmentCalls.Load() != 1 || content.perPasteAttachmentCalls.Load() != 0 {
		t.Fatalf("expected 1 batch attachment query and 0 N+1 queries, got batch=%d single=%d", content.batchAttachmentCalls.Load(), content.perPasteAttachmentCalls.Load())
	}

	content.perPasteAttachmentCalls.Store(0)
	content.batchAttachmentCalls.Store(0)
	content.perPasteShareCalls.Store(0)
	content.batchShareCalls.Store(0)
	adminPastes, err := svc.AdminPastesWithContext(context.Background(), admin.ID, ListOptions{})
	if err != nil || len(adminPastes) < 4 {
		t.Fatalf("admin pastes: got %d (%v)", len(adminPastes), err)
	}
	if content.batchAttachmentCalls.Load() != 1 || content.perPasteAttachmentCalls.Load() != 0 {
		t.Fatalf("expected admin pastes batch attachment load, got batch=%d single=%d", content.batchAttachmentCalls.Load(), content.perPasteAttachmentCalls.Load())
	}
	if content.batchShareCalls.Load() != 1 || content.perPasteShareCalls.Load() != 0 {
		t.Fatalf("expected admin pastes batch share load, got batch=%d single=%d", content.batchShareCalls.Load(), content.perPasteShareCalls.Load())
	}

	content.pasteByIDCalls.Store(0)
	content.pasteSummariesCalls.Store(0)
	adminAttachments, err := svc.AdminAttachmentsWithContext(context.Background(), admin.ID, ListOptions{})
	if err != nil || len(adminAttachments) != 4 {
		t.Fatalf("admin attachments: got %d (%v)", len(adminAttachments), err)
	}
	if content.pasteSummariesCalls.Load() != 1 || content.pasteByIDCalls.Load() != 0 {
		t.Fatalf("expected admin attachments to use 1 PasteSummariesByIDs query, got summaries=%d pasteByID=%d", content.pasteSummariesCalls.Load(), content.pasteByIDCalls.Load())
	}

	auth.perUserOAuthCalls.Store(0)
	auth.batchOAuthCalls.Store(0)
	adminUsers, err := svc.AdminUsersWithContext(context.Background(), admin.ID, ListOptions{})
	if err != nil || len(adminUsers) < 3 {
		t.Fatalf("admin users: got %d (%v)", len(adminUsers), err)
	}
	if auth.batchOAuthCalls.Load() != 1 || auth.perUserOAuthCalls.Load() != 0 {
		t.Fatalf("expected admin users to use 1 batch OAuth query, got batch=%d single=%d", auth.batchOAuthCalls.Load(), auth.perUserOAuthCalls.Load())
	}

	// ShareStatusWithContext uses lightweight PasteSummaryByID without full PasteByID text_body load
	tr, err := svc.CreateTransferWithContext(context.Background(), owner.User.ID, TransferInput{
		Title:            "Status Send",
		Text:             strings.Repeat("large-body-", 1024),
		ExpiresInSeconds: 3600,
	})
	if err != nil {
		t.Fatalf("create transfer: %v", err)
	}
	published, err := svc.PublishTransferWithContext(context.Background(), owner.User.ID, tr.ID)
	if err != nil {
		t.Fatalf("publish transfer: %v", err)
	}
	content.pasteByIDCalls.Store(0)
	content.pasteSummaryByIDCalls.Store(0)
	statusView, err := svc.ShareStatusWithContext(context.Background(), published.Share.Token, "", true)
	if err != nil {
		t.Fatalf("share status: %v", err)
	}
	if statusView.CleanupStatus != "active" || content.pasteSummaryByIDCalls.Load() != 1 || content.pasteByIDCalls.Load() != 0 {
		t.Fatalf("expected ShareStatusWithContext to read PasteSummaryByID once without PasteByID, got summary=%d pasteByID=%d status=%q",
			content.pasteSummaryByIDCalls.Load(), content.pasteByIDCalls.Load(), statusView.CleanupStatus)
	}
}

type syncingCatalogStore struct {
	catalog plans.Catalog
}

func (s *syncingCatalogStore) Catalog(_ context.Context) (plans.Catalog, error) {
	return cloneCatalog(s.catalog), nil
}

func (s *syncingCatalogStore) SaveCatalogEntries(_ context.Context, entries plans.Catalog, _ AuditLog) error {
	for _, entry := range entries.Plans {
		for i := range s.catalog.Plans {
			if s.catalog.Plans[i].ID == entry.ID {
				s.catalog.Plans[i] = entry
			}
		}
	}
	for _, entry := range entries.Prices {
		for i := range s.catalog.Prices {
			if s.catalog.Prices[i].ID == entry.ID {
				s.catalog.Prices[i] = entry
			}
		}
	}
	return nil
}

func TestDurableStoresBoundOperationalCachesGuestHashAndCatalogRefresh(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	opsStore := newMemoryOperationalStores()
	auditStore := newMemoryAuditLogStore()
	catalogStore := &syncingCatalogStore{catalog: plans.DefaultCatalog()}

	svcA := newTestServiceWithStorage(t, &now, Stores{
		Operational: OperationalStores{
			Orders:        opsStore,
			WebhookEvents: opsStore,
			Reports:       opsStore,
			Queues:        opsStore,
			Mails:         opsStore,
		},
		AuditLogs: auditStore,
		Catalog:   catalogStore,
	})
	svcB := newTestServiceWithStorage(t, &now, Stores{
		Catalog: catalogStore,
	})

	adminA, err := svcA.SeedAdminWithContext(context.Background(), "admin-mem@example.com", "admin-password-123")
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}

	svcA.mu.Lock()
	for i := 0; i < 320; i++ {
		_ = svcA.auditLocked(context.Background(), adminA.ID, "test.event", fmt.Sprintf("tgt-%d", i), nil)
		_, _ = svcA.recordWebhookEventLocked(context.Background(), "stripe", "charge.succeeded", fmt.Sprintf("ord-%d", i), fmt.Sprintf("idem-%d", i), nil)
		_ = svcA.createMailLocked(context.Background(), &Mail{ID: fmt.Sprintf("mail-%d", i), To: "u@example.com", Subject: "s", CreatedAt: now})
	}
	auditLen := len(svcA.auditLogs)
	webhookLen := len(svcA.webhookEvents)
	mailLen := len(svcA.mails)
	svcA.mu.Unlock()

	if auditLen > maxCachedOperationalItems || webhookLen > maxCachedOperationalItems || mailLen > maxCachedOperationalItems {
		t.Fatalf("expected durable operational caches bounded at %d, got audit=%d webhook=%d mail=%d",
			maxCachedOperationalItems, auditLen, webhookLen, mailLen)
	}

	// Cross-instance Catalog refresh via RefreshRuntimeConfig
	currentPlans := svcA.PlanCatalog().Plans
	currentPlans[0].Name = "Synced Free Tier"
	if _, err := svcA.AdminUpdateCatalogEntries(context.Background(), adminA.ID, AdminPlanUpdate{Plans: currentPlans[:1]}); err != nil {
		t.Fatalf("update catalog entries on instance A: %v", err)
	}
	if _, err := svcB.RefreshRuntimeConfig(context.Background()); err != nil {
		t.Fatalf("refresh runtime config on instance B: %v", err)
	}
	if got := svcB.PlanCatalog().Plans[0].Name; got != "Synced Free Tier" {
		t.Fatalf("expected instance B catalog synced to %q, got %q", "Synced Free Tier", got)
	}

	// Guest creation produces fast unloginable Argon2-formatted hash that rejects password login cleanly
	enabled := true
	if _, err := svcA.AdminUpdateRuntimeConfigWithContext(context.Background(), adminA.ID, RuntimeConfigPatch{
		GuestUploads: &GuestUploadConfigPatch{Enabled: &enabled},
	}); err != nil {
		t.Fatalf("enable guest uploads: %v", err)
	}
	_, guestPaste, err := svcA.CreateGuestPasteWithContext(context.Background(), GuestCreatePasteInput{
		Token:            "guest-secret-token-123456",
		Title:            "Guest",
		Text:             "hi",
		ExpiresInSeconds: 600,
		RemoteIP:         "127.0.0.1",
	})
	if err != nil || guestPaste.ID == "" {
		t.Fatalf("create guest paste: %v", err)
	}
	hash := tokenHash("guest-secret-token-123456")
	guestEmail := "guest+" + hash[:16] + "@" + guestEmailDomain
	if _, err := svcA.Login(context.Background(), guestEmail, "any-password-attempt"); !isAppStatus(err, http.StatusUnauthorized) {
		t.Fatalf("expected guest email login to reject with 401 invalid_credentials, got %v", err)
	}
}
