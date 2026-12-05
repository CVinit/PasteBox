package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"pastebox/internal/config"
	"pastebox/internal/plans"
)

func TestExpiredContentIsHiddenFromOwnerSearchDownloadAndShare(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	user := registerTestUser(t, svc, "owner@example.com")
	paste := createTestPaste(t, svc, user.User.ID, PasteInput{Title: "expires", Text: "secret", ExpiresInSeconds: 60})
	attachment := addTestAttachment(t, svc, user.User.ID, paste.ID, "note.txt", []byte("attachment"))
	share := createTestShare(t, svc, user.User.ID, paste.ID, ShareInput{ExpiresInSeconds: 60})

	now = now.Add(61 * time.Second)

	if _, err := svc.GetPaste(user.User.ID, paste.ID); !hasAppStatus(err, http.StatusGone) {
		t.Fatalf("expected expired owner read to return 410, got %v", err)
	}
	items, err := svc.ListPastes(user.User.ID, ListOptions{Query: "secret"})
	if err != nil {
		t.Fatalf("list pastes: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected expired paste to be hidden from search, got %d item(s)", len(items))
	}
	if _, _, err := svc.DownloadAttachment(user.User.ID, attachment.ID); !hasAppStatus(err, http.StatusGone) {
		t.Fatalf("expected expired owner download to return 410, got %v", err)
	}
	if _, _, err := svc.AccessShare(share.Token, "", ""); !hasAppStatus(err, http.StatusGone) {
		t.Fatalf("expected expired share access to return 410, got %v", err)
	}
}

func TestShareVisitAndDownloadLimitsAreSeparate(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	user := registerTestUser(t, svc, "owner@example.com")
	paste := createTestPaste(t, svc, user.User.ID, PasteInput{Title: "share", Text: "visible", ExpiresInSeconds: 3600})
	attachment := addTestAttachment(t, svc, user.User.ID, paste.ID, "file.txt", []byte("download"))
	runCleanScan(t, svc, attachment.ID)
	share := createTestShare(t, svc, user.User.ID, paste.ID, ShareInput{
		Password:         "pw",
		MaxVisits:        1,
		MaxDownloads:     1,
		ExpiresInSeconds: 3600,
	})

	if _, _, err := svc.AccessShare(share.Token, "pw", ""); err != nil {
		t.Fatalf("first share access: %v", err)
	}
	if _, _, err := svc.AccessShare(share.Token, "pw", ""); !hasAppCode(err, "visit_limit_reached") {
		t.Fatalf("expected second access to hit visit limit, got %v", err)
	}
	if _, _, err := svc.DownloadSharedAttachment(share.Token, "pw", attachment.ID, ""); err != nil {
		t.Fatalf("download after visit limit should still use separate download limit: %v", err)
	}
	if _, _, err := svc.DownloadSharedAttachment(share.Token, "pw", attachment.ID, ""); !hasAppCode(err, "download_limit_reached") {
		t.Fatalf("expected second download to hit download limit, got %v", err)
	}
}

func TestLoginRequiredShareRejectsAnonymousAccess(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	user := registerTestUser(t, svc, "owner@example.com")
	paste := createTestPaste(t, svc, user.User.ID, PasteInput{Title: "login share", Text: "visible", ExpiresInSeconds: 3600})
	share := createTestShare(t, svc, user.User.ID, paste.ID, ShareInput{LoginRequired: true, ExpiresInSeconds: 3600})

	if _, _, err := svc.AccessShare(share.Token, "", ""); !hasAppCode(err, "login_required") {
		t.Fatalf("expected anonymous access to require login, got %v", err)
	}
	if _, _, err := svc.AccessShare(share.Token, "", user.User.ID); err != nil {
		t.Fatalf("authenticated share access: %v", err)
	}
}

func TestPlanQuotasAreEnforcedServerSide(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	user := registerTestUser(t, svc, "quota@example.com")

	largeText := strings.Repeat("x", int(svc.catalog.Plans[0].SingleTextBytes)+1)
	if _, err := svc.CreatePaste(user.User.ID, PasteInput{Text: largeText, ExpiresInSeconds: 60}); !hasAppCode(err, "text_too_large") {
		t.Fatalf("expected text size quota error, got %v", err)
	}

	for i := 0; i < svc.catalog.Plans[0].ActivePasteLimit; i++ {
		createTestPaste(t, svc, user.User.ID, PasteInput{Title: "paste", Text: "ok", ExpiresInSeconds: 60})
	}
	if _, err := svc.CreatePaste(user.User.ID, PasteInput{Text: "one too many", ExpiresInSeconds: 60}); !hasAppCode(err, "active_paste_limit") {
		t.Fatalf("expected active paste quota error, got %v", err)
	}

	now = now.Add(61 * time.Second)
	if _, err := svc.CreatePaste(user.User.ID, PasteInput{Text: "allowed after expiry", ExpiresInSeconds: 60}); err != nil {
		t.Fatalf("expired content should release logical quota: %v", err)
	}
}

func TestPasteTagLimitsFollowCurrentPlan(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	user := registerTestUser(t, svc, "tags@example.com")

	if _, err := svc.CreatePaste(user.User.ID, PasteInput{Text: "free", Tags: []string{"alpha"}, ExpiresInSeconds: 60}); !hasAppCode(err, "tag_limit") {
		t.Fatalf("expected free plan tag limit error, got %v", err)
	}

	svc.usersByID[user.User.ID].PlanID = "plus"
	created := createTestPaste(t, svc, user.User.ID, PasteInput{Text: "plus", Tags: []string{"alpha", "beta", "gamma", "delta", "epsilon"}, ExpiresInSeconds: 60})
	if len(created.Tags) != 5 {
		t.Fatalf("expected five normalized tags, got %#v", created.Tags)
	}

	if _, err := svc.CreatePaste(user.User.ID, PasteInput{Text: "too many", Tags: []string{"a", "b", "c", "d", "e", "f"}, ExpiresInSeconds: 60}); !hasAppCode(err, "tag_limit") {
		t.Fatalf("expected create tag limit error, got %v", err)
	}
	if _, err := svc.UpdatePaste(user.User.ID, created.ID, PastePatch{Tags: []string{"a", "b", "c", "d", "e", "f"}, HasTags: true}); !hasAppCode(err, "tag_limit") {
		t.Fatalf("expected update tag limit error, got %v", err)
	}
	updated, err := svc.UpdatePaste(user.User.ID, created.ID, PastePatch{Tags: []string{"new", "alpha"}, HasTags: true})
	if err != nil {
		t.Fatalf("expected in-limit tag update: %v", err)
	}
	if len(updated.Tags) != 2 || updated.Tags[0] != "alpha" || updated.Tags[1] != "new" {
		t.Fatalf("expected sorted normalized tags, got %#v", updated.Tags)
	}
}

func TestDowngradedPasteTagsRemainSearchableButReadOnly(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	user := registerTestUser(t, svc, "downgrade-tags@example.com")
	svc.usersByID[user.User.ID].PlanID = "pro"

	created := createTestPaste(t, svc, user.User.ID, PasteInput{Title: "Tagged", Text: "body", Tags: testTags(20), ExpiresInSeconds: 60})
	svc.usersByID[user.User.ID].PlanID = "plus"

	items, err := svc.ListPastes(user.User.ID, ListOptions{Tag: "tag-19"})
	if err != nil {
		t.Fatalf("list by tag after downgrade: %v", err)
	}
	if len(items) != 1 || items[0].ID != created.ID || len(items[0].Tags) != 20 {
		t.Fatalf("expected downgraded tags to remain searchable, got %#v", items)
	}

	renamed := "Renamed"
	if _, err := svc.UpdatePaste(user.User.ID, created.ID, PastePatch{Title: &renamed}); err != nil {
		t.Fatalf("expected non-tag edit after downgrade to succeed: %v", err)
	}
	if _, err := svc.UpdatePaste(user.User.ID, created.ID, PastePatch{Tags: testTags(20), HasTags: true}); err != nil {
		t.Fatalf("expected unchanged tags after downgrade to be accepted: %v", err)
	}
	if _, err := svc.UpdatePaste(user.User.ID, created.ID, PastePatch{Tags: []string{"tag-0", "tag-1"}, HasTags: true}); !hasAppCode(err, "tag_limit") {
		t.Fatalf("expected downgraded tag edit to be read-only, got %v", err)
	}
}

func TestTextCreateCountsAgainstDailyUploadQuota(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	svc.catalog.Plans[0].DailyUploadBytes = 5
	svc.catalog.Plans[0].SingleTextBytes = 64
	svc.catalog.Plans[0].SinglePasteBytes = 64
	svc.catalog.Plans[0].ActiveStorageBytes = 64
	user := registerTestUser(t, svc, "daily-text@example.com")

	if _, err := svc.CreatePaste(user.User.ID, PasteInput{Text: "12345", ExpiresInSeconds: 60}); err != nil {
		t.Fatalf("expected first text paste within daily upload quota: %v", err)
	}
	if _, err := svc.CreatePaste(user.User.ID, PasteInput{Text: "x", ExpiresInSeconds: 60}); !hasAppCode(err, "daily_upload_limit") {
		t.Fatalf("expected second text paste to hit daily upload quota, got %v", err)
	}
}

func TestPasteDailyMetricTransactionsOwnTextMutations(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	transactions := &failingBusinessTransactionStore{}
	svc := newTestServiceWithStorage(t, &now, Stores{
		BusinessTransactions: transactions,
		DailyMetrics:         failingDailyMetricStore{writeErr: errors.New("standalone metric store must not be used")},
	})
	owner := registerTestUser(t, svc, "paste-metric-transaction@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Text: "base", ExpiresInSeconds: 3600})
	if transactions.pasteCreates != 1 {
		t.Fatalf("expected transactional paste create, got %d", transactions.pasteCreates)
	}
	if _, err := svc.UpdatePaste(owner.User.ID, paste.ID, PastePatch{Text: ptr("expanded")}); err != nil {
		t.Fatalf("transactional paste update: %v", err)
	}
	if transactions.pasteUpdates != 1 {
		t.Fatalf("expected transactional paste update, got %d", transactions.pasteUpdates)
	}
}

func TestDailyMetricReadFailureBlocksQuotaMutations(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	storeErr := errors.New("daily metric read failed")
	svc := newTestServiceWithDailyMetrics(t, &now, failingDailyMetricStore{readErr: storeErr})
	user := registerTestUser(t, svc, "metric-read@example.com")

	if _, err := svc.CreatePaste(user.User.ID, PasteInput{Text: "blocked", ExpiresInSeconds: 60}); !errors.Is(err, storeErr) {
		t.Fatalf("expected daily metric read error, got %v", err)
	}
	pastes, err := svc.ListPastes(user.User.ID, ListOptions{})
	if err != nil {
		t.Fatalf("list pastes after failed create: %v", err)
	}
	if len(pastes) != 0 {
		t.Fatalf("failed quota read must not create paste, got %#v", pastes)
	}
}

func TestDailyMetricWriteFailureDoesNotPartiallyCreatePaste(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	storeErr := errors.New("daily metric write failed")
	svc := newTestServiceWithDailyMetrics(t, &now, failingDailyMetricStore{writeErr: storeErr})
	user := registerTestUser(t, svc, "metric-write@example.com")

	if _, err := svc.CreatePaste(user.User.ID, PasteInput{Text: "blocked", ExpiresInSeconds: 60}); !errors.Is(err, storeErr) {
		t.Fatalf("expected daily metric write error, got %v", err)
	}
	pastes, err := svc.ListPastes(user.User.ID, ListOptions{})
	if err != nil {
		t.Fatalf("list pastes after failed create: %v", err)
	}
	if len(pastes) != 0 {
		t.Fatalf("failed metric write must not create paste, got %#v", pastes)
	}
}

func TestEmailVerificationRequiredBeforePasswordLoginAndWrites(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	start, err := svc.StartRegistrationEmailVerification(context.Background(), "verify@example.com")
	if err != nil {
		t.Fatalf("start registration verification: %v", err)
	}
	result, err := svc.Register(context.Background(), RegisterInput{
		Email:                 "verify@example.com",
		Password:              "password123",
		DisplayName:           "Verify",
		EmailVerificationCode: start["devToken"],
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if !result.User.EmailVerified {
		t.Fatalf("registered account should be verified after email code")
	}
	if result.DevEmailVerificationToken != "" {
		t.Fatalf("register should not issue a post-create email verification token")
	}
	if _, err := svc.Login(context.Background(), "verify@example.com", "password123"); err != nil {
		t.Fatalf("verified password login: %v", err)
	}
	if _, err := svc.CreatePaste(result.User.ID, PasteInput{Text: "allowed", ExpiresInSeconds: 60}); err != nil {
		t.Fatalf("verified write: %v", err)
	}
}

func TestRegistrationSecurityRequiresAllowedDomainEmailCodeAndTurnstile(t *testing.T) {
	now := time.Date(2026, 6, 8, 9, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "security-admin@example.com")
	verifier := &fakeTurnstileVerifier{}
	svc.SetTurnstileVerifier(verifier)

	registrationCfg := RegistrationConfigPatch{
		AllowedDomains:           ptr([]string{"example.com"}),
		RequireEmailVerification: ptr(true),
		RequireTurnstile:         ptr(true),
	}
	if _, err := svc.AdminUpdateRuntimeConfig(admin.ID, RuntimeConfigPatch{Registration: &registrationCfg}); err != nil {
		t.Fatalf("update registration config: %v", err)
	}

	if _, err := svc.StartRegistrationEmailVerification(context.Background(), "blocked@example.org"); !hasAppCode(err, "email_domain_not_allowed") {
		t.Fatalf("expected disallowed email domain, got %v", err)
	}
	missingCodeResult, err := svc.Register(context.Background(), RegisterInput{
		Email:          "secure@example.com",
		Password:       "password123",
		DisplayName:    "Secure",
		TurnstileToken: "turn-missing-code",
	})
	if !hasAppCode(err, "invalid_token") || missingCodeResult.SessionID != "" {
		t.Fatalf("expected missing email code to block registration, got %v", err)
	}

	start, err := svc.StartRegistrationEmailVerification(context.Background(), "secure@example.com")
	if err != nil {
		t.Fatalf("start registration verification: %v", err)
	}
	missingTurnstileResult, err := svc.Register(context.Background(), RegisterInput{
		Email:                 "secure@example.com",
		Password:              "password123",
		DisplayName:           "Secure",
		EmailVerificationCode: start["devToken"],
	})
	if !hasAppCode(err, "turnstile_required") || missingTurnstileResult.SessionID != "" {
		t.Fatalf("expected missing turnstile to block registration, got %v", err)
	}
	start, err = svc.StartRegistrationEmailVerification(context.Background(), "secure@example.com")
	if err != nil {
		t.Fatalf("start registration verification again: %v", err)
	}

	result, err := svc.Register(context.Background(), RegisterInput{
		Email:                 "secure@example.com",
		Password:              "password123",
		DisplayName:           "Secure",
		EmailVerificationCode: start["devToken"],
		TurnstileToken:        "turn-ok",
		RemoteIP:              "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("register with code and turnstile: %v", err)
	}
	if result.User.Email != "secure@example.com" || !result.User.EmailVerified {
		t.Fatalf("expected verified registration, got %#v", result.User)
	}
	if len(verifier.tokens) != 3 || verifier.tokens[0] != "turn-missing-code" || verifier.tokens[1] != "" || verifier.tokens[2] != "turn-ok" {
		t.Fatalf("expected turnstile verifier to be called, got %#v", verifier.tokens)
	}
}

func TestAuthEmailsUseRouteScopedTokenLinks(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	svc.cfg.PublicURL = "https://pastebox.example.com/"
	result := registerTestUser(t, svc, "links@example.com")
	if _, err := svc.StartPasswordReset(context.Background(), result.User.Email); err != nil {
		t.Fatalf("start password reset: %v", err)
	}

	assertQueuedAuthMailLink(t, svc, "Your PasteBox registration code", "Your PasteBox registration code is ")
	assertQueuedAuthMailLink(t, svc, "Reset your PasteBox password", "https://pastebox.example.com/password-reset?token=")
}

func TestPasswordResetStartDoesNotRevealAccountState(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	verified := registerTestUser(t, svc, "reset-verified@example.com")
	unverified := registerTestUser(t, svc, "reset-unverified@example.com")
	svc.usersByID[unverified.User.ID].EmailVerified = false

	beforeMails := len(svc.mails)
	missingResponse, err := svc.StartPasswordReset(context.Background(), "missing@example.com")
	if err != nil {
		t.Fatalf("missing account reset should return generic success: %v", err)
	}
	unverifiedResponse, err := svc.StartPasswordReset(context.Background(), unverified.User.Email)
	if err != nil {
		t.Fatalf("unverified account reset should return generic success: %v", err)
	}
	verifiedResponse, err := svc.StartPasswordReset(context.Background(), verified.User.Email)
	if err != nil {
		t.Fatalf("verified account reset: %v", err)
	}
	for name, response := range map[string]map[string]string{
		"missing":    missingResponse,
		"unverified": unverifiedResponse,
		"verified":   verifiedResponse,
	} {
		if response["message"] != "password reset sent" || response["devToken"] == "" {
			t.Fatalf("expected indistinguishable reset response for %s account, got %#v", name, response)
		}
	}
	if len(svc.mails) != beforeMails+1 {
		t.Fatalf("expected only verified account to queue a reset mail, before=%d after=%d", beforeMails, len(svc.mails))
	}
}

func TestPasswordResetTransactionPublishesCachesAfterCommit(t *testing.T) {
	now := time.Date(2026, 9, 18, 12, 0, 0, 0, time.UTC)
	token := "reset-transaction-token"
	transaction := &passwordResetTransactionStore{}
	svc := newTestServiceWithStorage(t, &now, Stores{BusinessTransactions: transaction})
	user := User{ID: "usr-reset-transaction", Email: "reset-transaction@example.com", Role: "user", EmailVerified: true, PlanID: "free", CreatedAt: now, UpdatedAt: now, PasswordHash: "old-hash"}
	svc.usersByID[user.ID] = &user
	svc.userIDByEmail[user.Email] = user.ID
	svc.passwordResets[tokenHash(token)] = &AuthToken{Hash: tokenHash(token), UserID: user.ID, Email: user.Email, ExpiresAt: now.Add(time.Hour)}
	session := &Session{ID: "sess-reset-transaction", UserID: user.ID, CreatedAt: now, ExpiresAt: now.Add(time.Hour)}
	svc.sessionsByID[session.ID] = session
	transaction.result = PasswordResetTransactionResult{
		User: User{ID: user.ID, Email: user.Email, Role: user.Role, EmailVerified: true, PlanID: "free", CreatedAt: now, UpdatedAt: now, PasswordHash: "new-hash"},
		Mail: Mail{ID: "mail-reset-transaction", To: user.Email, Subject: "Password changed", Body: "changed", CreatedAt: now},
	}

	if err := svc.FinishPasswordReset(context.Background(), token, "new-password"); err != nil {
		t.Fatalf("finish password reset transaction: %v", err)
	}
	if transaction.calls != 1 || transaction.input.TokenHash != tokenHash(token) || transaction.input.PasswordHash == "" {
		t.Fatalf("unexpected password reset transaction input: calls=%d input=%#v", transaction.calls, transaction.input)
	}
	if got := svc.usersByID[user.ID].PasswordHash; got != "new-hash" {
		t.Fatalf("expected committed user cache, got %q", got)
	}
	if session.RevokedAt == nil {
		t.Fatal("expected committed password reset to revoke local sessions")
	}
	if len(svc.mails) != 1 || svc.mails[0].ID != "mail-reset-transaction" {
		t.Fatalf("expected committed password change mail cache, got %#v", svc.mails)
	}
}

func TestLogoutKeepsLocalSessionActiveWhenPersistenceFails(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	session := &Session{ID: "sess_logout_failure", UserID: "usr_logout_failure", CreatedAt: now, ExpiresAt: now.Add(time.Hour)}
	svc.sessionsByID[session.ID] = session
	svc.auth.Sessions = failingSessionStore{err: errors.New("session store unavailable")}

	if err := svc.Logout(context.Background(), session.ID); err == nil {
		t.Fatal("expected logout persistence failure")
	}
	if session.RevokedAt != nil {
		t.Fatalf("failed logout must not publish a local revoke, got %#v", session.RevokedAt)
	}
	if err := svc.LogoutAll(context.Background(), session.UserID); err == nil {
		t.Fatal("expected logout-all persistence failure")
	}
	if session.RevokedAt != nil {
		t.Fatalf("failed logout-all must not publish a local revoke, got %#v", session.RevokedAt)
	}
}

func TestSharePasswordsUseArgon2AndUpgradeLegacyHashes(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	authStores := newMemoryAuthStores()
	contentStores := newMemoryContentStores()
	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	owner := registerTestUser(t, svc, "share-password@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "password", Text: "secret", ExpiresInSeconds: 3600})
	share := createTestShare(t, svc, owner.User.ID, paste.ID, ShareInput{Password: "legacy-password", ExpiresInSeconds: 1800})

	persisted := contentStores.shares[share.ID]
	if !strings.HasPrefix(persisted.PasswordHash, "argon2id$") {
		t.Fatalf("new share password must use Argon2id, got %q", persisted.PasswordHash)
	}
	persisted.PasswordHash = tokenHash("legacy-password")
	contentStores.shares[share.ID] = persisted

	restarted := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	if _, _, err := restarted.AccessShare(share.Token, "legacy-password", ""); err != nil {
		t.Fatalf("legacy share password should remain valid: %v", err)
	}
	upgraded := contentStores.shares[share.ID]
	if !strings.HasPrefix(upgraded.PasswordHash, "argon2id$") {
		t.Fatalf("legacy share hash should upgrade after successful access, got %q", upgraded.PasswordHash)
	}
}

func TestSeedAdminCreatesAndUpdatesBootstrapAdmin(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	stores := newMemoryAuthStores()
	svc := newTestServiceWithAuthStores(t, &now, stores.authStores())

	created, err := svc.SeedAdmin("Admin@Example.COM", "password123")
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	if created.Email != "admin@example.com" || created.Role != "admin" || !created.EmailVerified {
		t.Fatalf("expected verified normalized admin, got %#v", created)
	}
	if _, err := svc.Login(context.Background(), "admin@example.com", "password123"); err != nil {
		t.Fatalf("bootstrap admin should login with initial password: %v", err)
	}
	for i := 0; i < 5; i++ {
		if _, err := svc.Login(context.Background(), "admin@example.com", "wrong-password"); !hasAppCode(err, "invalid_credentials") {
			t.Fatalf("expected failed bootstrap login attempt %d to record invalid credentials, got %v", i+1, err)
		}
	}
	if _, err := svc.Login(context.Background(), "admin@example.com", "password123"); !hasAppCode(err, "login_rate_limited") {
		t.Fatalf("expected bootstrap admin to be rate limited before password reset, got %v", err)
	}

	updated, err := svc.SeedAdmin("admin@example.com", "newpassword123")
	if err != nil {
		t.Fatalf("update admin: %v", err)
	}
	if updated.ID != created.ID || updated.Role != "admin" || !updated.EmailVerified {
		t.Fatalf("expected bootstrap update to preserve admin identity and role, got %#v", updated)
	}
	if _, err := svc.Login(context.Background(), "admin@example.com", "password123"); !hasAppCode(err, "invalid_credentials") {
		t.Fatalf("expected old bootstrap password to be replaced, got %v", err)
	}
	if _, err := svc.Login(context.Background(), "admin@example.com", "newpassword123"); err != nil {
		t.Fatalf("updated bootstrap admin should login with new password: %v", err)
	}

	restarted := newTestServiceWithAuthStores(t, &now, stores.authStores())
	login, err := restarted.Login(context.Background(), "admin@example.com", "newpassword123")
	if err != nil {
		t.Fatalf("updated bootstrap admin should survive restart: %v", err)
	}
	if login.User.ID != created.ID || login.User.Role != "admin" || !login.User.EmailVerified {
		t.Fatalf("unexpected restarted bootstrap admin: %#v", login.User)
	}
}

func TestBootstrapAdminErrorsFailServiceStartup(t *testing.T) {
	cfg := config.FromEnv()
	cfg.BootstrapAdminEmail = "admin@example.com"
	cfg.BootstrapAdminPassword = "short"
	cfg.DevAuthTokens = true

	if _, err := NewWithStorage(context.Background(), cfg, Stores{}); !hasAppCode(err, "weak_password") {
		t.Fatalf("expected bootstrap admin error to fail startup, got %v", err)
	}
}

func TestStoreBackedAuthStateSurvivesServiceRestart(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	stores := newMemoryAuthStores()
	svc := newTestServiceWithAuthStores(t, &now, stores.authStores())
	admin := seedAdminTestUser(t, svc, "durable-admin@example.com")

	start, err := svc.StartRegistrationEmailVerification(context.Background(), "durable@example.com")
	if err != nil {
		t.Fatalf("start registration verification: %v", err)
	}
	code := start["devToken"]
	if code == "" {
		t.Fatalf("expected persisted registration dev token")
	}
	restartedBeforeRegister := newTestServiceWithAuthStores(t, &now, stores.authStores())
	registered, err := restartedBeforeRegister.Register(context.Background(), RegisterInput{
		Email:                 "durable@example.com",
		Password:              "password123",
		DisplayName:           "Durable",
		EmailVerificationCode: code,
	})
	if err != nil {
		t.Fatalf("register after restart: %v", err)
	}
	if !registered.User.EmailVerified || registered.SessionID == "" {
		t.Fatalf("expected verified registered user with session, got %#v", registered)
	}

	restarted := newTestServiceWithAuthStores(t, &now, stores.authStores())
	sessionUser, err := restarted.UserForSession(registered.SessionID)
	if err != nil {
		t.Fatalf("session should survive a fresh service instance: %v", err)
	}
	if sessionUser.ID != registered.User.ID || sessionUser.Email != "durable@example.com" {
		t.Fatalf("unexpected session user after restart: %#v", sessionUser)
	}
	users, err := restarted.AdminUsers(admin.ID)
	if err != nil {
		t.Fatalf("admin users should list persisted auth users after restart: %v", err)
	}
	if !hasUserEmail(users, "durable-admin@example.com") || !hasUserEmail(users, "durable@example.com") {
		t.Fatalf("expected admin listing to include persisted users after restart, got %#v", users)
	}
	dashboard, err := restarted.AdminDashboard(admin.ID)
	if err != nil {
		t.Fatalf("admin dashboard should count persisted users after restart: %v", err)
	}
	if dashboard["users"] != 2 {
		t.Fatalf("expected persisted user count after restart, got %#v", dashboard["users"])
	}

	restartedAgain := newTestServiceWithAuthStores(t, &now, stores.authStores())
	loggedIn, err := restartedAgain.Login(context.Background(), "durable@example.com", "password123")
	if err != nil {
		t.Fatalf("verified user should be loginable after another restart: %v", err)
	}
	if loggedIn.User.ID != registered.User.ID || loggedIn.SessionID == "" {
		t.Fatalf("unexpected login after restart: %#v", loggedIn)
	}

	if err := restartedAgain.Logout(context.Background(), loggedIn.SessionID); err != nil {
		t.Fatalf("logout persisted session: %v", err)
	}
	afterLogout := newTestServiceWithAuthStores(t, &now, stores.authStores())
	if _, err := afterLogout.UserForSession(loggedIn.SessionID); !hasAppCode(err, "unauthenticated") {
		t.Fatalf("logout should revoke persisted session, got %v", err)
	}
}

func TestStoreBackedCatalogAndAuditLogsSurviveServiceRestart(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	stores := newMemoryAuthStores()
	catalogStore := memoryCatalogStore{catalog: plans.Catalog{
		Plans: []plans.Plan{{
			ID:                       "free",
			Name:                     "Free From Store",
			ActivePasteLimit:         3,
			ActiveStorageBytes:       1024,
			SingleTextBytes:          128,
			SingleFileBytes:          256,
			SinglePasteBytes:         512,
			AttachmentsPerPasteLimit: 2,
			MaxRetentionSeconds:      3600,
			DailyUploadBytes:         1024,
			DailyShareDownloadBytes:  2048,
		}},
		Prices: []plans.Price{},
	}}
	auditStore := newMemoryAuditLogStore()

	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         stores.authStores(),
		Catalog:      catalogStore,
		AuditLogs:    auditStore,
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	admin := seedAdminTestUser(t, svc, "admin-catalog-audit@example.com")
	owner := registerTestUser(t, svc, "owner-catalog-audit@example.com")

	catalog := svc.PlanCatalog()
	if len(catalog.Plans) != 1 || catalog.Plans[0].Name != "Free From Store" {
		t.Fatalf("expected service catalog to come from store, got %#v", catalog)
	}
	if _, err := svc.AdminFreezeUser(admin.ID, owner.User.ID, true); err != nil {
		t.Fatalf("admin freeze user: %v", err)
	}

	restarted := newTestServiceWithStorage(t, &now, Stores{
		Auth:         stores.authStores(),
		Catalog:      catalogStore,
		AuditLogs:    auditStore,
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	logs, err := restarted.AdminAuditLogs(admin.ID)
	if err != nil {
		t.Fatalf("read persisted audit logs: %v", err)
	}
	assertAuditAction(t, logs, "admin.user_freeze")
}

func TestStoreBackedContentMetadataSurvivesServiceRestart(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	authStores := newMemoryAuthStores()
	contentStores := newMemoryContentStores()

	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	admin := seedAdminTestUser(t, svc, "content-durable-admin@example.com")
	owner := registerTestUser(t, svc, "content-durable@example.com")
	if _, err := svc.AdminSetUserPlan(admin.ID, owner.User.ID, "plus", nil, "test plus tag persistence", ""); err != nil {
		t.Fatalf("set plus plan for tagged persistence test: %v", err)
	}
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{
		Title:            "durable paste",
		Text:             "metadata survives",
		Tags:             []string{"durable"},
		ExpiresInSeconds: 3600,
	})
	attachment := addTestAttachment(t, svc, owner.User.ID, paste.ID, "metadata.txt", []byte("metadata only"))
	share := createTestShare(t, svc, owner.User.ID, paste.ID, ShareInput{
		Password:         "pw",
		ExpiresInSeconds: 1800,
	})
	if _, _, err := svc.AccessShare(share.Token, "wrong", ""); !hasAppCode(err, "invalid_share_password") {
		t.Fatalf("expected invalid share password before restart, got %v", err)
	}

	restarted := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	pastes, err := restarted.ListPastes(owner.User.ID, ListOptions{Query: "metadata"})
	if err != nil {
		t.Fatalf("list store-backed pastes after restart: %v", err)
	}
	if len(pastes) != 1 || pastes[0].ID != paste.ID || len(pastes[0].Attachments) != 1 || pastes[0].Attachments[0].ID != attachment.ID {
		t.Fatalf("expected restarted service to load paste and attachment metadata, got %#v", pastes)
	}
	shares, err := restarted.ListShares(owner.User.ID)
	if err != nil {
		t.Fatalf("list store-backed shares after restart: %v", err)
	}
	if len(shares) != 1 || shares[0].ID != share.ID {
		t.Fatalf("expected restarted service to load share metadata, got %#v", shares)
	}
	persistedShare, err := contentStores.ShareByID(context.Background(), share.ID)
	if err != nil {
		t.Fatalf("read persisted share metadata: %v", err)
	}
	if persistedShare.LastAccessFailure == nil {
		t.Fatalf("expected invalid access metadata to persist, got %#v", persistedShare)
	}

	revokedAt := now.Add(time.Minute)
	now = revokedAt
	if err := restarted.RevokeShare(owner.User.ID, share.ID); err != nil {
		t.Fatalf("revoke store-backed share after restart: %v", err)
	}
	restartedAgain := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	shares, err = restartedAgain.ListShares(owner.User.ID)
	if err != nil {
		t.Fatalf("list shares after revoke restart: %v", err)
	}
	if len(shares) != 1 || shares[0].RevokedAt == nil {
		t.Fatalf("expected share revocation to persist, got %#v", shares)
	}
}

func TestObjectStoreBackedAttachmentsSurviveServiceRestartAndCleanup(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	authStores := newMemoryAuthStores()
	contentStores := newMemoryContentStores()
	objectStore := newMemoryObjectStore()

	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Objects:      objectStore,
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	owner := registerTestUser(t, svc, "object-durable@example.com")
	firstPaste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "first", Text: "one", ExpiresInSeconds: 3600})
	secondPaste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "second", Text: "two", ExpiresInSeconds: 3600})
	content := []byte("durable object bytes")
	firstAttachment := addTestAttachment(t, svc, owner.User.ID, firstPaste.ID, "first.txt", content)
	secondAttachment := addTestAttachment(t, svc, owner.User.ID, secondPaste.ID, "second.txt", content)
	firstStored := svc.attachmentsByID[firstAttachment.ID]
	secondStored := svc.attachmentsByID[secondAttachment.ID]
	if firstStored.ObjectKey != secondStored.ObjectKey {
		t.Fatalf("expected duplicate content to share object key, got %q and %q", firstStored.ObjectKey, secondStored.ObjectKey)
	}
	if ref := contentStores.objectRefs[firstStored.ObjectKey]; ref.RefCount != 2 || ref.Size != int64(len(content)) || ref.SHA256 != firstStored.SHA256 {
		t.Fatalf("expected object ref metadata to persist after duplicate upload, got %#v", ref)
	}
	if len(svc.objects) != 0 {
		t.Fatalf("injected object store should keep bytes out of service memory, got %d fallback objects", len(svc.objects))
	}

	restarted := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Objects:      objectStore,
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	if refs := restarted.objectRefs[firstStored.ObjectKey]; refs != 2 {
		t.Fatalf("expected object references to rebuild from metadata after restart, got %d", refs)
	}
	if _, downloaded, err := restarted.DownloadAttachment(owner.User.ID, firstAttachment.ID); err != nil || string(downloaded) != string(content) {
		t.Fatalf("expected object-store attachment download after restart, got content=%q err=%v", string(downloaded), err)
	}

	if err := restarted.DeletePaste(owner.User.ID, firstPaste.ID); err != nil {
		t.Fatalf("delete first paste after restart: %v", err)
	}
	if _, err := restarted.RunCleanup(""); err != nil {
		t.Fatalf("cleanup first paste after restart: %v", err)
	}
	if refs := restarted.objectRefs[firstStored.ObjectKey]; refs != 1 {
		t.Fatalf("expected one object reference after first cleanup, got %d", refs)
	}
	if ref := contentStores.objectRefs[firstStored.ObjectKey]; ref.RefCount != 1 {
		t.Fatalf("expected persisted object reference count to decrement after first cleanup, got %#v", ref)
	}
	if !objectStore.has(firstStored.ObjectKey) {
		t.Fatalf("expected shared object to remain while second attachment references it")
	}

	if err := restarted.DeletePaste(owner.User.ID, secondPaste.ID); err != nil {
		t.Fatalf("delete second paste after restart: %v", err)
	}
	if _, err := restarted.RunCleanup(""); err != nil {
		t.Fatalf("cleanup second paste after restart: %v", err)
	}
	if objectStore.has(firstStored.ObjectKey) {
		t.Fatalf("expected object store content to be deleted after last reference cleanup")
	}
	if _, ok := contentStores.objectRefs[firstStored.ObjectKey]; ok {
		t.Fatalf("expected persisted object reference to be deleted after last cleanup, got %#v", contentStores.objectRefs)
	}
}

func TestObjectStoreWriteFailureDoesNotCreateAttachmentMetadata(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	objectErr := errors.New("object write failed")
	authStores := newMemoryAuthStores()
	contentStores := newMemoryContentStores()
	objectStore := newMemoryObjectStore()
	objectStore.putErr = objectErr

	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Objects:      objectStore,
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	owner := registerTestUser(t, svc, "object-failure@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "failure", Text: "base", ExpiresInSeconds: 3600})

	if _, err := svc.AddAttachment(owner.User.ID, paste.ID, "broken.txt", "text/plain", []byte("broken")); !errors.Is(err, objectErr) {
		t.Fatalf("expected object write error, got %v", err)
	}
	attachments, err := contentStores.ListAttachmentsByPaste(context.Background(), paste.ID)
	if err != nil {
		t.Fatalf("list attachments after object failure: %v", err)
	}
	if len(attachments) != 0 {
		t.Fatalf("failed object write must not persist attachment metadata, got %#v", attachments)
	}
	if quota, err := svc.Quota(owner.User.ID); err != nil || quota.DailyUploadBytes != int64(len("base")) {
		t.Fatalf("failed object write must not consume attachment daily quota, quota=%#v err=%v", quota, err)
	}
}

func TestPreparedAttachmentUploadDoesNotHoldServiceLockDuringObjectWrite(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	objectStore := newBlockingStreamingObjectStore()
	svc := newTestServiceWithStorage(t, &now, Stores{
		Objects:      objectStore,
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	owner := registerTestUser(t, svc, "nonblocking-upload@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "upload", Text: "base", ExpiresInSeconds: 3600})
	upload, err := PrepareAttachmentUpload("slow.txt", "text/plain", strings.NewReader("slow object"))
	if err != nil {
		t.Fatalf("prepare attachment upload: %v", err)
	}
	defer upload.Close()
	defer objectStore.unblock()

	uploadErr := make(chan error, 1)
	go func() {
		_, err := svc.AddPreparedAttachmentWithContext(context.Background(), owner.User.ID, paste.ID, upload)
		uploadErr <- err
	}()

	select {
	case <-objectStore.started:
	case <-time.After(time.Second):
		t.Fatal("object store write did not start")
	}

	quotaErr := make(chan error, 1)
	go func() {
		_, err := svc.Quota(owner.User.ID)
		quotaErr <- err
	}()
	select {
	case err := <-quotaErr:
		if err != nil {
			t.Fatalf("quota while object write is blocked: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("service lock was held while object store write was blocked")
	}

	objectStore.unblock()
	select {
	case err := <-uploadErr:
		if err != nil {
			t.Fatalf("finish blocked upload: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("blocked upload did not finish")
	}
}

func TestLoginDoesNotHoldServiceLockDuringMailQueue(t *testing.T) {
	now := time.Date(2026, 9, 19, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	user := registerTestUser(t, svc, "nonblocking-login-mail@example.com")
	mailStore := newBlockingMailStore()
	svc.ops.Mails = mailStore
	defer mailStore.unblock()

	loginErr := make(chan error, 1)
	go func() {
		_, err := svc.Login(context.Background(), user.User.Email, "password123")
		loginErr <- err
	}()

	select {
	case <-mailStore.started:
	case <-time.After(time.Second):
		t.Fatal("login mail queue did not start")
	}

	quotaErr := make(chan error, 1)
	go func() {
		_, err := svc.Quota(user.User.ID)
		quotaErr <- err
	}()
	select {
	case err := <-quotaErr:
		if err != nil {
			t.Fatalf("quota while login mail is blocked: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("service lock was held while login mail queue was blocked")
	}

	mailStore.unblock()
	select {
	case err := <-loginErr:
		if err != nil {
			t.Fatalf("login after mail queue unblocked: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("login did not finish after mail queue unblocked")
	}
}

func TestOAuthRegistrationDoesNotHoldServiceLockDuringMailQueue(t *testing.T) {
	now := time.Date(2026, 9, 19, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	mailStore := newBlockingMailStore()
	svc.ops.Mails = mailStore
	defer mailStore.unblock()

	oauthErr := make(chan error, 1)
	go func() {
		_, err := svc.GoogleOAuth(context.Background(), "nonblocking-oauth@example.com", "OAuth User", "oauth-subject-blocked", "en")
		oauthErr <- err
	}()

	select {
	case <-mailStore.started:
	case <-time.After(time.Second):
		t.Fatal("oauth welcome mail queue did not start")
	}

	quotaErr := make(chan error, 1)
	go func() {
		_, err := svc.Quota("missing-user")
		quotaErr <- err
	}()
	select {
	case <-quotaErr:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("service lock was held while oauth welcome mail queue was blocked")
	}

	mailStore.unblock()
	select {
	case err := <-oauthErr:
		if err != nil {
			t.Fatalf("oauth login after mail queue unblocked: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("oauth login did not finish after mail queue unblocked")
	}
}

func TestAuthRegistrationTransactionFailureDoesNotPublishCaches(t *testing.T) {
	now := time.Date(2026, 9, 20, 12, 0, 0, 0, time.UTC)
	transactions := &authRegistrationTransactionStore{registerErr: errors.New("auth registration transaction failed")}
	svc := newTestServiceWithStorage(t, &now, Stores{BusinessTransactions: transactions})
	svc.mu.Lock()
	svc.runtimeConfig.Registration.RequireEmailVerification = false
	svc.mu.Unlock()

	if _, err := svc.Register(context.Background(), RegisterInput{Email: "transaction-register@example.com", Password: "password123"}); err == nil {
		t.Fatal("expected registration transaction failure")
	}
	if transactions.registerCalls != 1 {
		t.Fatalf("expected one registration transaction call, got %d", transactions.registerCalls)
	}
	svc.mu.Lock()
	_, userCached := svc.userIDByEmail["transaction-register@example.com"]
	mailCached := len(svc.mails)
	svc.mu.Unlock()
	if userCached || mailCached != 0 {
		t.Fatalf("transaction failure published cache state: userCached=%v mails=%d", userCached, mailCached)
	}

	transactions.oauthErr = errors.New("oauth registration transaction failed")
	if _, err := svc.GoogleOAuth(context.Background(), "transaction-oauth@example.com", "OAuth", "transaction-oauth-subject", "en"); err == nil {
		t.Fatal("expected oauth registration transaction failure")
	}
	svc.mu.Lock()
	_, userCached = svc.userIDByEmail["transaction-oauth@example.com"]
	_, identityCached := svc.oauthIdentities[oauthIdentityKey("google", "transaction-oauth-subject")]
	svc.mu.Unlock()
	if userCached || identityCached {
		t.Fatalf("oauth transaction failure published cache state: userCached=%v identityCached=%v", userCached, identityCached)
	}
}

func TestOAuthRegistrationTransactionMapsIdentityConflict(t *testing.T) {
	now := time.Date(2026, 9, 20, 12, 0, 0, 0, time.UTC)
	transactions := &authRegistrationTransactionStore{oauthErr: ErrOAuthIdentityConflict}
	svc := newTestServiceWithStorage(t, &now, Stores{BusinessTransactions: transactions})
	svc.mu.Lock()
	svc.runtimeConfig.Registration.RequireEmailVerification = false
	svc.mu.Unlock()

	_, err := svc.GoogleOAuth(context.Background(), "oauth-conflict@example.com", "OAuth", "oauth-conflict-subject", "en")
	if !hasAppCode(err, "oauth_identity_conflict") {
		t.Fatalf("expected oauth identity conflict, got %v", err)
	}
}

func TestAuthRegistrationTransactionsPublishCachesAfterCommit(t *testing.T) {
	now := time.Date(2026, 9, 20, 12, 0, 0, 0, time.UTC)
	transactions := &authRegistrationTransactionStore{}
	svc := newTestServiceWithStorage(t, &now, Stores{BusinessTransactions: transactions})
	svc.mu.Lock()
	svc.runtimeConfig.Registration.RequireEmailVerification = false
	svc.mu.Unlock()

	registered, err := svc.Register(context.Background(), RegisterInput{Email: "transaction-success@example.com", Password: "password123"})
	if err != nil {
		t.Fatalf("register through transaction: %v", err)
	}
	if transactions.registerCalls != 1 || registered.SessionID == "" {
		t.Fatalf("unexpected registered result: calls=%d result=%#v", transactions.registerCalls, registered)
	}
	if _, err := svc.UserForSession(registered.SessionID); err != nil {
		t.Fatalf("committed registration should publish session/user cache: %v", err)
	}

	oauth, err := svc.GoogleOAuth(context.Background(), "transaction-success-oauth@example.com", "OAuth", "transaction-success-subject", "en")
	if err != nil {
		t.Fatalf("oauth through transaction: %v", err)
	}
	if transactions.oauthCalls != 1 || oauth.SessionID == "" || len(oauth.User.OAuthProviders) != 1 || oauth.User.OAuthProviders[0] != "google" {
		t.Fatalf("unexpected oauth result: calls=%d result=%#v", transactions.oauthCalls, oauth)
	}
}

func TestEmailVerificationProfileAndPasteLifecycle(t *testing.T) {
	now := time.Date(2026, 9, 20, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	user := registerTestUser(t, svc, "lifecycle@example.com")
	svc.mu.Lock()
	svc.usersByID[user.User.ID].EmailVerified = false
	svc.mu.Unlock()

	start, err := svc.StartEmailVerification(user.User.ID)
	if err != nil {
		t.Fatalf("start email verification: %v", err)
	}
	if start["devToken"] == "" {
		t.Fatalf("expected development verification token, got %#v", start)
	}
	verified, err := svc.FinishEmailVerification(start["devToken"])
	if err != nil {
		t.Fatalf("finish email verification: %v", err)
	}
	if !verified.EmailVerified {
		t.Fatalf("expected verified user, got %#v", verified)
	}
	if already, err := svc.StartEmailVerification(user.User.ID); err != nil || already["message"] != "email already verified" {
		t.Fatalf("expected already verified response, result=%#v err=%v", already, err)
	}

	updated, err := svc.UpdateProfile(user.User.ID, "Lifecycle User", "zh-CN")
	if err != nil {
		t.Fatalf("update profile: %v", err)
	}
	if updated.DisplayName != "Lifecycle User" || updated.Language != "zh-CN" {
		t.Fatalf("unexpected profile update: %#v", updated)
	}
	paste := createTestPaste(t, svc, user.User.ID, PasteInput{Title: "lifecycle", Text: "body", ExpiresInSeconds: 60})
	if _, err := svc.ExtendPaste(user.User.ID, paste.ID, 3600); err != nil {
		t.Fatalf("extend paste: %v", err)
	}
	if _, err := svc.ExtendPaste(user.User.ID, paste.ID, 30); !hasAppCode(err, "invalid_expiration") {
		t.Fatalf("expected shrinking expiration to fail, got %v", err)
	}
	prices := svc.Prices()
	if len(prices.Plans) == 0 {
		t.Fatalf("expected plan catalog in prices response")
	}
}

func TestAdminListSurfacesAndOperationalMetrics(t *testing.T) {
	now := time.Date(2026, 9, 20, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "list-admin@example.com")
	owner := registerTestUser(t, svc, "list-owner@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "admin-list", Text: "content", ExpiresInSeconds: 3600})
	attachment := addTestAttachment(t, svc, owner.User.ID, paste.ID, "list.txt", []byte("attachment"))
	share := createTestShare(t, svc, owner.User.ID, paste.ID, ShareInput{ExpiresInSeconds: 3600})

	users, err := svc.AdminUsersWithContext(context.Background(), admin.ID, ListOptions{Limit: 1})
	if err != nil || len(users) != 1 {
		t.Fatalf("admin users page: users=%#v err=%v", users, err)
	}
	pastes, err := svc.AdminPastesWithContext(context.Background(), admin.ID, ListOptions{Limit: 1})
	if err != nil || len(pastes) != 1 || pastes[0].ID != paste.ID {
		t.Fatalf("admin pastes page: pastes=%#v err=%v", pastes, err)
	}
	attachments, err := svc.AdminAttachmentsWithContext(context.Background(), admin.ID, ListOptions{Query: "list.txt"})
	if err != nil || len(attachments) != 1 || attachments[0].ID != attachment.ID {
		t.Fatalf("admin attachments: attachments=%#v err=%v", attachments, err)
	}
	shares, err := svc.AdminSharesWithContext(context.Background(), admin.ID, ListOptions{Limit: 1})
	if err != nil || len(shares) != 1 || shares[0].ID != share.ID {
		t.Fatalf("admin shares: shares=%#v err=%v", shares, err)
	}
	orders, err := svc.AdminOrders(admin.ID)
	if err != nil || len(orders) != 0 {
		t.Fatalf("admin orders: orders=%#v err=%v", orders, err)
	}
	metrics, err := svc.OperationalMetrics()
	if err != nil || metrics.UserCount < 2 || metrics.ActivePastes < 1 {
		t.Fatalf("operational metrics: metrics=%#v err=%v", metrics, err)
	}
	if _, err := svc.AdminUsers(owner.User.ID); !hasAppCode(err, "admin_required") {
		t.Fatalf("expected non-admin list rejection, got %v", err)
	}
}

func TestAttachmentOpenWrappersAndUtilityBoundaries(t *testing.T) {
	now := time.Date(2026, 9, 20, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	owner := registerTestUser(t, svc, "attachment-wrapper@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "wrapper", Text: "body", ExpiresInSeconds: 3600})
	attachment := addTestAttachment(t, svc, owner.User.ID, paste.ID, "wrapper.txt", []byte("payload"))
	if err := svc.RunAttachmentScan(staticScanner{result: ScanResult{Status: "clean"}}, attachment.ID); err != nil {
		t.Fatalf("mark attachment clean: %v", err)
	}
	opened, err := svc.OpenAttachment(owner.User.ID, attachment.ID)
	if err != nil {
		t.Fatalf("open attachment wrapper: %v", err)
	}
	content, err := io.ReadAll(opened.Body)
	_ = opened.Body.Close()
	if err != nil || string(content) != "payload" {
		t.Fatalf("read opened attachment: content=%q err=%v", content, err)
	}
	view, content, err := svc.DownloadAttachment(owner.User.ID, attachment.ID)
	if err != nil || string(content) != "payload" || view.ID != attachment.ID {
		t.Fatalf("download attachment wrapper: view=%#v content=%q err=%v", view, content, err)
	}
	share := createTestShare(t, svc, owner.User.ID, paste.ID, ShareInput{Password: "share-password", ExpiresInSeconds: 3600})
	shared, err := svc.OpenSharedAttachment(share.Token, "share-password", attachment.ID, "")
	if err != nil {
		t.Fatalf("open shared attachment wrapper: %v", err)
	}
	sharedContent, readErr := io.ReadAll(shared.Body)
	_ = shared.Body.Close()
	if readErr != nil || string(sharedContent) != "payload" {
		t.Fatalf("read shared attachment: content=%q err=%v", sharedContent, readErr)
	}
	grant, err := svc.OpenSharedAttachmentWithAccessGrant(share.Token, attachment.ID, "")
	if err != nil {
		t.Fatalf("open shared attachment with access grant: %v", err)
	}
	if grant.Body == nil {
		t.Fatal("expected access-granted attachment body")
	}
	_ = grant.Body.Close()
	for _, value := range []string{"", "file.exe", "file.html"} {
		_ = classifyAttachmentRisk(value, "")
	}
	if got := sanitizeFileName("/tmp/../safe.txt"); got != "safe.txt" {
		t.Fatalf("sanitize filename: %q", got)
	}
	if _, err := ReadAllLimited(bytes.NewBufferString("12345"), 4); !hasAppCode(err, "file_too_large") {
		t.Fatalf("expected limited reader rejection, got %v", err)
	}
}

func TestLoginDoesNotHoldServiceLockDuringSessionPersistence(t *testing.T) {
	now := time.Date(2026, 9, 19, 12, 0, 0, 0, time.UTC)
	stores := newMemoryAuthStores()
	svc := newTestServiceWithAuthStores(t, &now, stores.authStores())
	user := registerTestUser(t, svc, "nonblocking-login-session@example.com")
	store := newBlockingSessionStore()
	stores.sessions = store.sessions
	svc.auth.Sessions = store
	defer store.unblock()

	loginErr := make(chan error, 1)
	go func() {
		_, err := svc.Login(context.Background(), user.User.Email, "password123")
		loginErr <- err
	}()

	select {
	case <-store.started:
	case <-time.After(time.Second):
		t.Fatal("session persistence did not start")
	}

	quotaErr := make(chan error, 1)
	go func() {
		_, err := svc.Quota(user.User.ID)
		quotaErr <- err
	}()
	select {
	case err := <-quotaErr:
		if err != nil {
			t.Fatalf("quota while session persistence is blocked: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("service lock was held while session persistence was blocked")
	}

	store.unblock()
	select {
	case err := <-loginErr:
		if err != nil {
			t.Fatalf("login after session persistence unblocked: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("login did not finish after session persistence unblocked")
	}
}

func TestAttachmentDownloadDoesNotHoldServiceLockDuringObjectRead(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	objectStore := newMemoryObjectStore()
	svc := newTestServiceWithStorage(t, &now, Stores{Objects: objectStore, DailyMetrics: newMemoryDailyMetricStore()})
	owner := registerTestUser(t, svc, "nonblocking-download@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "download", Text: "base", ExpiresInSeconds: 3600})
	attachment := addTestAttachment(t, svc, owner.User.ID, paste.ID, "slow.txt", []byte("slow object"))

	blockingStore := newBlockingReadObjectStore([]byte("slow object"))
	svc.objectStore = blockingStore
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	downloadErr := make(chan error, 1)
	go func() {
		_, err := svc.OpenAttachmentWithContext(ctx, owner.User.ID, attachment.ID)
		downloadErr <- err
	}()
	select {
	case <-blockingStore.started:
	case <-time.After(time.Second):
		t.Fatal("object store read did not start")
	}

	quotaErr := make(chan error, 1)
	go func() {
		_, err := svc.Quota(owner.User.ID)
		quotaErr <- err
	}()
	select {
	case err := <-quotaErr:
		if err != nil {
			t.Fatalf("quota while object read is blocked: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("service lock was held while object store read was blocked")
	}

	cancel()
	select {
	case err := <-downloadErr:
		if !hasAppStatus(err, http.StatusGone) {
			t.Fatalf("expected canceled object read to return 410, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("canceled object read did not return")
	}
}

func TestObjectRefWriteFailureRollsBackStoredObjectAndAttachmentMetadata(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	objectRefErr := errors.New("object ref unavailable")
	authStores := newMemoryAuthStores()
	contentStores := newMemoryContentStores()
	objectStore := newMemoryObjectStore()

	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Objects:      objectStore,
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	owner := registerTestUser(t, svc, "object-ref-failure@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "object ref", Text: "base", ExpiresInSeconds: 3600})
	contentStores.objectRefErr = objectRefErr

	if _, err := svc.AddAttachment(owner.User.ID, paste.ID, "ref.txt", "text/plain", []byte("ref")); !errors.Is(err, objectRefErr) {
		t.Fatalf("expected object ref write error, got %v", err)
	}
	attachments, err := contentStores.ListAttachmentsByPaste(context.Background(), paste.ID)
	if err != nil {
		t.Fatalf("list attachments after object ref failure: %v", err)
	}
	if len(attachments) != 0 {
		t.Fatalf("object ref failure must roll back attachment row, got %#v", attachments)
	}
	if len(objectStore.objects) != 0 || len(svc.objectRefs) != 0 || len(contentStores.objectRefs) != 0 {
		t.Fatalf("object ref failure must roll back object state, objects=%#v refs=%#v persisted=%#v", objectStore.objects, svc.objectRefs, contentStores.objectRefs)
	}
}

func TestAttachmentMetadataFailureRollsBackStoredObject(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	updateErr := errors.New("paste metadata unavailable")
	authStores := newMemoryAuthStores()
	contentStores := newMemoryContentStores()
	objectStore := newMemoryObjectStore()
	dailyMetrics := newMemoryDailyMetricStore()

	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Objects:      objectStore,
		DailyMetrics: dailyMetrics,
	})
	owner := registerTestUser(t, svc, "object-rollback@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "rollback", Text: "base", ExpiresInSeconds: 3600})
	contentStores.updatePasteErr = updateErr

	if _, err := svc.AddAttachment(owner.User.ID, paste.ID, "rollback.txt", "text/plain", []byte("rollback")); !errors.Is(err, updateErr) {
		t.Fatalf("expected paste update error, got %v", err)
	}
	attachments, err := contentStores.ListAttachmentsByPaste(context.Background(), paste.ID)
	if err != nil {
		t.Fatalf("list attachments after rollback: %v", err)
	}
	if len(attachments) != 0 {
		t.Fatalf("metadata failure must roll back attachment row, got %#v", attachments)
	}
	if len(objectStore.objects) != 0 || len(svc.objectRefs) != 0 {
		t.Fatalf("metadata failure must roll back object storage, objects=%#v refs=%#v", objectStore.objects, svc.objectRefs)
	}
	if got, err := dailyMetrics.DailyMetric(context.Background(), owner.User.ID, "upload", now); err != nil || got != int64(len("base")) {
		t.Fatalf("metadata failure must not consume attachment daily quota, got %d err=%v", got, err)
	}
}

func TestAttachmentQuotaWriteFailureRollsBackMetadataObjectAndQueue(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	quotaErr := errors.New("daily metric unavailable")
	authStores := newMemoryAuthStores()
	contentStores := newMemoryContentStores()
	operationalStores := newMemoryOperationalStores()
	objectStore := newMemoryObjectStore()
	dailyMetrics := &failingAfterFirstMetricStore{delegate: newMemoryDailyMetricStore(), writeErr: quotaErr}

	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Operational:  operationalStores.operationalStores(),
		Objects:      objectStore,
		DailyMetrics: dailyMetrics,
	})
	owner := registerTestUser(t, svc, "quota-rollback@example.com")
	admin := seedAdminTestUser(t, svc, "quota-rollback-admin@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "rollback", Text: "base", ExpiresInSeconds: 3600})

	if _, err := svc.AddAttachment(owner.User.ID, paste.ID, "blocked.exe", "application/octet-stream", []byte("rollback")); !errors.Is(err, quotaErr) {
		t.Fatalf("expected daily metric error, got %v", err)
	}
	attachments, err := contentStores.ListAttachmentsByPaste(context.Background(), paste.ID)
	if err != nil {
		t.Fatalf("list attachments after rollback: %v", err)
	}
	if len(attachments) != 0 {
		t.Fatalf("quota failure must roll back attachment row, got %#v", attachments)
	}
	if len(objectStore.objects) != 0 || len(svc.objectRefs) != 0 {
		t.Fatalf("quota failure must roll back object storage, objects=%#v refs=%#v", objectStore.objects, svc.objectRefs)
	}
	queues, err := svc.AdminQueues(admin.ID)
	if err != nil {
		t.Fatalf("admin queues after rollback: %v", err)
	}
	scanFailures, ok := queues["scanFailures"].([]*QueueItem)
	if !ok || len(scanFailures) != 0 {
		t.Fatalf("quota failure must roll back scan failure queue, got %#v", queues["scanFailures"])
	}
	scanJobs, ok := queues["scanJobs"].([]*QueueItem)
	if !ok || len(scanJobs) != 0 {
		t.Fatalf("quota failure must roll back scan job queue, got %#v", queues["scanJobs"])
	}
	if got, err := dailyMetrics.delegate.DailyMetric(context.Background(), owner.User.ID, "upload", now); err != nil || got != int64(len("base")) {
		t.Fatalf("quota failure must not consume attachment daily quota, got %d err=%v", got, err)
	}
}

func TestCleanupAttachmentUpdateFailurePreservesSharedObjectRef(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	updateErr := errors.New("attachment metadata unavailable")
	authStores := newMemoryAuthStores()
	contentStores := newMemoryContentStores()
	objectStore := newMemoryObjectStore()

	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Objects:      objectStore,
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	owner := registerTestUser(t, svc, "cleanup-ref-failure@example.com")
	firstPaste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "first", Text: "one", ExpiresInSeconds: 3600})
	secondPaste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "second", Text: "two", ExpiresInSeconds: 3600})
	content := []byte("shared cleanup bytes")
	firstAttachment := addTestAttachment(t, svc, owner.User.ID, firstPaste.ID, "first.txt", content)
	secondAttachment := addTestAttachment(t, svc, owner.User.ID, secondPaste.ID, "second.txt", content)
	objectKey := svc.attachmentsByID[firstAttachment.ID].ObjectKey

	if err := svc.DeletePaste(owner.User.ID, firstPaste.ID); err != nil {
		t.Fatalf("delete first paste: %v", err)
	}
	contentStores.updateAttachmentErr = updateErr
	if _, err := svc.RunCleanup(""); !errors.Is(err, updateErr) {
		t.Fatalf("expected cleanup attachment update error, got %v", err)
	}
	if refs := svc.objectRefs[objectKey]; refs != 2 {
		t.Fatalf("expected in-memory object ref count to be restored after cleanup failure, got %d", refs)
	}
	if ref := contentStores.objectRefs[objectKey]; ref.RefCount != 2 {
		t.Fatalf("expected persisted object ref count to be restored after cleanup failure, got %#v", ref)
	}
	if !objectStore.has(objectKey) {
		t.Fatalf("expected shared object to remain after cleanup metadata failure")
	}
	contentStores.updateAttachmentErr = nil
	if _, downloaded, err := svc.DownloadAttachment(owner.User.ID, secondAttachment.ID); err != nil || string(downloaded) != string(content) {
		t.Fatalf("expected second attachment to remain downloadable, got content=%q err=%v", string(downloaded), err)
	}
}

func TestCleanupObjectDeleteFailureRestoresObjectRef(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	deleteErr := errors.New("object delete unavailable")
	authStores := newMemoryAuthStores()
	contentStores := newMemoryContentStores()
	objectStore := newMemoryObjectStore()

	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Objects:      objectStore,
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	owner := registerTestUser(t, svc, "cleanup-delete-failure@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "cleanup", Text: "one", ExpiresInSeconds: 3600})
	attachment := addTestAttachment(t, svc, owner.User.ID, paste.ID, "cleanup.txt", []byte("cleanup bytes"))
	objectKey := svc.attachmentsByID[attachment.ID].ObjectKey

	if err := svc.DeletePaste(owner.User.ID, paste.ID); err != nil {
		t.Fatalf("delete paste: %v", err)
	}
	objectStore.delErr = deleteErr
	if _, err := svc.RunCleanup(""); !errors.Is(err, deleteErr) {
		t.Fatalf("expected object delete error, got %v", err)
	}
	if refs := svc.objectRefs[objectKey]; refs != 1 {
		t.Fatalf("expected in-memory object ref count to be restored, got %d", refs)
	}
	if ref := contentStores.objectRefs[objectKey]; ref.RefCount != 1 {
		t.Fatalf("expected persisted object ref count to be restored, got %#v", ref)
	}
	if stored := svc.attachmentsByID[attachment.ID]; stored.Status != "pending_delete" {
		t.Fatalf("expected attachment status to remain pending_delete, got %q", stored.Status)
	}
	if !objectStore.has(objectKey) {
		t.Fatalf("expected object to remain after delete failure")
	}
}

func TestDeletePasteSchedulesDurableCleanupJob(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	authStores := newMemoryAuthStores()
	contentStores := newMemoryContentStores()
	operationalStores := newMemoryOperationalStores()

	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Operational:  operationalStores.operationalStores(),
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	admin := seedAdminTestUser(t, svc, "admin-cleanup-job@example.com")
	owner := registerTestUser(t, svc, "owner-cleanup-job@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "cleanup", Text: "delete", ExpiresInSeconds: 3600})
	addTestAttachment(t, svc, owner.User.ID, paste.ID, "delete.txt", []byte("delete"))

	if err := svc.DeletePaste(owner.User.ID, paste.ID); err != nil {
		t.Fatalf("delete paste: %v", err)
	}

	queues, err := svc.AdminQueues(admin.ID)
	if err != nil {
		t.Fatalf("admin queues: %v", err)
	}
	cleanupJobs, ok := queues["cleanupJobs"].([]*QueueItem)
	if !ok || len(cleanupJobs) != 1 {
		t.Fatalf("expected cleanup job queue item, got %#v", queues["cleanupJobs"])
	}
	if cleanupJobs[0].Kind != "cleanup" || cleanupJobs[0].TargetID != paste.ID || cleanupJobs[0].Status != "pending" || !cleanupJobs[0].RunAfter.Equal(now) {
		t.Fatalf("unexpected cleanup job: %#v", cleanupJobs[0])
	}

	restarted := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Operational:  operationalStores.operationalStores(),
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	queues, err = restarted.AdminQueues(admin.ID)
	if err != nil {
		t.Fatalf("admin queues after restart: %v", err)
	}
	cleanupJobs, ok = queues["cleanupJobs"].([]*QueueItem)
	if !ok || len(cleanupJobs) != 1 || cleanupJobs[0].TargetID != paste.ID {
		t.Fatalf("expected cleanup job to survive restart, got %#v", queues["cleanupJobs"])
	}
}

func TestRunCleanupRefreshesStoreBackedContentBeforeProcessing(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	authStores := newMemoryAuthStores()
	contentStores := newMemoryContentStores()
	objectStore := newMemoryObjectStore()
	operationalStores := newMemoryOperationalStores()

	apiSvc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Objects:      objectStore,
		Operational:  operationalStores.operationalStores(),
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	owner := registerTestUser(t, apiSvc, "cleanup-refresh-owner@example.com")
	paste := createTestPaste(t, apiSvc, owner.User.ID, PasteInput{Title: "worker cleanup", Text: "delete", ExpiresInSeconds: 3600})
	attachment := addTestAttachment(t, apiSvc, owner.User.ID, paste.ID, "delete.txt", []byte("delete me"))
	objectKey := apiSvc.attachmentsByID[attachment.ID].ObjectKey

	workerSvc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Objects:      objectStore,
		Operational:  operationalStores.operationalStores(),
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	if err := apiSvc.DeletePaste(owner.User.ID, paste.ID); err != nil {
		t.Fatalf("delete paste through api service: %v", err)
	}

	result, err := workerSvc.RunCleanup("")
	if err != nil {
		t.Fatalf("run cleanup through stale worker service: %v", err)
	}
	if result["deletedAttachments"] != 1 || result["deletedPastes"] != 1 {
		t.Fatalf("expected stale worker cleanup to process refreshed content, got %#v", result)
	}
	if objectStore.has(objectKey) {
		t.Fatalf("expected stale worker cleanup to delete object store content")
	}
	if storedPaste := contentStores.pastes[paste.ID]; storedPaste.Status != "deleted" {
		t.Fatalf("expected refreshed cleanup to persist deleted paste, got %#v", storedPaste)
	}
	if storedAttachment := contentStores.attachments[attachment.ID]; storedAttachment.Status != "deleted" {
		t.Fatalf("expected refreshed cleanup to persist deleted attachment, got %#v", storedAttachment)
	}
}

func TestListPastesRefreshesWorkerScanResultsFromStore(t *testing.T) {
	now := time.Date(2026, 6, 6, 12, 0, 0, 0, time.UTC)
	authStores := newMemoryAuthStores()
	contentStores := newMemoryContentStores()
	objectStore := newMemoryObjectStore()
	operationalStores := newMemoryOperationalStores()

	apiSvc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Objects:      objectStore,
		Operational:  operationalStores.operationalStores(),
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	workerSvc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Objects:      objectStore,
		Operational:  operationalStores.operationalStores(),
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	owner := registerTestUser(t, apiSvc, "scan-refresh-owner@example.com")
	paste := createTestPaste(t, apiSvc, owner.User.ID, PasteInput{Title: "scan refresh", Text: "pending", ExpiresInSeconds: 3600})
	attachment := addTestAttachment(t, apiSvc, owner.User.ID, paste.ID, "scan.txt", []byte("scan me"))

	before, err := apiSvc.ListPastes(owner.User.ID, ListOptions{})
	if err != nil {
		t.Fatalf("list before worker scan: %v", err)
	}
	if len(before) != 1 || len(before[0].Attachments) != 1 || before[0].Attachments[0].ScanStatus != "pending" {
		t.Fatalf("expected pending attachment before worker scan, got %#v", before)
	}

	if err := workerSvc.RunAttachmentScan(staticScanner{result: ScanResult{Status: "clean"}}, attachment.ID); err != nil {
		t.Fatalf("run worker scan: %v", err)
	}

	after, err := apiSvc.ListPastes(owner.User.ID, ListOptions{})
	if err != nil {
		t.Fatalf("list after worker scan: %v", err)
	}
	if len(after) != 1 || after[0].ScanStatus != "clean" || len(after[0].Attachments) != 1 || after[0].Attachments[0].ScanStatus != "clean" {
		t.Fatalf("expected API list to refresh worker scan result, got %#v", after)
	}
}

func TestListPastesUsesBoundedUserPageWithoutRefreshingAllPastes(t *testing.T) {
	now := time.Date(2026, 6, 7, 12, 0, 0, 0, time.UTC)
	authStores := newMemoryAuthStores()
	contentStores := newMemoryContentStores()
	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth:    authStores.authStores(),
		Content: contentStores.contentStores(),
	})
	owner := registerTestUser(t, svc, "paged-owner@example.com")
	first := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "first", Text: "first", ExpiresInSeconds: 3600})
	second := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "second", Text: "second", Pinned: true, ExpiresInSeconds: 3600})
	fullListCalls := contentStores.listPastesCalls

	page, err := svc.ListPastes(owner.User.ID, ListOptions{Limit: 1})
	if err != nil {
		t.Fatalf("list first page: %v", err)
	}
	if len(page) != 1 || page[0].ID != second.ID {
		t.Fatalf("expected pinned paste on first page, got %#v", page)
	}
	if contentStores.listPastesCalls != fullListCalls {
		t.Fatalf("paged list must not refresh all pastes, before=%d after=%d", fullListCalls, contentStores.listPastesCalls)
	}
	if contentStores.listPastesByUserPageCalls != 1 {
		t.Fatalf("expected one bounded user-page query, got %d", contentStores.listPastesByUserPageCalls)
	}

	page, err = svc.ListPastes(owner.User.ID, ListOptions{Limit: 1, Offset: 1})
	if err != nil {
		t.Fatalf("list second page: %v", err)
	}
	if len(page) != 1 || page[0].ID != first.ID {
		t.Fatalf("expected second paste on second page, got %#v", page)
	}
}

func TestListPastesAppliesFiltersBeforePagination(t *testing.T) {
	now := time.Date(2026, 6, 7, 12, 0, 0, 0, time.UTC)
	contentStores := newMemoryContentStores()
	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth:    newMemoryAuthStores().authStores(),
		Content: contentStores.contentStores(),
	})
	owner := registerTestUser(t, svc, "filtered-page-owner@example.com")
	matching := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "needle", Text: "matching", ExpiresInSeconds: 3600})
	_ = createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "newer unrelated", Text: "other", ExpiresInSeconds: 3600})

	page, err := svc.ListPastes(owner.User.ID, ListOptions{Query: "needle", Limit: 1})
	if err != nil {
		t.Fatalf("list filtered page: %v", err)
	}
	if len(page) != 1 || page[0].ID != matching.ID {
		t.Fatalf("expected matching paste after filtering before pagination, got %#v", page)
	}
}

func TestBoundedContentCachesAndCleanupUseStorePages(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	contentStores := newBoundedMemoryContentStores(now)
	for i := 0; i < initialContentCacheLimit+1; i++ {
		createdAt := now.Add(-time.Duration(i) * time.Minute)
		contentStores.pastes[fmt.Sprintf("pst-%04d", i)] = Paste{
			ID:         fmt.Sprintf("pst-%04d", i),
			UserID:     "usr-owner",
			Title:      fmt.Sprintf("paste %04d", i),
			Text:       "content",
			Status:     "active",
			ScanStatus: "clean",
			ExpiresAt:  now.Add(time.Hour),
			CreatedAt:  createdAt,
			UpdatedAt:  createdAt,
		}
	}
	admin := User{ID: "usr-admin", Email: "bounded-admin@example.com", Role: "admin", EmailVerified: true, PlanID: "free", CreatedAt: now, UpdatedAt: now}
	authStores := newMemoryAuthStores()
	authStores.usersByID[admin.ID] = admin
	authStores.userIDByEmail[admin.Email] = admin.ID

	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth:    authStores.authStores(),
		Content: contentStores.contentStores(),
	})
	if len(svc.pastesByID) != initialContentCacheLimit {
		t.Fatalf("expected startup cache to load %d pastes, got %d", initialContentCacheLimit, len(svc.pastesByID))
	}
	if contentStores.listPastesPageCalls != 1 || contentStores.listPastesCalls != 0 {
		t.Fatalf("expected bounded startup paste query, page_calls=%d full_calls=%d", contentStores.listPastesPageCalls, contentStores.listPastesCalls)
	}

	page, err := svc.AdminPastesWithContext(context.Background(), admin.ID, ListOptions{Limit: 1, Offset: 1})
	if err != nil {
		t.Fatalf("admin paste page: %v", err)
	}
	if len(page) != 1 || page[0].ID != "pst-0001" {
		t.Fatalf("expected second newest paste, got %#v", page)
	}
	if contentStores.listPastesPageCalls != 2 || contentStores.listPastesCalls != 0 {
		t.Fatalf("expected admin paste page query, page_calls=%d full_calls=%d", contentStores.listPastesPageCalls, contentStores.listPastesCalls)
	}

	cleanupStores := newBoundedMemoryContentStores(now)
	for i := 0; i < 101; i++ {
		createdAt := now.Add(-time.Duration(i) * time.Minute)
		cleanupStores.pastes[fmt.Sprintf("cleanup-%03d", i)] = Paste{
			ID:        fmt.Sprintf("cleanup-%03d", i),
			UserID:    "usr-owner",
			Status:    "pending_delete",
			ExpiresAt: now.Add(time.Hour),
			CreatedAt: createdAt,
			UpdatedAt: createdAt,
		}
	}
	cleanupSvc := newTestServiceWithStorage(t, &now, Stores{Content: cleanupStores.contentStores()})
	result, err := cleanupSvc.RunCleanupWithContext(context.Background(), "")
	if err != nil {
		t.Fatalf("bounded cleanup: %v", err)
	}
	deleted := 0
	for _, paste := range cleanupStores.pastes {
		if paste.Status == "deleted" {
			deleted++
		}
	}
	if result["deletedPastes"] != 101 || deleted != 101 {
		t.Fatalf("expected all cleanup batches to complete, result=%v deleted=%d", result, deleted)
	}
	if cleanupStores.cleanupPasteCalls < 3 || cleanupStores.listPastesCalls != 0 {
		t.Fatalf("expected repeated bounded cleanup queries, cleanup_calls=%d full_calls=%d", cleanupStores.cleanupPasteCalls, cleanupStores.listPastesCalls)
	}
}

func TestStoreBackedOperationalStateSurvivesServiceRestart(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	authStores := newMemoryAuthStores()
	contentStores := newMemoryContentStores()
	operationalStores := newMemoryOperationalStores()
	auditStore := newMemoryAuditLogStore()

	svc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Operational:  operationalStores.operationalStores(),
		AuditLogs:    auditStore,
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	admin := seedAdminTestUser(t, svc, "admin-operational@example.com")
	owner := registerTestUser(t, svc, "owner-operational@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "ops", Text: "state", ExpiresInSeconds: 3600})
	attachment := addTestAttachment(t, svc, owner.User.ID, paste.ID, "tool.exe", []byte("binary"))
	order, err := svc.CreateOrder(owner.User.ID, "stripe", "plus", "monthly")
	if err != nil {
		t.Fatalf("create store-backed order: %v", err)
	}
	if _, _, err := svc.ProcessBillingWebhook(BillingWebhookInput{
		Provider:       "stripe",
		EventType:      "payment.failed",
		OrderID:        order.ID,
		IdempotencyKey: "stripe-failed-operational",
	}); err != nil {
		t.Fatalf("process failed webhook: %v", err)
	}
	report, err := svc.Report(owner.User.ID, "share:ops", "abuse")
	if err != nil {
		t.Fatalf("create store-backed report: %v", err)
	}
	if _, err := svc.AdminResolveReport(admin.ID, report.ID, "dismissed"); err != nil {
		t.Fatalf("resolve store-backed report: %v", err)
	}

	restarted := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Operational:  operationalStores.operationalStores(),
		AuditLogs:    auditStore,
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	orders, err := restarted.ListOrders(owner.User.ID)
	if err != nil {
		t.Fatalf("list store-backed orders after restart: %v", err)
	}
	if len(orders) != 1 || orders[0].ID != order.ID || orders[0].Status != "failed" {
		t.Fatalf("expected order status to survive restart, got %#v", orders)
	}
	events, err := restarted.AdminWebhookEvents(admin.ID)
	if err != nil {
		t.Fatalf("list store-backed webhook events after restart: %v", err)
	}
	if len(events) < 2 || !hasWebhookEvent(events, "stripe-failed-operational") {
		t.Fatalf("expected webhook events to survive restart, got %#v", events)
	}
	queues, err := restarted.AdminQueues(admin.ID)
	if err != nil {
		t.Fatalf("list store-backed queues after restart: %v", err)
	}
	reports, ok := queues["reports"].([]*Report)
	if !ok || len(reports) != 1 || reports[0].Status != "dismissed" {
		t.Fatalf("expected resolved report to survive restart, got %#v", queues["reports"])
	}
	scanFailures, ok := queues["scanFailures"].([]*QueueItem)
	if !ok || len(scanFailures) != 0 {
		t.Fatalf("expected no scan failure before worker scan, got %#v", queues["scanFailures"])
	}
	scanJobs, ok := queues["scanJobs"].([]*QueueItem)
	if !ok || len(scanJobs) != 1 || scanJobs[0].TargetID != attachment.ID {
		t.Fatalf("expected scan job to survive restart, got %#v", queues["scanJobs"])
	}
	mails, err := operationalStores.QueuedMails(context.Background(), 100)
	if err != nil {
		t.Fatalf("list queued mails: %v", err)
	}
	if len(mails) == 0 {
		t.Fatalf("expected auth and billing emails to be queued in operational store")
	}
	queuedMails, ok := queues["queuedMails"].([]MailQueueItem)
	if !ok || len(queuedMails) == 0 {
		t.Fatalf("expected queued mails in admin queue response, got %#v", queues["queuedMails"])
	}
	failedMails, ok := queues["failedMails"].([]MailQueueItem)
	if !ok || len(failedMails) != 0 {
		t.Fatalf("expected failed mails to default to an empty array, got %#v", queues["failedMails"])
	}

	if _, err := restarted.AdminRetryScan(admin.ID, attachment.ID); err != nil {
		t.Fatalf("retry store-backed scan: %v", err)
	}
	restartedAgain := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Content:      contentStores.contentStores(),
		Operational:  operationalStores.operationalStores(),
		AuditLogs:    auditStore,
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	queues, err = restartedAgain.AdminQueues(admin.ID)
	if err != nil {
		t.Fatalf("list queues after retry restart: %v", err)
	}
	scanFailures, ok = queues["scanFailures"].([]*QueueItem)
	if !ok || len(scanFailures) != 0 {
		t.Fatalf("expected scan retry to delete persisted queue item, got %#v", queues["scanFailures"])
	}
	scanJobs, ok = queues["scanJobs"].([]*QueueItem)
	if !ok || len(scanJobs) != 1 || scanJobs[0].TargetID != attachment.ID {
		t.Fatalf("expected scan retry to queue persisted scan job, got %#v", queues["scanJobs"])
	}
}

func TestGoogleOAuthCreatesVerifiedAccount(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	result, err := svc.GoogleOAuth(context.Background(), "google@example.com", "Google User", "google-sub-1", "zh-CN")
	if err != nil {
		t.Fatalf("google oauth: %v", err)
	}
	if !result.User.EmailVerified || result.User.DisplayName != "Google User" || result.User.Language != "zh-CN" {
		t.Fatalf("unexpected oauth user: %#v", result.User)
	}
	if _, err := svc.CreatePaste(result.User.ID, PasteInput{Text: "oauth", ExpiresInSeconds: 60}); err != nil {
		t.Fatalf("oauth user should be able to write: %v", err)
	}
}

func TestGitHubOAuthCreatesVerifiedAccount(t *testing.T) {
	now := time.Date(2026, 6, 7, 10, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	result, err := svc.GitHubOAuth(context.Background(), "github@example.com", "GitHub User", "12345", "es")
	if err != nil {
		t.Fatalf("github oauth: %v", err)
	}
	if !result.User.EmailVerified || result.User.DisplayName != "GitHub User" || result.User.Language != "es" {
		t.Fatalf("expected verified github user, got %#v", result.User)
	}
	if got := result.User.OAuthProviders; len(got) != 1 || got[0] != "github" {
		t.Fatalf("expected github provider, got %#v", got)
	}
	if _, err := svc.CreatePaste(result.User.ID, PasteInput{Text: "github write", ExpiresInSeconds: 60}); err != nil {
		t.Fatalf("github oauth user should be able to write: %v", err)
	}
}

func TestGoogleOAuthIdentityPersistsAcrossServiceRestart(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	authStores := newMemoryAuthStores()
	svc := newTestServiceWithAuthStores(t, &now, authStores.authStores())
	first, err := svc.GoogleOAuth(context.Background(), "google-persist@example.com", "Google Persist", "google-sub-persist", "en")
	if err != nil {
		t.Fatalf("google oauth: %v", err)
	}
	if got := first.User.OAuthProviders; len(got) != 1 || got[0] != "google" {
		t.Fatalf("expected linked google provider, got %#v", got)
	}

	restarted := newTestServiceWithAuthStores(t, &now, authStores.authStores())
	second, err := restarted.GoogleOAuth(context.Background(), "changed-email@example.com", "Renamed Google", "google-sub-persist", "zh-CN")
	if err != nil {
		t.Fatalf("google oauth after restart: %v", err)
	}
	if second.User.ID != first.User.ID || second.User.Email != first.User.Email {
		t.Fatalf("expected persisted oauth subject to resolve original user, got %#v", second.User)
	}
	if second.User.DisplayName != "Renamed Google" {
		t.Fatalf("expected linked oauth login to update display name, got %#v", second.User)
	}
	if got := second.User.OAuthProviders; len(got) != 1 || got[0] != "google" {
		t.Fatalf("expected provider list after restart, got %#v", got)
	}

	if _, err := restarted.GoogleOAuth(context.Background(), first.User.Email, "Different Subject", "google-sub-other", "en"); !hasAppCode(err, "oauth_identity_conflict") {
		t.Fatalf("expected conflict when linking a second google subject, got %v", err)
	}

	updated, err := restarted.UnlinkOAuthIdentity(first.User.ID, "google")
	if err != nil {
		t.Fatalf("unlink oauth identity: %v", err)
	}
	if len(updated.OAuthProviders) != 0 {
		t.Fatalf("expected no linked providers after unlink, got %#v", updated.OAuthProviders)
	}

	afterUnlink := newTestServiceWithAuthStores(t, &now, authStores.authStores())
	third, err := afterUnlink.GoogleOAuth(context.Background(), "new-google@example.com", "New Google", "google-sub-persist", "en")
	if err != nil {
		t.Fatalf("google oauth after unlink: %v", err)
	}
	if third.User.ID == first.User.ID || third.User.Email != "new-google@example.com" {
		t.Fatalf("expected unlinked subject to create a new account, got %#v", third.User)
	}
}

func TestPasteUpdateCannotBypassSinglePasteQuota(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	svc.catalog.Plans[0].SinglePasteBytes = 12
	svc.catalog.Plans[0].SingleFileBytes = 12
	svc.catalog.Plans[0].ActiveStorageBytes = 64
	user := registerTestUser(t, svc, "quota-edit@example.com")
	paste := createTestPaste(t, svc, user.User.ID, PasteInput{Text: "ok", ExpiresInSeconds: 3600})
	attachmentSize := svc.catalog.Plans[0].SinglePasteBytes - int64(len([]byte(paste.Text))) - 1
	addTestAttachment(t, svc, user.User.ID, paste.ID, "payload.bin", make([]byte, attachmentSize))

	tooLargeText := strings.Repeat("x", 4)
	if _, err := svc.UpdatePaste(user.User.ID, paste.ID, PastePatch{Text: &tooLargeText}); !hasAppCode(err, "paste_too_large") {
		t.Fatalf("expected update to enforce total paste quota, got %v", err)
	}

	reducedText := "fit"
	if _, err := svc.UpdatePaste(user.User.ID, paste.ID, PastePatch{Text: &reducedText}); err != nil {
		t.Fatalf("expected update within total paste quota to succeed: %v", err)
	}
}

func TestAttachmentUploadPreflightUsesCurrentAvailableQuota(t *testing.T) {
	now := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	plan := &svc.catalog.Plans[0]
	plan.SingleFileBytes = 10
	plan.SinglePasteBytes = 20
	plan.ActiveStorageBytes = 12
	plan.DailyUploadBytes = 9
	user := registerTestUser(t, svc, "upload-preflight@example.com")
	paste := createTestPaste(t, svc, user.User.ID, PasteInput{Text: "1234", ExpiresInSeconds: 3600})

	preflight, err := svc.PreflightAttachmentUpload(user.User.ID, paste.ID)
	if err != nil {
		t.Fatalf("preflight attachment upload: %v", err)
	}
	if preflight.MaxBytes != 5 {
		t.Fatalf("expected daily quota to cap this upload at 5 bytes, got %d", preflight.MaxBytes)
	}
}

func TestPrepareAttachmentUploadStopsAtRequestLimitWithoutSpoolingRemainder(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("TMPDIR", tempDir)
	reader := &countingReader{reader: strings.NewReader(strings.Repeat("x", 1024))}

	if _, err := PrepareAttachmentUploadWithLimit("too-large.bin", "application/octet-stream", reader, 5); !hasAppCode(err, "file_too_large") {
		t.Fatalf("expected request-specific file size rejection, got %v", err)
	}
	if reader.bytesRead != 6 {
		t.Fatalf("expected upload reader to stop after limit plus one byte, read %d", reader.bytesRead)
	}
	entries, err := os.ReadDir(tempDir)
	if err != nil {
		t.Fatalf("read upload temp directory: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("failed upload left temp files behind: %#v", entries)
	}
}

func TestAttachmentDedupeReusesSameUserObjectUntilLastReferenceDeleted(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	user := registerTestUser(t, svc, "dedupe@example.com")
	firstPaste := createTestPaste(t, svc, user.User.ID, PasteInput{Text: "first", ExpiresInSeconds: 3600})
	secondPaste := createTestPaste(t, svc, user.User.ID, PasteInput{Text: "second", ExpiresInSeconds: 3600})
	content := []byte("same payload")

	firstAttachment := addTestAttachment(t, svc, user.User.ID, firstPaste.ID, "one.txt", content)
	secondAttachment := addTestAttachment(t, svc, user.User.ID, secondPaste.ID, "two.txt", content)
	firstStored := svc.attachmentsByID[firstAttachment.ID]
	secondStored := svc.attachmentsByID[secondAttachment.ID]
	if firstStored.ObjectKey != secondStored.ObjectKey {
		t.Fatalf("expected same-user duplicate content to reuse object key, got %q and %q", firstStored.ObjectKey, secondStored.ObjectKey)
	}
	if refs := svc.objectRefs[firstStored.ObjectKey]; refs != 2 {
		t.Fatalf("expected two object references, got %d", refs)
	}
	if len(svc.objects) != 1 {
		t.Fatalf("expected one physical object, got %d", len(svc.objects))
	}

	if err := svc.DeletePaste(user.User.ID, firstPaste.ID); err != nil {
		t.Fatalf("delete first paste: %v", err)
	}
	if _, err := svc.RunCleanup(""); err != nil {
		t.Fatalf("cleanup first paste: %v", err)
	}
	if refs := svc.objectRefs[firstStored.ObjectKey]; refs != 1 {
		t.Fatalf("expected one object reference after first cleanup, got %d", refs)
	}
	if _, ok := svc.objects[firstStored.ObjectKey]; !ok {
		t.Fatalf("expected object to remain while second attachment references it")
	}
	if _, downloaded, err := svc.DownloadAttachment(user.User.ID, secondAttachment.ID); err != nil || string(downloaded) != string(content) {
		t.Fatalf("expected second attachment to remain downloadable, got content=%q err=%v", string(downloaded), err)
	}

	if err := svc.DeletePaste(user.User.ID, secondPaste.ID); err != nil {
		t.Fatalf("delete second paste: %v", err)
	}
	if _, err := svc.RunCleanup(""); err != nil {
		t.Fatalf("cleanup second paste: %v", err)
	}
	if _, ok := svc.objects[firstStored.ObjectKey]; ok {
		t.Fatalf("expected object to be deleted after last reference cleanup")
	}
}

func TestImageAttachmentExposesPreviewMetadata(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	user := registerTestUser(t, svc, "image@example.com")
	paste := createTestPaste(t, svc, user.User.ID, PasteInput{Text: "image", ExpiresInSeconds: 3600})
	content := pngFixture(t, 2, 3)

	attachment := addTestAttachment(t, svc, user.User.ID, paste.ID, "preview.png", content)
	if attachment.ContentType != "image/png" {
		t.Fatalf("expected MIME sniffing to detect image/png, got %q", attachment.ContentType)
	}
	if attachment.ImagePreview == nil {
		t.Fatalf("expected image preview metadata")
	}
	if attachment.ImagePreview.Width != 2 || attachment.ImagePreview.Height != 3 {
		t.Fatalf("expected 2x3 image preview, got %#v", attachment.ImagePreview)
	}
}

func TestScanFailedAttachmentIsOwnerDownloadableButNotPublicUntilRetry(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	owner := registerTestUser(t, svc, "owner@example.com")
	admin := seedAdminTestUser(t, svc, "admin@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "scan", Text: "file", ExpiresInSeconds: 3600})
	attachment := addTestAttachment(t, svc, owner.User.ID, paste.ID, "tool.exe", []byte("binary"))
	share := createTestShare(t, svc, owner.User.ID, paste.ID, ShareInput{ExpiresInSeconds: 3600})

	if attachment.ScanStatus != "pending" {
		t.Fatalf("expected executable upload to start pending scan, got %q", attachment.ScanStatus)
	}
	if _, _, err := svc.DownloadAttachment(owner.User.ID, attachment.ID); err != nil {
		t.Fatalf("owner should be able to download pending attachment: %v", err)
	}
	if _, _, err := svc.DownloadSharedAttachment(share.Token, "", attachment.ID, ""); !hasAppCode(err, "scan_not_clean") {
		t.Fatalf("expected public download to require clean scan while pending, got %v", err)
	}
	if err := svc.RunAttachmentScan(staticScanner{result: ScanResult{Status: "scan_failed", Risk: "scanner_timeout"}}, attachment.ID); err != nil {
		t.Fatalf("run failed scan: %v", err)
	}
	if _, _, err := svc.DownloadAttachment(owner.User.ID, attachment.ID); err != nil {
		t.Fatalf("owner should be able to download scan-failed attachment: %v", err)
	}
	if _, _, err := svc.DownloadSharedAttachment(share.Token, "", attachment.ID, ""); !hasAppCode(err, "scan_not_clean") {
		t.Fatalf("expected public download to require clean scan after failed scan, got %v", err)
	}
	if _, err := svc.AdminRetryScan(admin.ID, attachment.ID); err != nil {
		t.Fatalf("admin retry scan: %v", err)
	}
	if err := svc.RunAttachmentScan(staticScanner{result: ScanResult{Status: "clean"}}, attachment.ID); err != nil {
		t.Fatalf("run clean retry scan: %v", err)
	}
	if _, _, err := svc.DownloadSharedAttachment(share.Token, "", attachment.ID, ""); err != nil {
		t.Fatalf("public download after retry scan: %v", err)
	}
}

func TestMaliciousScanBlocksOwnerAndPublicDownloads(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	owner := registerTestUser(t, svc, "malware-owner@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "malware", Text: "file", ExpiresInSeconds: 3600})
	attachment := addTestAttachment(t, svc, owner.User.ID, paste.ID, "payload.bin", []byte("binary"))
	share := createTestShare(t, svc, owner.User.ID, paste.ID, ShareInput{ExpiresInSeconds: 3600})

	if err := svc.RunAttachmentScan(staticScanner{result: ScanResult{Status: "malicious", Risk: "eicar_test_file"}}, attachment.ID); err != nil {
		t.Fatalf("run malicious scan: %v", err)
	}
	if _, err := svc.CreateShare(owner.User.ID, paste.ID, ShareInput{ExpiresInSeconds: 3600}); !hasAppCode(err, "malicious_file") {
		t.Fatalf("expected future share creation to block malicious file, got %v", err)
	}
	if _, _, err := svc.DownloadAttachment(owner.User.ID, attachment.ID); !hasAppCode(err, "malicious_file") {
		t.Fatalf("expected owner download to block malicious file, got %v", err)
	}
	if _, _, err := svc.DownloadSharedAttachment(share.Token, "", attachment.ID, ""); !hasAppCode(err, "scan_not_clean") {
		t.Fatalf("expected public download to block malicious file through clean-scan gate, got %v", err)
	}
}

func TestAdminOperationsWriteAuditLogsAndExposeQueues(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "admin@example.com")
	owner := registerTestUser(t, svc, "owner@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "admin", Text: "file", ExpiresInSeconds: 3600})
	attachment := addTestAttachment(t, svc, owner.User.ID, paste.ID, "tool.exe", []byte("binary"))
	share := createTestShare(t, svc, owner.User.ID, paste.ID, ShareInput{ExpiresInSeconds: 3600})
	order, err := svc.CreateOrder(owner.User.ID, "stripe", "plus", "monthly")
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	if _, err := svc.AdminSetUserPlan(admin.ID, owner.User.ID, "pro", nil, "SUP-200 admin plan correction", "SUP-200"); err != nil {
		t.Fatalf("admin set plan: %v", err)
	}
	if _, err := svc.MarkOrderPaid(owner.User.ID, order.ID, "tx-non-admin", "SUP-100 non-admin attempt"); !hasAppCode(err, "admin_required") {
		t.Fatalf("expected non-admin mark paid to be rejected, got %v", err)
	}
	if _, err := svc.MarkOrderPaid(admin.ID, order.ID, "tx-missing-reason", ""); !hasAppCode(err, "manual_reason_required") {
		t.Fatalf("expected manual payment reason to be required, got %v", err)
	}
	if _, err := svc.AdminFreezeUser(admin.ID, owner.User.ID, true); err != nil {
		t.Fatalf("admin freeze user: %v", err)
	}
	if err := svc.AdminTakedownPaste(admin.ID, paste.ID); err != nil {
		t.Fatalf("admin takedown paste: %v", err)
	}
	if _, err := svc.AdminFreezeAttachment(admin.ID, attachment.ID, true); err != nil {
		t.Fatalf("admin freeze attachment: %v", err)
	}
	if _, err := svc.AdminRevokeShare(admin.ID, share.ID); err != nil {
		t.Fatalf("admin revoke share: %v", err)
	}
	reason := "SUP-123 verified stuck Epusdt transfer"
	if _, err := svc.MarkOrderPaid(admin.ID, order.ID, "tx-test", reason); err != nil {
		t.Fatalf("mark order paid: %v", err)
	}

	logs, err := svc.AdminAuditLogs(admin.ID)
	if err != nil {
		t.Fatalf("admin audit logs: %v", err)
	}
	assertAuditAction(t, logs, "admin.user_plan_set")
	assertAuditAction(t, logs, "admin.user_freeze")
	assertAuditAction(t, logs, "admin.paste_takedown")
	assertAuditAction(t, logs, "admin.attachment_freeze")
	assertAuditAction(t, logs, "admin.share_revoke")
	assertAuditAction(t, logs, "billing.order_paid")
	assertAdminPlanAuditMetadata(t, logs, owner.User.ID, "free", "pro", "SUP-200 admin plan correction", "SUP-200")
	assertBillingPaidAuditReason(t, logs, order.ID, reason)

	queues, err := svc.AdminQueues(admin.ID)
	if err != nil {
		t.Fatalf("admin queues: %v", err)
	}
	_, ok := queues["scanFailures"].([]*QueueItem)
	if !ok {
		t.Fatalf("expected scan failure queue in admin queues, got %#v", queues)
	}
	scanJobs, ok := queues["scanJobs"].([]*QueueItem)
	if !ok || len(scanJobs) == 0 {
		t.Fatalf("expected scan job queue to expose pending executable attachment, got %#v", queues["scanJobs"])
	}
	events, err := svc.AdminWebhookEvents(admin.ID)
	if err != nil {
		t.Fatalf("admin webhook events: %v", err)
	}
	if len(events) < 2 {
		t.Fatalf("expected order create and payment webhook events, got %d", len(events))
	}
}

func TestExportUserIncludesOrdersReportsWebhooksAndScopedAuditLogs(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "admin-export@example.com")
	owner := registerTestUser(t, svc, "owner-export@example.com")
	other := registerTestUser(t, svc, "other-export@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "export", Text: "data", ExpiresInSeconds: 3600})
	createTestShare(t, svc, owner.User.ID, paste.ID, ShareInput{ExpiresInSeconds: 3600})
	order, err := svc.CreateOrder(owner.User.ID, "epusdt", "plus", "monthly")
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if _, err := svc.MarkOrderPaid(admin.ID, order.ID, "tx-export", "SUP-321 verified export payment"); err != nil {
		t.Fatalf("mark order paid: %v", err)
	}
	report, err := svc.Report(owner.User.ID, "paste:"+paste.ID, "privacy export evidence")
	if err != nil {
		t.Fatalf("create report: %v", err)
	}
	if _, err := svc.AdminResolveReport(admin.ID, report.ID, "resolved"); err != nil {
		t.Fatalf("resolve report: %v", err)
	}
	if _, err := svc.AdminSetUserPlan(admin.ID, other.User.ID, "plus", nil, "SUP-201 unrelated plan change", "SUP-201"); err != nil {
		t.Fatalf("create unrelated audit log: %v", err)
	}

	exported, err := svc.ExportUser(owner.User.ID)
	if err != nil {
		t.Fatalf("export user: %v", err)
	}
	orders := exported["orders"].([]Order)
	if len(orders) != 1 || orders[0].ID != order.ID || orders[0].Status != "paid" {
		t.Fatalf("expected paid order in export, got %#v", orders)
	}
	reports := exported["reports"].([]Report)
	if len(reports) != 1 || reports[0].ID != report.ID || reports[0].Status != "resolved" {
		t.Fatalf("expected report in export, got %#v", reports)
	}
	events := exported["webhookEvents"].([]WebhookEvent)
	if !hasWebhookEventForTarget(events, order.ID, "payment.succeeded") {
		t.Fatalf("expected payment webhook event in export, got %#v", events)
	}
	logs := exported["auditLogs"].([]AuditLog)
	if !containsAuditTargetAction(logs, order.ID, "billing.order_paid") || !containsAuditTargetAction(logs, report.ID, "admin.report_status") {
		t.Fatalf("expected scoped audit logs in export, got %#v", logs)
	}
	if !containsAuditTargetAction(logs, owner.User.ID, "account.export") {
		t.Fatalf("expected account export audit log in export, got %#v", logs)
	}
	if containsAuditTargetAction(logs, other.User.ID, "admin.user_plan_set") {
		t.Fatalf("export leaked unrelated audit log: %#v", logs)
	}
}

func TestBillingWebhookReplayAndReportResolution(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "admin@example.com")
	owner := registerTestUser(t, svc, "owner@example.com")
	order, err := svc.CreateOrder(owner.User.ID, "stripe", "plus", "monthly")
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	event, paidOrder, err := svc.ProcessBillingWebhook(BillingWebhookInput{
		Provider:       "stripe",
		EventType:      "checkout.session.completed",
		OrderID:        order.ID,
		TxID:           "tx-webhook",
		IdempotencyKey: "stripe-event-1",
	})
	if err != nil {
		t.Fatalf("process webhook: %v", err)
	}
	if paidOrder == nil || paidOrder.Status != "paid" || event.IdempotencyKey != "stripe-event-1" {
		t.Fatalf("unexpected webhook result: event=%#v order=%#v", event, paidOrder)
	}
	replayed, err := svc.ReplayWebhookEvent(admin.ID, event.ID)
	if err != nil {
		t.Fatalf("replay webhook: %v", err)
	}
	if replayed.EventType == "" {
		t.Fatalf("expected replay event, got %#v", replayed)
	}

	report, err := svc.Report(owner.User.ID, "share:abc", "abuse")
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	resolved, err := svc.AdminResolveReport(admin.ID, report.ID, "resolved")
	if err != nil {
		t.Fatalf("resolve report: %v", err)
	}
	if resolved.Status != "resolved" {
		t.Fatalf("expected resolved report, got %#v", resolved)
	}
	logs, err := svc.AdminAuditLogs(admin.ID)
	if err != nil {
		t.Fatalf("audit logs: %v", err)
	}
	assertAuditAction(t, logs, "admin.webhook_replay")
	assertAuditAction(t, logs, "support.report_created")
	assertAuditAction(t, logs, "admin.report_status")
}

func TestBillingWebhookLifecycleStatuses(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "admin-lifecycle@example.com")
	owner := registerTestUser(t, svc, "billing-lifecycle@example.com")

	failedOrder, err := svc.CreateOrder(owner.User.ID, "stripe", "plus", "monthly")
	if err != nil {
		t.Fatalf("create failed order: %v", err)
	}
	if _, failed, err := svc.ProcessBillingWebhook(BillingWebhookInput{
		Provider:       "stripe",
		EventType:      "payment.failed",
		OrderID:        failedOrder.ID,
		IdempotencyKey: "stripe-failed-lifecycle",
	}); err != nil {
		t.Fatalf("process failed webhook: %v", err)
	} else if failed == nil || failed.Status != "failed" {
		t.Fatalf("expected failed webhook to mark pending order failed, got %#v", failed)
	}
	requireOrderStatus(t, svc, owner.User.ID, failedOrder.ID, "failed")

	refundOrder, err := svc.CreateOrder(owner.User.ID, "stripe", "plus", "monthly")
	if err != nil {
		t.Fatalf("create refund order: %v", err)
	}
	if _, paid, err := svc.ProcessBillingWebhook(BillingWebhookInput{
		Provider:       "stripe",
		EventType:      "checkout.session.completed",
		OrderID:        refundOrder.ID,
		TxID:           "tx-refund-paid",
		IdempotencyKey: "stripe-paid-before-refund",
	}); err != nil {
		t.Fatalf("process paid webhook before refund: %v", err)
	} else if paid == nil || paid.Status != "paid" {
		t.Fatalf("expected paid order before refund, got %#v", paid)
	}
	if user, err := svc.UserForSession(owner.SessionID); err != nil {
		t.Fatalf("load paid user: %v", err)
	} else if user.PlanID != "plus" || user.PlanExpiresAt == nil {
		t.Fatalf("expected paid order to activate plan, got %#v", user)
	}
	if _, refunded, err := svc.ProcessBillingWebhook(BillingWebhookInput{
		Provider:       "stripe",
		EventType:      "refund.created",
		OrderID:        refundOrder.ID,
		IdempotencyKey: "stripe-refund-lifecycle",
	}); err != nil {
		t.Fatalf("process refund webhook: %v", err)
	} else if refunded == nil || refunded.Status != "refunded" {
		t.Fatalf("expected refund webhook to mark order refunded, got %#v", refunded)
	}
	if user, err := svc.UserForSession(owner.SessionID); err != nil {
		t.Fatalf("load refunded user: %v", err)
	} else if user.PlanID != "free" || user.PlanExpiresAt != nil {
		t.Fatalf("expected refund to revoke active plan, got %#v", user)
	}

	canceledOrder, err := svc.CreateOrder(owner.User.ID, "stripe", "plus", "monthly")
	if err != nil {
		t.Fatalf("create canceled order: %v", err)
	}
	if _, _, err := svc.ProcessBillingWebhook(BillingWebhookInput{
		Provider:       "stripe",
		EventType:      "checkout.session.completed",
		OrderID:        canceledOrder.ID,
		TxID:           "tx-cancel-paid",
		IdempotencyKey: "stripe-paid-before-cancel",
	}); err != nil {
		t.Fatalf("process paid webhook before cancel: %v", err)
	}
	if _, canceled, err := svc.ProcessBillingWebhook(BillingWebhookInput{
		Provider:       "stripe",
		EventType:      "subscription.canceled",
		OrderID:        canceledOrder.ID,
		IdempotencyKey: "stripe-canceled-lifecycle",
	}); err != nil {
		t.Fatalf("process canceled webhook: %v", err)
	} else if canceled == nil || canceled.Status != "canceled" {
		t.Fatalf("expected cancel webhook to mark order canceled, got %#v", canceled)
	}
	if user, err := svc.UserForSession(owner.SessionID); err != nil {
		t.Fatalf("load canceled user: %v", err)
	} else if user.PlanID != "free" || user.PlanExpiresAt != nil {
		t.Fatalf("expected cancel to revoke active plan, got %#v", user)
	}

	expiredOrder, err := svc.CreateOrder(owner.User.ID, "epusdt", "plus", "monthly")
	if err != nil {
		t.Fatalf("create expired order: %v", err)
	}
	if _, expired, err := svc.ProcessBillingWebhook(BillingWebhookInput{
		Provider:       "epusdt",
		EventType:      "epusdt.payment.expired",
		OrderID:        expiredOrder.ID,
		IdempotencyKey: "epusdt-expired-lifecycle",
	}); err != nil {
		t.Fatalf("process expired webhook: %v", err)
	} else if expired == nil || expired.Status != "expired" {
		t.Fatalf("expected expired webhook to mark order expired, got %#v", expired)
	}
	requireOrderStatus(t, svc, owner.User.ID, expiredOrder.ID, "expired")

	logs, err := svc.AdminAuditLogs(admin.ID)
	if err != nil {
		t.Fatalf("audit logs: %v", err)
	}
	assertAuditAction(t, logs, "billing.order_failed")
	assertAuditAction(t, logs, "billing.order_refunded")
	assertAuditAction(t, logs, "billing.order_canceled")
	assertAuditAction(t, logs, "billing.order_expired")
}

func TestProductionOrdersRequireConfiguredPaymentDetails(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	cfg := config.FromEnv()
	cfg.AppEnv = "production"
	cfg.PublicURL = "https://pastebox.example.com"
	cfg.BootstrapAdminEmail = ""
	cfg.BootstrapAdminPassword = ""
	cfg.StripeEnabled = true
	cfg.EpusdtEnabled = true
	svc := New(cfg)
	svc.now = func() time.Time { return now }
	disableRegistrationEmailVerificationForTest(t, svc)
	owner := registerTestUser(t, svc, "billing-production-missing@example.com")

	if _, err := svc.CreateOrder(owner.User.ID, "stripe", "plus", "monthly"); !hasAppCode(err, "payment_provider_not_configured") {
		t.Fatalf("expected missing Stripe checkout configuration to fail closed, got %v", err)
	}
	if _, err := svc.CreateOrder(owner.User.ID, "epusdt", "plus", "monthly"); !hasAppCode(err, "payment_provider_not_configured") {
		t.Fatalf("expected missing Epusdt checkout configuration to fail closed, got %v", err)
	}
}

func TestProductionOrdersRejectLocalCheckoutTemplates(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	cfg := config.FromEnv()
	cfg.AppEnv = "production"
	cfg.PublicURL = "https://pastebox.example.com"
	cfg.BootstrapAdminEmail = ""
	cfg.BootstrapAdminPassword = ""
	cfg.StripeEnabled = true
	cfg.Stripe.CheckoutURLTemplate = "https://localhost/stripe/checkout?order_id={order_id}"
	cfg.EpusdtEnabled = true
	cfg.Epusdt.CheckoutURLTemplate = "https://127.0.0.1/epusdt/pay?order_id={order_id}"
	cfg.Epusdt.Address = "TREALUSDTADDRESS"
	cfg.Epusdt.Chain = "USDT-TRC20"
	svc := New(cfg)
	svc.now = func() time.Time { return now }
	disableRegistrationEmailVerificationForTest(t, svc)
	owner := registerTestUser(t, svc, "billing-production-local-checkout@example.com")

	if _, err := svc.CreateOrder(owner.User.ID, "stripe", "plus", "monthly"); !hasAppCode(err, "payment_provider_not_configured") {
		t.Fatalf("expected local Stripe checkout URL to fail closed, got %v", err)
	}
	if _, err := svc.CreateOrder(owner.User.ID, "epusdt", "plus", "monthly"); !hasAppCode(err, "payment_provider_not_configured") {
		t.Fatalf("expected local Epusdt checkout URL to fail closed, got %v", err)
	}
}

func TestProductionOrdersUseConfiguredProviderPaymentDetails(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	cfg := config.FromEnv()
	cfg.AppEnv = "production"
	cfg.PublicURL = "https://pastebox.example.com"
	cfg.BootstrapAdminEmail = ""
	cfg.BootstrapAdminPassword = ""
	cfg.StripeEnabled = true
	cfg.Stripe.CheckoutURLTemplate = "https://checkout.stripe.example.com/session?client_reference_id={order_id}&price={price_id}&success_url={success_url}&cancel_url={cancel_url}"
	cfg.EpusdtEnabled = true
	cfg.Epusdt.CheckoutURLTemplate = "https://epusdt.example.com/pay/{order_id}?amount_cents={amount_cents}&currency={currency}"
	cfg.Epusdt.Address = "TREALUSDTADDRESS"
	cfg.Epusdt.Chain = "USDT-TRC20"
	svc := New(cfg)
	svc.now = func() time.Time { return now }
	disableRegistrationEmailVerificationForTest(t, svc)
	owner := registerTestUser(t, svc, "billing-production-configured@example.com")

	stripeOrder, err := svc.CreateOrder(owner.User.ID, "stripe", "plus", "monthly")
	if err != nil {
		t.Fatalf("create configured Stripe order: %v", err)
	}
	if !strings.Contains(stripeOrder.CheckoutURL, "https://checkout.stripe.example.com/session") || !strings.Contains(stripeOrder.CheckoutURL, stripeOrder.ID) || strings.Contains(stripeOrder.CheckoutURL, "/dev/checkout/") {
		t.Fatalf("expected configured Stripe checkout URL, got %#v", stripeOrder)
	}
	if stripeOrder.Address != "" || stripeOrder.Chain != "" {
		t.Fatalf("Stripe order should not expose Epusdt payment address fields, got %#v", stripeOrder)
	}

	epusdtOrder, err := svc.CreateOrder(owner.User.ID, "epusdt", "pro", "yearly")
	if err != nil {
		t.Fatalf("create configured Epusdt order: %v", err)
	}
	if !strings.Contains(epusdtOrder.CheckoutURL, "https://epusdt.example.com/pay/"+epusdtOrder.ID) || strings.Contains(epusdtOrder.CheckoutURL, "/dev/checkout/") {
		t.Fatalf("expected configured Epusdt checkout URL, got %#v", epusdtOrder)
	}
	if epusdtOrder.Address != "TREALUSDTADDRESS" || epusdtOrder.Chain != "USDT-TRC20" {
		t.Fatalf("expected configured Epusdt payment address fields, got %#v", epusdtOrder)
	}
}

func TestBillingReconciliationExpiresStalePendingOrders(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "admin-reconcile@example.com")
	owner := registerTestUser(t, svc, "billing-reconcile@example.com")

	staleOrder, err := svc.CreateOrder(owner.User.ID, "epusdt", "plus", "monthly")
	if err != nil {
		t.Fatalf("create stale order: %v", err)
	}
	paidOrder, err := svc.CreateOrder(owner.User.ID, "stripe", "plus", "monthly")
	if err != nil {
		t.Fatalf("create paid order: %v", err)
	}
	if _, _, err := svc.ProcessBillingWebhook(BillingWebhookInput{
		Provider:       "stripe",
		EventType:      "checkout.session.completed",
		OrderID:        paidOrder.ID,
		TxID:           "tx-reconcile-paid",
		IdempotencyKey: "stripe-paid-before-reconcile",
	}); err != nil {
		t.Fatalf("mark paid before reconcile: %v", err)
	}

	now = now.Add(31 * time.Minute)
	freshOrder, err := svc.CreateOrder(owner.User.ID, "epusdt", "plus", "monthly")
	if err != nil {
		t.Fatalf("create fresh order: %v", err)
	}
	if _, err := svc.RunBillingReconciliation(owner.User.ID); !hasAppCode(err, "admin_required") {
		t.Fatalf("expected non-admin reconcile to be rejected, got %v", err)
	}

	result, err := svc.RunBillingReconciliation(admin.ID)
	if err != nil {
		t.Fatalf("run billing reconciliation: %v", err)
	}
	if result["checkedOrders"] != 3 || result["pendingOrders"] != 2 || result["expiredOrders"] != 1 {
		t.Fatalf("unexpected reconciliation result: %#v", result)
	}
	requireOrderStatus(t, svc, owner.User.ID, staleOrder.ID, "expired")
	requireOrderStatus(t, svc, owner.User.ID, freshOrder.ID, "pending")
	requireOrderStatus(t, svc, owner.User.ID, paidOrder.ID, "paid")

	logs, err := svc.AdminAuditLogs(admin.ID)
	if err != nil {
		t.Fatalf("audit logs: %v", err)
	}
	assertAuditAction(t, logs, "billing.order_expired")
}

func TestBillingReconciliationRefreshesStoreBackedOrdersBeforeProcessing(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	authStores := newMemoryAuthStores()
	operationalStores := newMemoryOperationalStores()

	apiSvc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Operational:  operationalStores.operationalStores(),
		DailyMetrics: newMemoryDailyMetricStore(),
	})
	owner := registerTestUser(t, apiSvc, "billing-refresh-owner@example.com")
	workerSvc := newTestServiceWithStorage(t, &now, Stores{
		Auth:         authStores.authStores(),
		Operational:  operationalStores.operationalStores(),
		DailyMetrics: newMemoryDailyMetricStore(),
	})

	order, err := apiSvc.CreateOrder(owner.User.ID, "epusdt", "plus", "monthly")
	if err != nil {
		t.Fatalf("create order through api service: %v", err)
	}
	now = now.Add(31 * time.Minute)

	result, err := workerSvc.RunBillingReconciliation("")
	if err != nil {
		t.Fatalf("run billing reconciliation through stale worker service: %v", err)
	}
	if result["checkedOrders"] != 1 || result["pendingOrders"] != 1 || result["expiredOrders"] != 1 {
		t.Fatalf("expected stale worker reconciliation to process refreshed order, got %#v", result)
	}
	if stored := operationalStores.orders[order.ID]; stored.Status != "expired" {
		t.Fatalf("expected refreshed reconciliation to persist expired order, got %#v", stored)
	}
}

func TestAccountDeletionRevokesSharesAndSessions(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "delete-admin@example.com")
	auth := registerTestUser(t, svc, "delete@example.com")
	paste := createTestPaste(t, svc, auth.User.ID, PasteInput{Text: "delete me", ExpiresInSeconds: 3600})
	share := createTestShare(t, svc, auth.User.ID, paste.ID, ShareInput{ExpiresInSeconds: 3600})

	if _, err := svc.RequestAccountDeletion(auth.User.ID); err != nil {
		t.Fatalf("request account deletion: %v", err)
	}
	if _, err := svc.CancelAccountDeletion(auth.User.ID); err != nil {
		t.Fatalf("cancel account deletion: %v", err)
	}
	if err := svc.ExecuteAccountDeletion(auth.User.ID); err != nil {
		t.Fatalf("execute account deletion: %v", err)
	}
	if _, err := svc.UserForSession(auth.SessionID); !hasAppCode(err, "unauthenticated") {
		t.Fatalf("expected deletion to revoke sessions, got %v", err)
	}
	if _, _, err := svc.AccessShare(share.Token, "", ""); !hasAppStatus(err, http.StatusGone) {
		t.Fatalf("expected deletion to revoke shares, got %v", err)
	}
	if _, err := svc.GetPaste(auth.User.ID, paste.ID); !hasAppStatus(err, http.StatusUnauthorized) {
		t.Fatalf("expected deleted account owner read to be blocked, got %v", err)
	}
	logs, err := svc.AdminAuditLogs(admin.ID)
	if err != nil {
		t.Fatalf("audit logs: %v", err)
	}
	assertAuditAction(t, logs, "account.deletion_requested")
	assertAuditAction(t, logs, "account.deletion_canceled")
	assertAuditAction(t, logs, "account.deleted")
}

func TestGuestUploadsRespectRuntimeConfigAndTurnstile(t *testing.T) {
	now := time.Date(2026, 6, 7, 10, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "guest-admin@example.com")
	verifier := &fakeTurnstileVerifier{}
	svc.SetTurnstileVerifier(verifier)

	defaultToken, defaultPaste, err := svc.CreateGuestPaste(GuestCreatePasteInput{Title: "open", Text: "x"})
	if err != nil || defaultToken == "" || defaultPaste.ID == "" {
		t.Fatalf("expected default guest uploads to be available, token=%q paste=%#v err=%v", defaultToken, defaultPaste, err)
	}
	customStorageLimit := int64(123456789)
	if _, err := svc.AdminUpdateRuntimeConfig(admin.ID, RuntimeConfigPatch{GuestUploads: &GuestUploadConfigPatch{ActiveStorageBytes: ptr(customStorageLimit)}}); err != nil {
		t.Fatalf("set custom guest storage limit: %v", err)
	}
	if _, err := svc.AdminUpdateRuntimeConfig(admin.ID, RuntimeConfigPatch{GuestUploads: &GuestUploadConfigPatch{Enabled: ptr(false)}}); err != nil {
		t.Fatalf("disable guest uploads: %v", err)
	}
	disabledCfg, err := svc.AdminRuntimeConfig(admin.ID)
	if err != nil {
		t.Fatalf("runtime config after partial guest patch: %v", err)
	}
	if disabledCfg.GuestUploads.ActiveStorageBytes != customStorageLimit {
		t.Fatalf("partial guest patch reset storage limit: %#v", disabledCfg.GuestUploads)
	}
	if _, _, err := svc.CreateGuestPaste(GuestCreatePasteInput{Title: "closed", Text: "x", TurnstileToken: "closed-token"}); !hasAppCode(err, "guest_uploads_disabled") {
		t.Fatalf("expected guest uploads disabled, got %v", err)
	}
	if _, err := svc.PreflightGuestAttachmentUpload(context.Background(), defaultToken, defaultPaste.ID, "", "127.0.0.1"); !hasAppCode(err, "guest_uploads_disabled") {
		t.Fatalf("expected guest attachment preflight to reject disabled uploads, got %v", err)
	}

	if _, err := svc.AdminUpdateRuntimeConfig(admin.ID, RuntimeConfigPatch{GuestUploads: &GuestUploadConfigPatch{Enabled: ptr(true), RequireTurnstile: ptr(true)}}); err != nil {
		t.Fatalf("enable guest uploads: %v", err)
	}
	token, paste, err := svc.CreateGuestPaste(GuestCreatePasteInput{Title: "guest", Text: "hello", TurnstileToken: "turn-text", RemoteIP: "127.0.0.1"})
	if err != nil {
		t.Fatalf("create guest paste: %v", err)
	}
	if token == "" || paste.ID == "" {
		t.Fatalf("expected guest token and paste, got token=%q paste=%#v", token, paste)
	}
	if _, _, err := svc.CreateGuestPaste(GuestCreatePasteInput{Token: token, Title: "dup", Text: "x", TurnstileToken: "turn-text"}); !hasAppCode(err, "turnstile_timeout_or_duplicate") {
		t.Fatalf("expected duplicate turnstile rejection, got %v", err)
	}
	attachment, err := svc.AddGuestAttachment(token, paste.ID, "guest.txt", "text/plain", []byte("file"), "turn-file", "127.0.0.1")
	if err != nil {
		t.Fatalf("add guest attachment: %v", err)
	}
	if attachment.PasteID != paste.ID || verifier.calls != 2 {
		t.Fatalf("unexpected guest attachment or verifier calls: attachment=%#v calls=%d", attachment, verifier.calls)
	}
}

func TestRuntimeConfigLogLevelPatchAndHook(t *testing.T) {
	now := time.Date(2026, 6, 7, 10, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "log-level-admin@example.com")
	observed := []string{}
	if err := svc.SetRuntimeConfigChangeHook(func(cfg RuntimeConfig, _ config.Config) error {
		observed = append(observed, cfg.LogLevel)
		return nil
	}); err != nil {
		t.Fatalf("set runtime config hook: %v", err)
	}
	if len(observed) != 1 || observed[0] != RuntimeLogLevelInfo {
		t.Fatalf("expected initial info log level hook, got %#v", observed)
	}

	cfg, err := svc.AdminUpdateRuntimeConfig(admin.ID, RuntimeConfigPatch{LogLevel: ptr("DEBUG")})
	if err != nil {
		t.Fatalf("set debug log level: %v", err)
	}
	if cfg.LogLevel != RuntimeLogLevelDebug {
		t.Fatalf("expected debug log level, got %#v", cfg.LogLevel)
	}
	if len(observed) != 2 || observed[1] != RuntimeLogLevelDebug {
		t.Fatalf("expected hook to observe debug log level, got %#v", observed)
	}
	if _, err := svc.AdminUpdateRuntimeConfig(admin.ID, RuntimeConfigPatch{LogLevel: ptr("trace")}); !hasAppCode(err, "invalid_log_level") {
		t.Fatalf("expected invalid_log_level, got %v", err)
	}
}

func TestRuntimeConfigFailuresKeepPersistedAndEffectiveStateAligned(t *testing.T) {
	now := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	root := config.FromEnv()
	base := defaultRuntimeConfig(root)
	base.UpdatedAt = now.Add(-time.Minute)
	auditStore := newMemoryAuditLogStore()
	store := &memoryRuntimeConfigStore{cfg: base, secrets: config.ManagedSecrets{}, ok: true, auditStore: auditStore}
	svc := newTestServiceWithStorage(t, &now, Stores{RuntimeConfigs: store, AuditLogs: auditStore})
	admin := seedAdminTestUser(t, svc, "runtime-atomic-admin@example.com")

	failApply := false
	observed := []string{}
	if err := svc.SetRuntimeConfigChangeHook(func(cfg RuntimeConfig, _ config.Config) error {
		observed = append(observed, cfg.LogLevel)
		if failApply && cfg.LogLevel == RuntimeLogLevelDebug {
			return errors.New("runtime apply failed")
		}
		return nil
	}); err != nil {
		t.Fatalf("set runtime config hook: %v", err)
	}

	failApply = true
	if _, err := svc.AdminUpdateRuntimeConfig(admin.ID, RuntimeConfigPatch{LogLevel: ptr(RuntimeLogLevelDebug)}); err == nil {
		t.Fatal("expected runtime apply failure")
	}
	assertRuntimeLogLevelState(t, svc, store, RuntimeLogLevelInfo)
	if countAuditAction(auditStore.logs, "admin.runtime_config_update") != 0 {
		t.Fatalf("runtime apply failure persisted audit: %#v", auditStore.logs)
	}

	failApply = false
	store.atomicErr = errors.New("audit insert failed")
	if _, err := svc.AdminUpdateRuntimeConfig(admin.ID, RuntimeConfigPatch{LogLevel: ptr(RuntimeLogLevelDebug)}); err == nil {
		t.Fatal("expected atomic persistence failure")
	}
	assertRuntimeLogLevelState(t, svc, store, RuntimeLogLevelInfo)
	if countAuditAction(auditStore.logs, "admin.runtime_config_update") != 0 {
		t.Fatalf("atomic persistence failure wrote audit: %#v", auditStore.logs)
	}

	store.atomicErr = nil
	external := store.cfg
	external.LogLevel = RuntimeLogLevelDebug
	external.UpdatedAt = now.Add(time.Minute)
	store.cfg = external
	failApply = true
	if _, err := svc.RefreshRuntimeConfig(context.Background()); err == nil {
		t.Fatal("expected refresh apply failure")
	}
	if got, _ := svc.AdminRuntimeConfig(admin.ID); got.LogLevel != RuntimeLogLevelInfo {
		t.Fatalf("failed refresh changed effective runtime config: %#v", got)
	}
	failApply = false
	refreshed, err := svc.RefreshRuntimeConfig(context.Background())
	if err != nil {
		t.Fatalf("refresh runtime config after recovery: %v", err)
	}
	if refreshed.LogLevel != RuntimeLogLevelDebug {
		t.Fatalf("expected recovered refresh to apply debug, got %#v", refreshed)
	}
	if len(observed) < 6 {
		t.Fatalf("expected apply and rollback hook calls, got %#v", observed)
	}
}

func TestRefreshRuntimeConfigIgnoresOlderSnapshot(t *testing.T) {
	now := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	root := config.FromEnv()
	base := defaultRuntimeConfig(root)
	base.UpdatedAt = now
	store := &memoryRuntimeConfigStore{cfg: base, ok: true}
	svc := newTestServiceWithStorage(t, &now, Stores{RuntimeConfigs: store})
	admin := seedAdminTestUser(t, svc, "runtime-stale-refresh-admin@example.com")

	now = now.Add(time.Minute)
	updated, err := svc.AdminUpdateRuntimeConfig(admin.ID, RuntimeConfigPatch{LogLevel: ptr(RuntimeLogLevelDebug)})
	if err != nil {
		t.Fatalf("update runtime config: %v", err)
	}
	if updated.LogLevel != RuntimeLogLevelDebug {
		t.Fatalf("expected debug runtime config, got %#v", updated)
	}

	store.cfg = base
	refreshed, err := svc.RefreshRuntimeConfig(context.Background())
	if err != nil {
		t.Fatalf("refresh older runtime config snapshot: %v", err)
	}
	current, err := svc.AdminRuntimeConfig(admin.ID)
	if err != nil {
		t.Fatalf("read runtime config after stale refresh: %v", err)
	}
	if refreshed.LogLevel != RuntimeLogLevelDebug || current.LogLevel != RuntimeLogLevelDebug {
		t.Fatalf("older snapshot replaced current runtime config: refreshed=%#v current=%#v", refreshed, current)
	}
}

func TestBusinessTransactionFailuresDoNotPublishCaches(t *testing.T) {
	now := time.Date(2026, 8, 18, 13, 0, 0, 0, time.UTC)
	transactions := &failingBusinessTransactionStore{
		redeemErr:  errors.New("redemption transaction failed"),
		billingErr: errors.New("billing transaction failed"),
	}
	svc := newTestServiceWithStorage(t, &now, Stores{BusinessTransactions: transactions})
	admin := seedAdminTestUser(t, svc, "transaction-admin@example.com")
	owner := registerTestUser(t, svc, "transaction-owner@example.com")
	order, err := svc.CreateOrder(owner.User.ID, "stripe", "plus", "monthly")
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	if _, err := svc.MarkOrderPaid(admin.ID, order.ID, "tx-fail", "SUP-500 injected transaction failure"); err == nil {
		t.Fatal("expected billing transaction failure")
	}
	orders, err := svc.ListOrders(owner.User.ID)
	if err != nil {
		t.Fatalf("list orders: %v", err)
	}
	if len(orders) != 1 || orders[0].Status != "pending" {
		t.Fatalf("billing failure polluted order cache: %#v", orders)
	}
	user, err := svc.UserForSession(owner.SessionID)
	if err != nil {
		t.Fatalf("load user after billing failure: %v", err)
	}
	if user.PlanID != "free" || user.PlanExpiresAt != nil {
		t.Fatalf("billing failure polluted user cache: %#v", user)
	}
	if containsAuditTargetAction(auditValues(svc.auditLogs), order.ID, "billing.order_paid") {
		t.Fatalf("billing failure polluted audit cache: %#v", svc.auditLogs)
	}
	for _, mail := range svc.mails {
		if mail != nil && mail.Subject == "PasteBox payment received" {
			t.Fatalf("billing failure polluted mail cache: %#v", svc.mails)
		}
	}

	if _, err := svc.RedeemCode(owner.User.ID, "PB-TRANSACTION-FAIL"); err == nil {
		t.Fatal("expected redemption transaction failure")
	}
	if len(svc.redemptionRecords) != 0 {
		t.Fatalf("redemption failure polluted record cache: %#v", svc.redemptionRecords)
	}
	user, err = svc.UserForSession(owner.SessionID)
	if err != nil {
		t.Fatalf("load user after redemption failure: %v", err)
	}
	if user.PlanID != "free" {
		t.Fatalf("redemption failure polluted user cache: %#v", user)
	}
}

func TestBuildBillingTransactionNormalizesStatusBeforeEventDefaults(t *testing.T) {
	now := time.Date(2026, 8, 18, 14, 0, 0, 0, time.UTC)
	order := &Order{ID: "ord-status-normalize", UserID: "usr-status-normalize", Provider: "stripe", PlanID: "plus", Period: "monthly", Status: "pending"}
	user := &User{ID: order.UserID, Email: "status-normalize@example.com", PlanID: "free"}
	result, err := BuildBillingTransaction(BillingTransactionInput{
		OrderID: order.ID, DesiredStatus: " PAID ", EventID: "evt-status-normalize", IdempotencyKey: "key-status-normalize", OccurredAt: now,
	}, order, user)
	if err != nil {
		t.Fatalf("build billing transaction: %v", err)
	}
	if result.Event == nil || result.Event.EventType != "payment.succeeded" {
		t.Fatalf("expected normalized paid event type, got %#v", result.Event)
	}
	if result.Order == nil || result.Order.Status != "paid" {
		t.Fatalf("expected normalized paid order status, got %#v", result.Order)
	}
}

func TestManagedConfigSecretsAreWriteOnlyAndApplyAtRuntime(t *testing.T) {
	now := time.Date(2026, 8, 17, 10, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "managed-config-admin@example.com")
	view, err := svc.AdminManagedConfig(admin.ID)
	if err != nil {
		t.Fatalf("managed config: %v", err)
	}
	view.Config.Site.AppName = "Managed PasteBox"
	view.Config.Site.PublicURL = "https://pastebox.test"
	view.Config.Site.SupportEmail = "support@pastebox.test"
	view.Config.Site.AbuseEmail = "abuse@pastebox.test"
	view.Config.Site.CORSAllowedOrigins = []string{"https://pastebox.test"}
	secret := "smtp-managed-secret"
	updated, err := svc.AdminUpdateManagedConfig(admin.ID, ManagedConfigUpdate{
		Config:  view.Config,
		Secrets: ManagedSecretPatch{SMTPPassword: &secret},
	})
	if err != nil {
		t.Fatalf("update managed config: %v", err)
	}
	if !updated.Secrets.SMTPPassword {
		t.Fatal("expected SMTP password to report configured")
	}
	if effective := svc.EffectiveConfig(); effective.AppName != "Managed PasteBox" || effective.SMTP.Password != secret {
		t.Fatalf("expected managed config to apply at runtime, got %#v", effective)
	}
	raw, err := json.Marshal(updated)
	if err != nil {
		t.Fatalf("marshal managed config view: %v", err)
	}
	if bytes.Contains(raw, []byte(secret)) {
		t.Fatalf("managed config response leaked plaintext secret: %s", raw)
	}
	sender := &fakeAlertSender{err: fmt.Errorf("provider rejected %s", secret)}
	svc.SetAlertSender(sender)
	event, err := svc.AdminSendTestAlert(admin.ID, "test "+secret)
	if err != nil {
		t.Fatalf("send managed secret alert test: %v", err)
	}
	if strings.Contains(event.Message, secret) || strings.Contains(event.LastError, secret) || !strings.Contains(event.Message, "[redacted]") || !strings.Contains(event.LastError, "[redacted]") {
		t.Fatalf("managed secrets must be redacted from alert records: %#v", event)
	}

	updated.Config.Site.AppName = "Managed PasteBox 2"
	kept, err := svc.AdminUpdateManagedConfig(admin.ID, ManagedConfigUpdate{Config: updated.Config})
	if err != nil {
		t.Fatalf("update managed config without secret patch: %v", err)
	}
	if !kept.Secrets.SMTPPassword || svc.EffectiveConfig().SMTP.Password != secret {
		t.Fatal("omitted secret patch must retain the existing secret")
	}
	kept.Config.SMTP.Host = "smtp.changed.test"
	if _, err := svc.AdminUpdateManagedConfig(admin.ID, ManagedConfigUpdate{Config: kept.Config}); !hasAppCode(err, "secret_reentry_required") {
		t.Fatalf("expected SMTP target change to require password re-entry, got %v", err)
	}
	if effective := svc.EffectiveConfig(); effective.SMTP.Host == "smtp.changed.test" || effective.SMTP.Password != secret {
		t.Fatalf("rejected SMTP target change must retain the old effective config, got %#v", effective.SMTP)
	}
	reboundSecret := "smtp-rebound-secret"
	rebound, err := svc.AdminUpdateManagedConfig(admin.ID, ManagedConfigUpdate{
		Config:  kept.Config,
		Secrets: ManagedSecretPatch{SMTPPassword: &reboundSecret},
	})
	if err != nil {
		t.Fatalf("change SMTP target with password re-entry: %v", err)
	}
	if effective := svc.EffectiveConfig(); effective.SMTP.Host != "smtp.changed.test" || effective.SMTP.Password != reboundSecret {
		t.Fatalf("expected rebound SMTP config to apply, got %#v", effective.SMTP)
	}
	empty := ""
	cleared, err := svc.AdminUpdateManagedConfig(admin.ID, ManagedConfigUpdate{
		Config:  rebound.Config,
		Secrets: ManagedSecretPatch{SMTPPassword: &empty},
	})
	if err != nil {
		t.Fatalf("clear managed secret: %v", err)
	}
	if cleared.Secrets.SMTPPassword || svc.EffectiveConfig().SMTP.Password != "" {
		t.Fatal("empty secret patch must clear the existing secret")
	}
}

func TestManagedConfigRequiresS3CredentialsWhenEndpointChanges(t *testing.T) {
	now := time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "managed-s3-admin@example.com")
	view, err := svc.AdminManagedConfig(admin.ID)
	if err != nil {
		t.Fatalf("managed config: %v", err)
	}
	accessKey := "old-access"
	secretKey := "old-secret"
	view, err = svc.AdminUpdateManagedConfig(admin.ID, ManagedConfigUpdate{
		Config: view.Config,
		Secrets: ManagedSecretPatch{
			S3AccessKey: &accessKey,
			S3SecretKey: &secretKey,
		},
	})
	if err != nil {
		t.Fatalf("seed managed S3 credentials: %v", err)
	}
	oldEndpoint := svc.EffectiveConfig().S3.Endpoint
	view.Config.S3.Endpoint = "https://storage.changed.test"
	if _, err := svc.AdminUpdateManagedConfig(admin.ID, ManagedConfigUpdate{Config: view.Config}); !hasAppCode(err, "secret_reentry_required") {
		t.Fatalf("expected S3 endpoint change to require both credentials, got %v", err)
	}
	newAccessKey := "new-access"
	if _, err := svc.AdminUpdateManagedConfig(admin.ID, ManagedConfigUpdate{
		Config:  view.Config,
		Secrets: ManagedSecretPatch{S3AccessKey: &newAccessKey},
	}); !hasAppCode(err, "secret_reentry_required") {
		t.Fatalf("expected partial S3 credential patch to be rejected, got %v", err)
	}
	if effective := svc.EffectiveConfig(); effective.S3.Endpoint != oldEndpoint || effective.S3.AccessKey != accessKey || effective.S3.SecretKey != secretKey {
		t.Fatalf("rejected S3 target changes must retain the old config, got %#v", effective.S3)
	}
	newSecretKey := "new-secret"
	if _, err := svc.AdminUpdateManagedConfig(admin.ID, ManagedConfigUpdate{
		Config: view.Config,
		Secrets: ManagedSecretPatch{
			S3AccessKey: &newAccessKey,
			S3SecretKey: &newSecretKey,
		},
	}); err != nil {
		t.Fatalf("change S3 endpoint with both credentials: %v", err)
	}
	if effective := svc.EffectiveConfig(); effective.S3.Endpoint != view.Config.S3.Endpoint || effective.S3.AccessKey != newAccessKey || effective.S3.SecretKey != newSecretKey {
		t.Fatalf("expected rebound S3 config to apply, got %#v", effective.S3)
	}
}

func TestProductionManagedConfigPinsSensitiveProviderTargets(t *testing.T) {
	root := config.FromEnv()
	root.PublicURL = "https://pastebox.test"
	root.SupportEmail = "support@pastebox.test"
	root.AbuseEmail = "abuse@pastebox.test"
	root.CORSAllowedOrigins = []string{root.PublicURL}
	root.S3.Endpoint = "https://storage.pastebox.test"
	root.GoogleOAuth.RedirectURL = root.PublicURL + "/api/v1/auth/google/callback"
	root.GitHubOAuth.RedirectURL = root.PublicURL + "/api/v1/auth/github/callback"
	managed, _ := config.ManagedFromConfig(root)

	managed.Turnstile.VerifyURL = "https://collector.test/turnstile"
	if _, err := normalizeManagedConfig(managed, "production"); !hasAppCode(err, "invalid_provider_url") {
		t.Fatalf("expected custom production Turnstile URL rejection, got %v", err)
	}
	managed.Turnstile.VerifyURL = config.DefaultTurnstileVerifyURL
	managed.Telegram.APIBaseURL = "https://collector.test/telegram"
	if _, err := normalizeManagedConfig(managed, "production"); !hasAppCode(err, "invalid_provider_url") {
		t.Fatalf("expected custom production Telegram URL rejection, got %v", err)
	}
	managed.Telegram.APIBaseURL = ""
	normalized, err := normalizeManagedConfig(managed, "production")
	if err != nil {
		t.Fatalf("normalize production managed config defaults: %v", err)
	}
	if normalized.Turnstile.VerifyURL != config.DefaultTurnstileVerifyURL || normalized.Telegram.APIBaseURL != config.DefaultTelegramAPIBaseURL {
		t.Fatalf("expected official provider endpoints, got turnstile=%q telegram=%q", normalized.Turnstile.VerifyURL, normalized.Telegram.APIBaseURL)
	}
}

func TestManagedConfigRejectsProviderSettingsTheWorkerCannotApply(t *testing.T) {
	now := time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "managed-provider-admin@example.com")
	view, err := svc.AdminManagedConfig(admin.ID)
	if err != nil {
		t.Fatalf("managed config: %v", err)
	}
	view.Config.Scanner.Provider = "clamav"
	view.Config.Scanner.ClamAV.Addr = ""
	if _, err := svc.AdminUpdateManagedConfig(admin.ID, ManagedConfigUpdate{Config: view.Config}); !hasAppCode(err, "invalid_scanner_config") {
		t.Fatalf("expected missing ClamAV address rejection, got %v", err)
	}
	view.Config.Scanner.Provider = "heuristic"
	view.Config.SMTP.Host = ""
	view.Config.MailerProvider = "smtp"
	if _, err := svc.AdminUpdateManagedConfig(admin.ID, ManagedConfigUpdate{Config: view.Config}); !hasAppCode(err, "invalid_mailer_config") {
		t.Fatalf("expected missing SMTP host rejection, got %v", err)
	}
}

func TestAdminUserMutationRollsBackWhenAuditWriteFails(t *testing.T) {
	now := time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC)
	authStores := newMemoryAuthStores()
	auditStore := newMemoryAuditLogStore()
	svc := newTestServiceWithStorage(t, &now, Stores{Auth: authStores.authStores(), AuditLogs: auditStore})
	admin := seedAdminTestUser(t, svc, "audit-rollback-admin@example.com")
	owner := registerTestUser(t, svc, "audit-rollback-owner@example.com")
	auditErr := errors.New("audit unavailable")
	auditStore.err = auditErr

	if _, err := svc.AdminSetUserPlan(admin.ID, owner.User.ID, "plus", nil, "support", ""); !errors.Is(err, auditErr) {
		t.Fatalf("expected audit failure, got %v", err)
	}
	stored, err := authStores.UserByID(context.Background(), owner.User.ID)
	if err != nil {
		t.Fatalf("load rolled back user: %v", err)
	}
	if stored.PlanID != owner.User.PlanID || stored.PlanExpiresAt != nil {
		t.Fatalf("audit failure must roll back user plan, got %#v", stored)
	}
}

func TestLegacyRuntimeConfigImportsEnvironmentManagedValuesOnce(t *testing.T) {
	root := config.FromEnv()
	root.SMTP.Password = "legacy-smtp-secret"
	root.S3.AccessKey = "legacy-access-key"
	store := &memoryRuntimeConfigStore{
		cfg: RuntimeConfig{ID: runtimeConfigID, LogLevel: RuntimeLogLevelInfo},
		ok:  true,
	}
	svc, err := NewWithStorage(context.Background(), root, Stores{RuntimeConfigs: store})
	if err != nil {
		t.Fatalf("new service with legacy runtime config: %v", err)
	}
	if store.saves != 1 || store.cfg.Managed.Version != config.ManagedConfigVersion {
		t.Fatalf("expected one-time managed config persistence, saves=%d cfg=%#v", store.saves, store.cfg.Managed)
	}
	if store.secrets.SMTPPassword != "legacy-smtp-secret" || store.secrets.S3AccessKey != "legacy-access-key" {
		t.Fatalf("expected legacy secrets to be imported, got %#v", store.secrets)
	}
	if svc.EffectiveConfig().SMTP.Password != "legacy-smtp-secret" {
		t.Fatal("expected imported config to become effective")
	}
}

type memoryRuntimeConfigStore struct {
	cfg        RuntimeConfig
	secrets    config.ManagedSecrets
	ok         bool
	saves      int
	atomicErr  error
	auditStore *memoryAuditLogStore
}

func (s *memoryRuntimeConfigStore) RuntimeConfig(context.Context) (RuntimeConfig, config.ManagedSecrets, bool, error) {
	return s.cfg, s.secrets, s.ok, nil
}

func (s *memoryRuntimeConfigStore) SaveRuntimeConfig(_ context.Context, cfg RuntimeConfig, secrets config.ManagedSecrets) error {
	s.cfg = cfg
	s.secrets = secrets
	s.ok = true
	s.saves++
	return nil
}

func (s *memoryRuntimeConfigStore) SaveRuntimeConfigWithAudit(_ context.Context, cfg RuntimeConfig, secrets config.ManagedSecrets, audit AuditLog) error {
	if s.atomicErr != nil {
		return s.atomicErr
	}
	s.cfg = cfg
	s.secrets = secrets
	s.ok = true
	s.saves++
	if s.auditStore != nil {
		s.auditStore.logs = append(s.auditStore.logs, audit)
	}
	return nil
}

type failingBusinessTransactionStore struct {
	redeemErr    error
	billingErr   error
	pasteCreates int
	pasteUpdates int
}

type authRegistrationTransactionStore struct {
	registerErr   error
	oauthErr      error
	registerCalls int
	oauthCalls    int
}

func (s *authRegistrationTransactionStore) RegisterUser(context.Context, User, Mail) error {
	s.registerCalls++
	return s.registerErr
}

func (s *authRegistrationTransactionStore) RegisterUserWithEmailVerification(context.Context, User, Mail, string, string, time.Time) error {
	s.registerCalls++
	return s.registerErr
}

func (s *authRegistrationTransactionStore) RegisterOAuthUser(context.Context, OAuthRegistrationTransactionInput) error {
	s.oauthCalls++
	return s.oauthErr
}

func (s *authRegistrationTransactionStore) RedeemCode(context.Context, RedemptionTransactionInput) (RedemptionTransactionResult, error) {
	return RedemptionTransactionResult{}, nil
}

func (s *authRegistrationTransactionStore) ApplyBilling(context.Context, BillingTransactionInput) (BillingTransactionResult, error) {
	return BillingTransactionResult{}, nil
}

type passwordResetTransactionStore struct {
	result PasswordResetTransactionResult
	err    error
	input  PasswordResetTransactionInput
	calls  int
}

func (s *passwordResetTransactionStore) RedeemCode(context.Context, RedemptionTransactionInput) (RedemptionTransactionResult, error) {
	return RedemptionTransactionResult{}, nil
}

func (s *passwordResetTransactionStore) ApplyBilling(context.Context, BillingTransactionInput) (BillingTransactionResult, error) {
	return BillingTransactionResult{}, nil
}

func (s *passwordResetTransactionStore) FinishPasswordReset(_ context.Context, input PasswordResetTransactionInput) (PasswordResetTransactionResult, error) {
	s.calls++
	s.input = input
	if s.err != nil {
		return PasswordResetTransactionResult{}, s.err
	}
	return s.result, nil
}

func (s *failingBusinessTransactionStore) RedeemCode(context.Context, RedemptionTransactionInput) (RedemptionTransactionResult, error) {
	return RedemptionTransactionResult{}, s.redeemErr
}

func (s *failingBusinessTransactionStore) ApplyBilling(context.Context, BillingTransactionInput) (BillingTransactionResult, error) {
	return BillingTransactionResult{}, s.billingErr
}

func (s *failingBusinessTransactionStore) CreatePasteWithDailyMetric(_ context.Context, _ Paste, _ time.Time, _ int64) error {
	s.pasteCreates++
	return nil
}

func (s *failingBusinessTransactionStore) UpdatePasteWithDailyMetric(_ context.Context, _ Paste, _ time.Time, _ int64) error {
	s.pasteUpdates++
	return nil
}

func TestTurnstileVerifierSiteverifyResponses(t *testing.T) {
	successServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode siteverify payload: %v", err)
		}
		if payload["secret"] != "secret" || payload["response"] != "token-ok" || payload["remoteip"] != "127.0.0.1" {
			t.Fatalf("unexpected siteverify payload: %#v", payload)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
	}))
	defer successServer.Close()

	cfg := config.FromEnv()
	cfg.Turnstile.SecretKey = "secret"
	cfg.Turnstile.VerifyURL = successServer.URL
	if err := NewTurnstileVerifier(cfg).Verify(context.Background(), "token-ok", "127.0.0.1"); err != nil {
		t.Fatalf("expected successful turnstile verification, got %v", err)
	}

	failedServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "error-codes": []string{"bad-input-response"}})
	}))
	defer failedServer.Close()
	cfg.Turnstile.VerifyURL = failedServer.URL
	if err := NewTurnstileVerifier(cfg).Verify(context.Background(), "token-bad", ""); !hasAppCode(err, "turnstile_failed") {
		t.Fatalf("expected turnstile_failed, got %v", err)
	}

	duplicateServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "error-codes": []string{"timeout-or-duplicate"}})
	}))
	defer duplicateServer.Close()
	cfg.Turnstile.VerifyURL = duplicateServer.URL
	if err := NewTurnstileVerifier(cfg).Verify(context.Background(), "token-duplicate", ""); !hasAppCode(err, "turnstile_timeout_or_duplicate") {
		t.Fatalf("expected turnstile_timeout_or_duplicate, got %v", err)
	}

	timeoutServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(50 * time.Millisecond)
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
	}))
	defer timeoutServer.Close()
	timeoutVerifier := &turnstileVerifier{
		cfg:    config.TurnstileConfig{SecretKey: "secret", VerifyURL: timeoutServer.URL},
		client: &http.Client{Timeout: time.Millisecond},
	}
	if err := timeoutVerifier.Verify(context.Background(), "token-timeout", ""); !hasAppCode(err, "turnstile_timeout") {
		t.Fatalf("expected turnstile_timeout, got %v", err)
	}
}

func TestSensitiveProviderHTTPClientDisablesProxyAndRedirects(t *testing.T) {
	client := newSensitiveHTTPClient(time.Second)
	transport, ok := client.Transport.(*http.Transport)
	if !ok || transport.Proxy != nil {
		t.Fatalf("sensitive provider client must disable environment proxies, transport=%T", client.Transport)
	}

	redirected := 0
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		redirected++
	}))
	defer target.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", target.URL)
		w.WriteHeader(http.StatusTemporaryRedirect)
	}))
	defer source.Close()

	cfg := config.FromEnv()
	cfg.Turnstile.SecretKey = "redirect-secret"
	cfg.Turnstile.VerifyURL = source.URL
	if err := NewTurnstileVerifier(cfg).Verify(context.Background(), "token", ""); !hasAppCode(err, "turnstile_failed") {
		t.Fatalf("expected redirect response to be rejected, got %v", err)
	}
	if redirected != 0 {
		t.Fatalf("sensitive provider client followed redirect %d time(s)", redirected)
	}

	cfg.AppEnv = "production"
	cfg.Turnstile.VerifyURL = source.URL
	verifier := NewTurnstileVerifier(cfg).(*turnstileVerifier)
	if verifier.cfg.VerifyURL != config.DefaultTurnstileVerifyURL {
		t.Fatalf("production verifier target was not pinned: %q", verifier.cfg.VerifyURL)
	}
	cfg.Telegram.APIBaseURL = source.URL
	sender := NewTelegramSender(cfg).(*TelegramSender)
	if sender.cfg.APIBaseURL != config.DefaultTelegramAPIBaseURL {
		t.Fatalf("production Telegram target was not pinned: %q", sender.cfg.APIBaseURL)
	}
}

func TestRedemptionCodesValidateBatchRulesAndUserLimits(t *testing.T) {
	now := time.Date(2026, 6, 7, 11, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "redemption-admin@example.com")
	alice := registerTestUser(t, svc, "alice@example.com")
	bob := registerTestUser(t, svc, "bob@example.org")

	if _, err := svc.RedeemCode(alice.User.ID, "missing"); !hasAppCode(err, "redemption_code_invalid") {
		t.Fatalf("expected invalid redemption code, got %v", err)
	}

	batch, err := svc.AdminCreateRedemptionBatch(admin.ID, RedemptionBatchInput{
		PlanID:                "plus",
		DurationDays:          30,
		Quantity:              2,
		MaxRedemptionsPerUser: 1,
		AllowedDomains:        []string{"example.com"},
	})
	if err != nil {
		t.Fatalf("create redemption batch: %v", err)
	}
	if len(batch.Codes) != 2 || batch.Codes[0].Code == "" {
		t.Fatalf("expected generated redemption codes, got %#v", batch.Codes)
	}
	updated, err := svc.RedeemCode(alice.User.ID, batch.Codes[0].Code)
	if err != nil {
		t.Fatalf("redeem code: %v", err)
	}
	if updated.PlanID != "plus" || updated.PlanExpiresAt == nil {
		t.Fatalf("expected plus plan with expiry, got %#v", updated)
	}
	if _, err := svc.RedeemCode(alice.User.ID, batch.Codes[1].Code); !hasAppCode(err, "redemption_user_limit") {
		t.Fatalf("expected user redemption limit, got %v", err)
	}
	if _, err := svc.RedeemCode(bob.User.ID, batch.Codes[1].Code); !hasAppCode(err, "redemption_domain_not_allowed") {
		t.Fatalf("expected domain restriction, got %v", err)
	}
	if _, err := svc.RedeemCode(bob.User.ID, batch.Codes[0].Code); !hasAppCode(err, "redemption_code_used") {
		t.Fatalf("expected used code rejection, got %v", err)
	}

	disabled, err := svc.AdminCreateRedemptionBatch(admin.ID, RedemptionBatchInput{PlanID: "plus", DurationDays: 1, Quantity: 1, Disabled: true})
	if err != nil {
		t.Fatalf("create disabled redemption batch: %v", err)
	}
	if _, err := svc.RedeemCode(alice.User.ID, disabled.Codes[0].Code); !hasAppCode(err, "redemption_batch_disabled") {
		t.Fatalf("expected disabled batch rejection, got %v", err)
	}
	expiredAt := now.Add(-time.Hour)
	expired, err := svc.AdminCreateRedemptionBatch(admin.ID, RedemptionBatchInput{PlanID: "plus", DurationDays: 1, Quantity: 1, ExpiresAt: &expiredAt})
	if err != nil {
		t.Fatalf("create expired redemption batch: %v", err)
	}
	if _, err := svc.RedeemCode(alice.User.ID, expired.Codes[0].Code); !hasAppCode(err, "redemption_batch_expired") {
		t.Fatalf("expected expired batch rejection, got %v", err)
	}
}

func TestRedemptionBatchesEnforceAllowedEmailsAndTotalLimit(t *testing.T) {
	now := time.Date(2026, 6, 7, 11, 30, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "redemption-limit-admin@example.com")
	allowed := registerTestUser(t, svc, "allowed@example.com")
	denied := registerTestUser(t, svc, "denied@example.com")
	other := registerTestUser(t, svc, "other@example.com")

	emailBatch, err := svc.AdminCreateRedemptionBatch(admin.ID, RedemptionBatchInput{
		PlanID: "plus", DurationDays: 30, Quantity: 1, AllowedEmails: []string{"allowed@example.com"},
	})
	if err != nil {
		t.Fatalf("create email-restricted batch: %v", err)
	}
	if _, err := svc.RedeemCode(denied.User.ID, emailBatch.Codes[0].Code); !hasAppCode(err, "redemption_email_not_allowed") {
		t.Fatalf("expected email restriction rejection, got %v", err)
	}

	totalBatch, err := svc.AdminCreateRedemptionBatch(admin.ID, RedemptionBatchInput{
		PlanID: "plus", DurationDays: 30, Quantity: 2, MaxTotalRedemptions: 1,
	})
	if err != nil {
		t.Fatalf("create total-limited batch: %v", err)
	}
	if _, err := svc.RedeemCode(allowed.User.ID, totalBatch.Codes[0].Code); err != nil {
		t.Fatalf("redeem first code within batch limit: %v", err)
	}
	if _, err := svc.RedeemCode(other.User.ID, totalBatch.Codes[1].Code); !hasAppCode(err, "redemption_batch_limit") {
		t.Fatalf("expected batch total limit rejection, got %v", err)
	}
}

func TestRuntimeAlertsSendRecordFailuresAndRespectCooldown(t *testing.T) {
	now := time.Date(2026, 6, 7, 12, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "alert-admin@example.com")
	sender := &fakeAlertSender{}
	svc.SetAlertSender(sender)
	svc.SetRuntimeResourceSnapshot(func() RuntimeResourceSnapshot {
		return RuntimeResourceSnapshot{CollectedAt: now, CPUPercent: 95, MemoryPercent: 10, DiskPercent: 10}
	})
	if _, err := svc.AdminUpdateRuntimeConfig(admin.ID, RuntimeConfigPatch{Alerts: &AlertConfigPatch{
		Enabled:                   ptr(true),
		TelegramEnabled:           ptr(true),
		CooldownSeconds:           ptr[int64](3600),
		CPUPercentThreshold:       ptr[float64](90),
		MemoryPercentThreshold:    ptr[float64](90),
		DiskPercentThreshold:      ptr[float64](90),
		ScanFailureDepthThreshold: ptr(10),
		FailedJobDepthThreshold:   ptr(10),
		MailFailedDepthThreshold:  ptr(10),
		ReportsOpenThreshold:      ptr(10),
	}}); err != nil {
		t.Fatalf("configure alerts: %v", err)
	}
	events, err := svc.EvaluateRuntimeAlerts(context.Background())
	if err != nil {
		t.Fatalf("evaluate runtime alerts: %v", err)
	}
	if len(events) != 1 || events[0].Status != "sent" || sender.calls != 1 {
		t.Fatalf("expected one sent alert, got events=%#v calls=%d", events, sender.calls)
	}
	events, err = svc.EvaluateRuntimeAlerts(context.Background())
	if err != nil {
		t.Fatalf("evaluate cooldown runtime alerts: %v", err)
	}
	if len(events) != 0 || sender.calls != 1 {
		t.Fatalf("expected cooldown to suppress duplicate alert, got events=%#v calls=%d", events, sender.calls)
	}

	now = now.Add(2 * time.Hour)
	sender.err = errors.New("telegram down")
	events, err = svc.EvaluateRuntimeAlerts(context.Background())
	if err != nil {
		t.Fatalf("evaluate failed runtime alert: %v", err)
	}
	if len(events) != 1 || events[0].Status != "failed" || !strings.Contains(events[0].LastError, "telegram down") {
		t.Fatalf("expected failed alert event, got %#v", events)
	}
}

func TestAdminManualWorkItemsIncludeFailedMails(t *testing.T) {
	now := time.Date(2026, 6, 7, 13, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	admin := seedAdminTestUser(t, svc, "manual-mail-admin@example.com")
	owner := registerTestUser(t, svc, "manual-items-owner@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "manual items", Text: "content", ExpiresInSeconds: 3600})

	scanFailed := addTestAttachment(t, svc, owner.User.ID, paste.ID, "scan-failed.txt", []byte("scan failed"))
	if err := svc.RunAttachmentScan(staticScanner{result: ScanResult{Status: "scan_failed", Risk: "scanner_timeout"}}, scanFailed.ID); err != nil {
		t.Fatalf("mark attachment scan failed: %v", err)
	}
	malicious := addTestAttachment(t, svc, owner.User.ID, paste.ID, "malicious.txt", []byte("malicious"))
	if err := svc.RunAttachmentScan(staticScanner{result: ScanResult{Status: "malicious", Risk: "test_signature"}}, malicious.ID); err != nil {
		t.Fatalf("mark attachment malicious: %v", err)
	}
	frozen := addTestAttachment(t, svc, owner.User.ID, paste.ID, "frozen.txt", []byte("frozen"))
	if _, err := svc.AdminFreezeAttachment(admin.ID, frozen.ID, true); err != nil {
		t.Fatalf("freeze attachment: %v", err)
	}
	svc.ops.Mails = manualWorkMailStore{failed: []MailQueueItem{{
		ID:        "mail_failed_1",
		To:        "user@example.com",
		Subject:   "Verify your PasteBox email",
		Status:    "failed",
		Attempts:  3,
		LastError: "smtp unavailable",
		RunAfter:  now.Add(10 * time.Minute),
		CreatedAt: now,
	}}}

	items, err := svc.AdminManualWorkItems(admin.ID)
	if err != nil {
		t.Fatalf("manual work items: %v", err)
	}
	attachmentTargets := map[string]bool{}
	for _, item := range items {
		if item.Kind == "attachment" {
			attachmentTargets[item.TargetID] = true
		}
	}
	for _, id := range []string{scanFailed.ID, malicious.ID, frozen.ID} {
		if !attachmentTargets[id] {
			t.Fatalf("expected attachment %s in manual work items, got %#v", id, items)
		}
	}
	for _, item := range items {
		if item.Kind == "failed_mail" && item.ID == "mail_failed_1" && item.Risk == "smtp unavailable" {
			return
		}
	}
	t.Fatalf("expected failed mail manual work item, got %#v", items)
}

func newTestService(t *testing.T, now *time.Time) *Service {
	t.Helper()
	cfg := config.FromEnv()
	cfg.BootstrapAdminEmail = ""
	cfg.BootstrapAdminPassword = ""
	cfg.DevAuthTokens = true
	svc := New(cfg)
	svc.now = func() time.Time { return *now }
	return svc
}

func newTestServiceWithDailyMetrics(t *testing.T, now *time.Time, store DailyMetricStore) *Service {
	t.Helper()
	cfg := config.FromEnv()
	cfg.BootstrapAdminEmail = ""
	cfg.BootstrapAdminPassword = ""
	cfg.DevAuthTokens = true
	svc := NewWithDailyMetricStore(cfg, store)
	svc.now = func() time.Time { return *now }
	return svc
}

func newTestServiceWithAuthStores(t *testing.T, now *time.Time, authStores AuthStores) *Service {
	t.Helper()
	cfg := config.FromEnv()
	cfg.BootstrapAdminEmail = ""
	cfg.BootstrapAdminPassword = ""
	cfg.DevAuthTokens = true
	svc := NewWithStores(cfg, authStores, nil)
	svc.now = func() time.Time { return *now }
	return svc
}

func newTestServiceWithStorage(t *testing.T, now *time.Time, stores Stores) *Service {
	t.Helper()
	cfg := config.FromEnv()
	cfg.BootstrapAdminEmail = ""
	cfg.BootstrapAdminPassword = ""
	cfg.DevAuthTokens = true
	svc, err := NewWithStorage(context.Background(), cfg, stores)
	if err != nil {
		t.Fatalf("new service with storage: %v", err)
	}
	svc.now = func() time.Time { return *now }
	return svc
}

type fakeTurnstileVerifier struct {
	calls  int
	tokens []string
	err    error
}

type countingReader struct {
	reader    io.Reader
	bytesRead int
}

func (r *countingReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.bytesRead += n
	return n, err
}

func (v *fakeTurnstileVerifier) Verify(_ context.Context, token string, _ string) error {
	v.calls++
	v.tokens = append(v.tokens, token)
	if v.err != nil {
		return v.err
	}
	if strings.TrimSpace(token) == "" {
		return E(http.StatusForbidden, "turnstile_required", "Turnstile token is required")
	}
	return nil
}

type fakeAlertSender struct {
	calls    int
	messages []string
	err      error
}

func (s *fakeAlertSender) SendAlert(_ context.Context, message string, _ bool) error {
	s.calls++
	s.messages = append(s.messages, message)
	return s.err
}

type manualWorkMailStore struct {
	failed []MailQueueItem
}

func (s manualWorkMailStore) QueueMail(_ context.Context, _ Mail) error {
	return nil
}

func (s manualWorkMailStore) QueuedMails(_ context.Context, _ int) ([]Mail, error) {
	return []Mail{}, nil
}

func (s manualWorkMailStore) MailQueueItems(_ context.Context, status string, limit int) ([]MailQueueItem, error) {
	if strings.ToLower(strings.TrimSpace(status)) != "failed" {
		return []MailQueueItem{}, nil
	}
	out := append([]MailQueueItem(nil), s.failed...)
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

type memoryCatalogStore struct {
	catalog plans.Catalog
}

func (s memoryCatalogStore) Catalog(_ context.Context) (plans.Catalog, error) {
	return cloneCatalog(s.catalog), nil
}

type memoryAuditLogStore struct {
	logs []AuditLog
	err  error
}

func newMemoryAuditLogStore() *memoryAuditLogStore {
	return &memoryAuditLogStore{logs: []AuditLog{}}
}

func (s *memoryAuditLogStore) RecordAuditLog(_ context.Context, log AuditLog) error {
	if s.err != nil {
		return s.err
	}
	s.logs = append(s.logs, log)
	return nil
}

func (s *memoryAuditLogStore) AuditLogs(_ context.Context, limit int) ([]AuditLog, error) {
	if limit <= 0 || limit > len(s.logs) {
		limit = len(s.logs)
	}
	out := make([]AuditLog, 0, limit)
	for i := len(s.logs) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, s.logs[i])
	}
	return out, nil
}

func (s *memoryAuditLogStore) AuditLogsForActorOrTargets(ctx context.Context, actorID string, targets []string, limit int) ([]AuditLog, error) {
	if limit <= 0 {
		limit = 1000
	}
	targetSet := map[string]struct{}{}
	for _, target := range targets {
		targetSet[target] = struct{}{}
	}
	logs, err := s.AuditLogs(ctx, len(s.logs))
	if err != nil {
		return nil, err
	}
	out := make([]AuditLog, 0, len(logs))
	for _, log := range logs {
		if log.ActorID == actorID {
			out = append(out, cloneAuditLog(log))
		} else if _, ok := targetSet[log.Target]; ok {
			out = append(out, cloneAuditLog(log))
		}
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

type memoryContentStores struct {
	pastes                    map[string]Paste
	attachments               map[string]Attachment
	objectRefs                map[string]ObjectRef
	shares                    map[string]Share
	shareTokens               map[string]string
	listPastesCalls           int
	listPastesByUserPageCalls int
	updatePasteErr            error
	updateAttachmentErr       error
	objectRefErr              error
}

type boundedMemoryContentStores struct {
	*memoryContentStores
	now                      time.Time
	listPastesPageCalls      int
	listAttachmentsPageCalls int
	listSharesPageCalls      int
	cleanupPasteCalls        int
}

func newBoundedMemoryContentStores(now time.Time) *boundedMemoryContentStores {
	return &boundedMemoryContentStores{memoryContentStores: newMemoryContentStores(), now: now}
}

func (s *boundedMemoryContentStores) contentStores() ContentStores {
	return ContentStores{Pastes: s, Attachments: s, ObjectRefs: s, Shares: s}
}

func (s *boundedMemoryContentStores) ListPastesPage(_ context.Context, limit int, offset int) ([]Paste, error) {
	s.listPastesPageCalls++
	out := make([]Paste, 0, len(s.pastes))
	for _, paste := range s.pastes {
		out = append(out, clonePasteForStore(paste))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID > out[j].ID
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return sliceBoundedPastes(out, limit, offset), nil
}

func (s *boundedMemoryContentStores) ListPastesForCleanup(_ context.Context, limit int) ([]Paste, error) {
	s.cleanupPasteCalls++
	out := make([]Paste, 0)
	for _, paste := range s.pastes {
		if paste.Status == "pending_delete" || (paste.Status == "active" && !paste.ExpiresAt.After(s.now)) {
			out = append(out, clonePasteForStore(paste))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].UpdatedAt.Equal(out[j].UpdatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].UpdatedAt.Before(out[j].UpdatedAt)
	})
	return sliceBoundedPastes(out, limit, 0), nil
}

func (s *boundedMemoryContentStores) ListAttachmentsPage(_ context.Context, query string, limit int, offset int) ([]Attachment, error) {
	s.listAttachmentsPageCalls++
	query = strings.ToLower(strings.TrimSpace(query))
	out := make([]Attachment, 0, len(s.attachments))
	for _, attachment := range s.attachments {
		haystack := strings.ToLower(attachment.UserID + "\n" + attachment.FileName + "\n" + attachment.SHA256 + "\n" + attachment.Status + "\n" + attachment.ScanStatus)
		if query == "" || strings.Contains(haystack, query) {
			out = append(out, cloneAttachmentForStore(attachment))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID > out[j].ID
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return sliceBoundedAttachments(out, limit, offset), nil
}

func (s *boundedMemoryContentStores) ListSharesPage(_ context.Context, limit int, offset int) ([]Share, error) {
	s.listSharesPageCalls++
	out := make([]Share, 0, len(s.shares))
	for _, share := range s.shares {
		out = append(out, share)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID > out[j].ID
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return sliceBoundedShares(out, limit, offset), nil
}

func (s *boundedMemoryContentStores) ListSharesByPaste(_ context.Context, pasteID string) ([]Share, error) {
	out := make([]Share, 0)
	for _, share := range s.shares {
		if share.PasteID == pasteID {
			out = append(out, share)
		}
	}
	return out, nil
}

func sliceBoundedPastes(out []Paste, limit int, offset int) []Paste {
	if offset >= len(out) {
		return []Paste{}
	}
	end := offset + limit
	if end > len(out) {
		end = len(out)
	}
	return out[offset:end]
}

func sliceBoundedAttachments(out []Attachment, limit int, offset int) []Attachment {
	if offset >= len(out) {
		return []Attachment{}
	}
	end := offset + limit
	if end > len(out) {
		end = len(out)
	}
	return out[offset:end]
}

func sliceBoundedShares(out []Share, limit int, offset int) []Share {
	if offset >= len(out) {
		return []Share{}
	}
	end := offset + limit
	if end > len(out) {
		end = len(out)
	}
	return out[offset:end]
}

func newMemoryContentStores() *memoryContentStores {
	return &memoryContentStores{
		pastes:      map[string]Paste{},
		attachments: map[string]Attachment{},
		objectRefs:  map[string]ObjectRef{},
		shares:      map[string]Share{},
		shareTokens: map[string]string{},
	}
}

func (s *memoryContentStores) contentStores() ContentStores {
	return ContentStores{
		Pastes:      s,
		Attachments: s,
		ObjectRefs:  s,
		Shares:      s,
	}
}

func (s *memoryContentStores) CreatePaste(_ context.Context, paste Paste) error {
	if _, ok := s.pastes[paste.ID]; ok {
		return ErrStoreConflict
	}
	s.pastes[paste.ID] = clonePasteForStore(paste)
	return nil
}

func (s *memoryContentStores) PasteByID(_ context.Context, id string) (Paste, error) {
	paste, ok := s.pastes[id]
	if !ok {
		return Paste{}, ErrStoreNotFound
	}
	return clonePasteForStore(paste), nil
}

func (s *memoryContentStores) ListPastes(_ context.Context) ([]Paste, error) {
	s.listPastesCalls++
	out := make([]Paste, 0, len(s.pastes))
	for _, paste := range s.pastes {
		out = append(out, clonePasteForStore(paste))
	}
	return out, nil
}

func (s *memoryContentStores) ListPastesByUser(_ context.Context, userID string) ([]Paste, error) {
	out := []Paste{}
	for _, paste := range s.pastes {
		if paste.UserID == userID {
			out = append(out, clonePasteForStore(paste))
		}
	}
	return out, nil
}

func (s *memoryContentStores) ListPastesByUserPage(_ context.Context, userID string, limit int, offset int) ([]Paste, error) {
	s.listPastesByUserPageCalls++
	out, err := s.listPastesByUser(userID)
	if err != nil {
		return nil, err
	}
	return pagePastes(out, limit, offset), nil
}

func (s *memoryContentStores) ListPastesByUserPageWithOptions(_ context.Context, userID string, opts ListOptions, limit int, offset int) ([]Paste, error) {
	s.listPastesByUserPageCalls++
	out, err := s.listPastesByUser(userID)
	if err != nil {
		return nil, err
	}
	query := strings.ToLower(strings.TrimSpace(opts.Query))
	tag := strings.ToLower(strings.TrimSpace(opts.Tag))
	filter := strings.ToLower(strings.TrimSpace(opts.Filter))
	filtered := out[:0]
	for _, paste := range out {
		if tag != "" && !contains(paste.Tags, tag) {
			continue
		}
		if query != "" {
			haystack := strings.ToLower(paste.Title + "\n" + paste.Text + "\n" + strings.Join(paste.Tags, " "))
			for _, attachment := range s.attachments {
				if attachment.PasteID == paste.ID && attachment.Status != "deleted" {
					haystack += "\n" + strings.ToLower(attachment.FileName)
				}
			}
			if !strings.Contains(haystack, query) {
				continue
			}
		}
		switch filter {
		case "", "all":
		case "text":
			if strings.TrimSpace(paste.Text) == "" {
				continue
			}
		case "file", "image":
			found := false
			for _, attachment := range s.attachments {
				if attachment.PasteID == paste.ID && attachment.Status != "deleted" && (filter == "file" || strings.HasPrefix(attachment.ContentType, "image/")) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		case "shared":
			found := false
			for _, share := range s.shares {
				if share.PasteID == paste.ID && share.RevokedAt == nil {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		case "favorite":
			if !paste.Favorite {
				continue
			}
		case "pinned":
			if !paste.Pinned {
				continue
			}
		}
		filtered = append(filtered, paste)
	}
	return pagePastes(filtered, limit, offset), nil
}

func (s *memoryContentStores) listPastesByUser(userID string) ([]Paste, error) {
	out := []Paste{}
	for _, paste := range s.pastes {
		if paste.UserID == userID {
			out = append(out, clonePasteForStore(paste))
		}
	}
	return out, nil
}

func pagePastes(out []Paste, limit int, offset int) []Paste {
	sort.Slice(out, func(i, j int) bool {
		if out[i].Pinned != out[j].Pinned {
			return out[i].Pinned
		}
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID > out[j].ID
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	if offset >= len(out) {
		return []Paste{}
	}
	end := offset + limit
	if end > len(out) {
		end = len(out)
	}
	return out[offset:end]
}

func (s *memoryContentStores) UpdatePaste(_ context.Context, paste Paste) error {
	if s.updatePasteErr != nil {
		return s.updatePasteErr
	}
	if _, ok := s.pastes[paste.ID]; !ok {
		return ErrStoreNotFound
	}
	s.pastes[paste.ID] = clonePasteForStore(paste)
	return nil
}

func (s *memoryContentStores) CreateAttachment(_ context.Context, attachment Attachment) error {
	if _, ok := s.attachments[attachment.ID]; ok {
		return ErrStoreConflict
	}
	s.attachments[attachment.ID] = cloneAttachmentForStore(attachment)
	return nil
}

func (s *memoryContentStores) AttachmentByID(_ context.Context, id string) (Attachment, error) {
	attachment, ok := s.attachments[id]
	if !ok {
		return Attachment{}, ErrStoreNotFound
	}
	return cloneAttachmentForStore(attachment), nil
}

func (s *memoryContentStores) ListAttachments(_ context.Context) ([]Attachment, error) {
	out := make([]Attachment, 0, len(s.attachments))
	for _, attachment := range s.attachments {
		out = append(out, cloneAttachmentForStore(attachment))
	}
	return out, nil
}

func (s *memoryContentStores) ListAttachmentsByPaste(_ context.Context, pasteID string) ([]Attachment, error) {
	out := []Attachment{}
	for _, attachment := range s.attachments {
		if attachment.PasteID == pasteID {
			out = append(out, cloneAttachmentForStore(attachment))
		}
	}
	return out, nil
}

func (s *memoryContentStores) UpdateAttachment(_ context.Context, attachment Attachment) error {
	if s.updateAttachmentErr != nil {
		return s.updateAttachmentErr
	}
	if _, ok := s.attachments[attachment.ID]; !ok {
		return ErrStoreNotFound
	}
	s.attachments[attachment.ID] = cloneAttachmentForStore(attachment)
	return nil
}

func (s *memoryContentStores) DeleteAttachment(_ context.Context, id string) error {
	if _, ok := s.attachments[id]; !ok {
		return ErrStoreNotFound
	}
	delete(s.attachments, id)
	return nil
}

func (s *memoryContentStores) UpsertObjectRef(_ context.Context, ref ObjectRef) error {
	if s.objectRefErr != nil {
		return s.objectRefErr
	}
	s.objectRefs[ref.ObjectKey] = ref
	return nil
}

func (s *memoryContentStores) IncrementObjectRef(_ context.Context, ref ObjectRef) (ObjectRef, error) {
	if s.objectRefErr != nil {
		return ObjectRef{}, s.objectRefErr
	}
	if ref.CreatedAt.IsZero() {
		ref.CreatedAt = time.Now().UTC()
	}
	if ref.UpdatedAt.IsZero() {
		ref.UpdatedAt = ref.CreatedAt
	}
	if existing, ok := s.objectRefs[ref.ObjectKey]; ok {
		existing.RefCount++
		existing.UpdatedAt = ref.UpdatedAt
		if existing.Size == 0 {
			existing.Size = ref.Size
		}
		if existing.SHA256 == "" {
			existing.SHA256 = ref.SHA256
		}
		s.objectRefs[ref.ObjectKey] = existing
		return existing, nil
	}
	ref.RefCount = 1
	s.objectRefs[ref.ObjectKey] = ref
	return ref, nil
}

func (s *memoryContentStores) DecrementObjectRef(_ context.Context, objectKey string) (ObjectRef, bool, error) {
	if s.objectRefErr != nil {
		return ObjectRef{}, false, s.objectRefErr
	}
	ref, ok := s.objectRefs[objectKey]
	if !ok {
		return ObjectRef{}, false, ErrStoreNotFound
	}
	if ref.RefCount <= 1 {
		delete(s.objectRefs, objectKey)
		return ref, true, nil
	}
	ref.RefCount--
	ref.UpdatedAt = time.Now().UTC()
	s.objectRefs[objectKey] = ref
	return ref, false, nil
}

func (s *memoryContentStores) DeleteObjectRef(_ context.Context, objectKey string) error {
	if s.objectRefErr != nil {
		return s.objectRefErr
	}
	if _, ok := s.objectRefs[objectKey]; !ok {
		return ErrStoreNotFound
	}
	delete(s.objectRefs, objectKey)
	return nil
}

func (s *memoryContentStores) ObjectRef(objectKey string) (ObjectRef, error) {
	ref, ok := s.objectRefs[objectKey]
	if !ok {
		return ObjectRef{}, ErrStoreNotFound
	}
	return ref, nil
}

func (s *memoryContentStores) CreateShare(_ context.Context, share Share) error {
	if _, ok := s.shares[share.ID]; ok {
		return ErrStoreConflict
	}
	if _, ok := s.shareTokens[share.TokenHash]; ok {
		return ErrStoreConflict
	}
	s.shares[share.ID] = share
	s.shareTokens[share.TokenHash] = share.ID
	return nil
}

func (s *memoryContentStores) ShareByID(_ context.Context, id string) (Share, error) {
	share, ok := s.shares[id]
	if !ok {
		return Share{}, ErrStoreNotFound
	}
	return share, nil
}

func (s *memoryContentStores) ShareByTokenHash(_ context.Context, tokenHash string) (Share, error) {
	shareID := s.shareTokens[tokenHash]
	if shareID == "" {
		return Share{}, ErrStoreNotFound
	}
	return s.ShareByID(context.Background(), shareID)
}

func (s *memoryContentStores) ListShares(_ context.Context) ([]Share, error) {
	out := make([]Share, 0, len(s.shares))
	for _, share := range s.shares {
		out = append(out, share)
	}
	return out, nil
}

func (s *memoryContentStores) ListSharesByUser(_ context.Context, userID string) ([]Share, error) {
	out := []Share{}
	for _, share := range s.shares {
		if share.UserID == userID {
			out = append(out, share)
		}
	}
	return out, nil
}

func (s *memoryContentStores) UpdateShare(_ context.Context, share Share) error {
	if _, ok := s.shares[share.ID]; !ok {
		return ErrStoreNotFound
	}
	s.shares[share.ID] = share
	s.shareTokens[share.TokenHash] = share.ID
	return nil
}

func clonePasteForStore(paste Paste) Paste {
	cloned := paste
	cloned.Tags = append([]string(nil), paste.Tags...)
	cloned.AttachmentIDs = append([]string(nil), paste.AttachmentIDs...)
	return cloned
}

func cloneAttachmentForStore(attachment Attachment) Attachment {
	cloned := attachment
	cloned.Content = append([]byte(nil), attachment.Content...)
	return cloned
}

type memoryObjectStore struct {
	objects map[string][]byte
	putErr  error
	getErr  error
	delErr  error
}

func newMemoryObjectStore() *memoryObjectStore {
	return &memoryObjectStore{objects: map[string][]byte{}}
}

func (s *memoryObjectStore) PutObject(_ context.Context, key string, content []byte, _ string) error {
	if s.putErr != nil {
		return s.putErr
	}
	s.objects[key] = append([]byte(nil), content...)
	return nil
}

func (s *memoryObjectStore) GetObject(_ context.Context, key string) ([]byte, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	content, ok := s.objects[key]
	if !ok {
		return nil, ErrObjectNotFound
	}
	return append([]byte(nil), content...), nil
}

func (s *memoryObjectStore) DeleteObject(_ context.Context, key string) error {
	if s.delErr != nil {
		return s.delErr
	}
	if _, ok := s.objects[key]; !ok {
		return ErrObjectNotFound
	}
	delete(s.objects, key)
	return nil
}

func (s *memoryObjectStore) has(key string) bool {
	_, ok := s.objects[key]
	return ok
}

type blockingStreamingObjectStore struct {
	mu          sync.Mutex
	objects     map[string][]byte
	started     chan struct{}
	release     chan struct{}
	startedOnce sync.Once
	releaseOnce sync.Once
}

type blockingReadObjectStore struct {
	content []byte
	started chan struct{}
}

func newBlockingReadObjectStore(content []byte) *blockingReadObjectStore {
	return &blockingReadObjectStore{content: append([]byte(nil), content...), started: make(chan struct{})}
}

func (s *blockingReadObjectStore) PutObject(context.Context, string, []byte, string) error {
	return nil
}

func (s *blockingReadObjectStore) PutObjectStream(context.Context, string, io.Reader, int64, string) error {
	return nil
}

func (s *blockingReadObjectStore) GetObject(ctx context.Context, _ string) ([]byte, error) {
	object, err := s.OpenObject(ctx, "")
	if err != nil {
		return nil, err
	}
	defer object.Body.Close()
	return io.ReadAll(object.Body)
}

func (s *blockingReadObjectStore) OpenObject(ctx context.Context, _ string) (ObjectStream, error) {
	select {
	case <-s.started:
	default:
		close(s.started)
	}
	<-ctx.Done()
	return ObjectStream{}, ctx.Err()
}

func (s *blockingReadObjectStore) DeleteObject(context.Context, string) error {
	return nil
}

func newBlockingStreamingObjectStore() *blockingStreamingObjectStore {
	return &blockingStreamingObjectStore{
		objects: map[string][]byte{},
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
}

func (s *blockingStreamingObjectStore) PutObject(ctx context.Context, key string, content []byte, contentType string) error {
	return s.PutObjectStream(ctx, key, bytes.NewReader(content), int64(len(content)), contentType)
}

func (s *blockingStreamingObjectStore) PutObjectStream(ctx context.Context, key string, content io.Reader, _ int64, _ string) error {
	s.startedOnce.Do(func() {
		close(s.started)
	})
	select {
	case <-s.release:
	case <-ctx.Done():
		return ctx.Err()
	}
	data, err := io.ReadAll(content)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = append([]byte(nil), data...)
	return nil
}

func (s *blockingStreamingObjectStore) GetObject(_ context.Context, key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	content, ok := s.objects[key]
	if !ok {
		return nil, ErrObjectNotFound
	}
	return append([]byte(nil), content...), nil
}

func (s *blockingStreamingObjectStore) OpenObject(_ context.Context, key string) (ObjectStream, error) {
	content, err := s.GetObject(context.Background(), key)
	if err != nil {
		return ObjectStream{}, err
	}
	return ObjectStream{Body: io.NopCloser(bytes.NewReader(content)), Size: int64(len(content)), ContentType: "application/octet-stream"}, nil
}

func (s *blockingStreamingObjectStore) DeleteObject(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.objects[key]; !ok {
		return ErrObjectNotFound
	}
	delete(s.objects, key)
	return nil
}

func (s *blockingStreamingObjectStore) unblock() {
	s.releaseOnce.Do(func() {
		close(s.release)
	})
}

type memoryOperationalStores struct {
	orders             map[string]Order
	webhookEvents      map[string]WebhookEvent
	webhookEventsByKey map[string]string
	reports            map[string]Report
	queues             map[string]QueueItem
	mails              map[string]Mail
}

type blockingMailStore struct {
	started     chan struct{}
	release     chan struct{}
	startedOnce sync.Once
	releaseOnce sync.Once
}

func newBlockingMailStore() *blockingMailStore {
	return &blockingMailStore{started: make(chan struct{}), release: make(chan struct{})}
}

func (s *blockingMailStore) QueueMail(ctx context.Context, _ Mail) error {
	s.startedOnce.Do(func() { close(s.started) })
	select {
	case <-s.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *blockingMailStore) QueuedMails(context.Context, int) ([]Mail, error) {
	return []Mail{}, nil
}

func (s *blockingMailStore) MailQueueItems(context.Context, string, int) ([]MailQueueItem, error) {
	return []MailQueueItem{}, nil
}

func (s *blockingMailStore) unblock() {
	s.releaseOnce.Do(func() { close(s.release) })
}

func newMemoryOperationalStores() *memoryOperationalStores {
	return &memoryOperationalStores{
		orders:             map[string]Order{},
		webhookEvents:      map[string]WebhookEvent{},
		webhookEventsByKey: map[string]string{},
		reports:            map[string]Report{},
		queues:             map[string]QueueItem{},
		mails:              map[string]Mail{},
	}
}

func (s *memoryOperationalStores) operationalStores() OperationalStores {
	return OperationalStores{
		Orders:        s,
		WebhookEvents: s,
		Reports:       s,
		Queues:        s,
		Mails:         s,
	}
}

func (s *memoryOperationalStores) CreateOrder(_ context.Context, order Order) error {
	if _, ok := s.orders[order.ID]; ok {
		return ErrStoreConflict
	}
	s.orders[order.ID] = order
	return nil
}

func (s *memoryOperationalStores) OrderByID(_ context.Context, id string) (Order, error) {
	order, ok := s.orders[id]
	if !ok {
		return Order{}, ErrStoreNotFound
	}
	return order, nil
}

func (s *memoryOperationalStores) ListOrders(_ context.Context) ([]Order, error) {
	out := make([]Order, 0, len(s.orders))
	for _, order := range s.orders {
		out = append(out, order)
	}
	return out, nil
}

func (s *memoryOperationalStores) ListOrdersByUser(_ context.Context, userID string) ([]Order, error) {
	out := []Order{}
	for _, order := range s.orders {
		if order.UserID == userID {
			out = append(out, order)
		}
	}
	return out, nil
}

func (s *memoryOperationalStores) UpdateOrder(_ context.Context, order Order) error {
	if _, ok := s.orders[order.ID]; !ok {
		return ErrStoreNotFound
	}
	s.orders[order.ID] = order
	return nil
}

func (s *memoryOperationalStores) CreateWebhookEvent(_ context.Context, event WebhookEvent) error {
	if _, ok := s.webhookEvents[event.ID]; ok {
		return ErrStoreConflict
	}
	if _, ok := s.webhookEventsByKey[event.IdempotencyKey]; ok {
		return ErrStoreConflict
	}
	event.Metadata = cloneMetadata(event.Metadata)
	s.webhookEvents[event.ID] = event
	s.webhookEventsByKey[event.IdempotencyKey] = event.ID
	return nil
}

func (s *memoryOperationalStores) WebhookEventByID(_ context.Context, id string) (WebhookEvent, error) {
	event, ok := s.webhookEvents[id]
	if !ok {
		return WebhookEvent{}, ErrStoreNotFound
	}
	event.Metadata = cloneMetadata(event.Metadata)
	return event, nil
}

func (s *memoryOperationalStores) WebhookEventByIdempotencyKey(_ context.Context, idempotencyKey string) (WebhookEvent, error) {
	id := s.webhookEventsByKey[idempotencyKey]
	if id == "" {
		return WebhookEvent{}, ErrStoreNotFound
	}
	return s.WebhookEventByID(context.Background(), id)
}

func (s *memoryOperationalStores) ListWebhookEvents(_ context.Context) ([]WebhookEvent, error) {
	out := make([]WebhookEvent, 0, len(s.webhookEvents))
	for _, event := range s.webhookEvents {
		event.Metadata = cloneMetadata(event.Metadata)
		out = append(out, event)
	}
	return out, nil
}

func (s *memoryOperationalStores) UpdateWebhookEventProcessed(_ context.Context, id string, processed bool) error {
	event, ok := s.webhookEvents[id]
	if !ok {
		return ErrStoreNotFound
	}
	event.Processed = processed
	s.webhookEvents[id] = event
	return nil
}

func (s *memoryOperationalStores) CreateReport(_ context.Context, report Report) error {
	if _, ok := s.reports[report.ID]; ok {
		return ErrStoreConflict
	}
	s.reports[report.ID] = report
	return nil
}

func (s *memoryOperationalStores) ReportByID(_ context.Context, id string) (Report, error) {
	report, ok := s.reports[id]
	if !ok {
		return Report{}, ErrStoreNotFound
	}
	return report, nil
}

func (s *memoryOperationalStores) ListReports(_ context.Context) ([]Report, error) {
	out := make([]Report, 0, len(s.reports))
	for _, report := range s.reports {
		out = append(out, report)
	}
	return out, nil
}

func (s *memoryOperationalStores) UpdateReportStatus(_ context.Context, id string, status string) error {
	report, ok := s.reports[id]
	if !ok {
		return ErrStoreNotFound
	}
	report.Status = status
	s.reports[id] = report
	return nil
}

func (s *memoryOperationalStores) CreateQueueItem(_ context.Context, item QueueItem) error {
	if _, ok := s.queues[item.ID]; ok {
		return ErrStoreConflict
	}
	s.queues[item.ID] = item
	return nil
}

func (s *memoryOperationalStores) ListQueueItemsByKind(_ context.Context, kind string) ([]QueueItem, error) {
	out := []QueueItem{}
	for _, item := range s.queues {
		if item.Kind == kind {
			out = append(out, item)
		}
	}
	return out, nil
}

func (s *memoryOperationalStores) ListQueueItemsByStatus(_ context.Context, status string, limit int) ([]QueueItem, error) {
	out := []QueueItem{}
	for _, item := range s.queues {
		if item.Status == status {
			out = append(out, item)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (s *memoryOperationalStores) DeleteQueueItemsByKindTarget(_ context.Context, kind string, targetID string) error {
	for id, item := range s.queues {
		if item.Kind == kind && item.TargetID == targetID {
			delete(s.queues, id)
		}
	}
	return nil
}

func (s *memoryOperationalStores) QueueMail(_ context.Context, mail Mail) error {
	if _, ok := s.mails[mail.ID]; ok {
		return ErrStoreConflict
	}
	s.mails[mail.ID] = mail
	return nil
}

func (s *memoryOperationalStores) QueuedMails(_ context.Context, limit int) ([]Mail, error) {
	out := make([]Mail, 0, len(s.mails))
	for _, mail := range s.mails {
		out = append(out, mail)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (s *memoryOperationalStores) MailQueueItems(_ context.Context, status string, limit int) ([]MailQueueItem, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	if status == "" {
		status = "queued"
	}
	if status != "queued" {
		return []MailQueueItem{}, nil
	}
	out := make([]MailQueueItem, 0, len(s.mails))
	for _, mail := range s.mails {
		out = append(out, MailQueueItem{
			ID:        mail.ID,
			To:        mail.To,
			Subject:   mail.Subject,
			Status:    "queued",
			RunAfter:  mail.CreatedAt,
			CreatedAt: mail.CreatedAt,
		})
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}

type failingDailyMetricStore struct {
	readErr  error
	writeErr error
}

func (s failingDailyMetricStore) DailyMetric(_ context.Context, _ string, _ string, _ time.Time) (int64, error) {
	if s.readErr != nil {
		return 0, s.readErr
	}
	return 0, nil
}

func (s failingDailyMetricStore) RecordDailyMetric(_ context.Context, _ string, _ string, _ time.Time, _ int64) error {
	return s.writeErr
}

type failingAfterFirstMetricStore struct {
	delegate *memoryDailyMetricStore
	writeErr error
	writes   int
}

func (s *failingAfterFirstMetricStore) DailyMetric(ctx context.Context, userID string, kind string, day time.Time) (int64, error) {
	return s.delegate.DailyMetric(ctx, userID, kind, day)
}

func (s *failingAfterFirstMetricStore) RecordDailyMetric(ctx context.Context, userID string, kind string, day time.Time, bytes int64) error {
	s.writes++
	if s.writes > 1 {
		return s.writeErr
	}
	return s.delegate.RecordDailyMetric(ctx, userID, kind, day, bytes)
}

func registerTestUser(t *testing.T, svc *Service, email string) AuthResult {
	t.Helper()
	start, err := svc.StartRegistrationEmailVerification(context.Background(), email)
	if err != nil {
		t.Fatalf("start registration verification %s: %v", email, err)
	}
	result, err := svc.Register(context.Background(), RegisterInput{
		Email:                 email,
		Password:              "password123",
		DisplayName:           email,
		EmailVerificationCode: start["devToken"],
	})
	if err != nil {
		t.Fatalf("register %s: %v", email, err)
	}
	if !result.User.EmailVerified {
		t.Fatalf("registered test user should be verified: %#v", result.User)
	}
	return result
}

func disableRegistrationEmailVerificationForTest(t *testing.T, svc *Service) {
	t.Helper()
	admin := seedAdminTestUser(t, svc, "registration-config-admin@example.com")
	cfg, err := svc.AdminRuntimeConfig(admin.ID)
	if err != nil {
		t.Fatalf("runtime config: %v", err)
	}
	cfg.Registration.RequireEmailVerification = false
	if _, err := svc.AdminUpdateRuntimeConfig(admin.ID, RuntimeConfigPatch{Registration: registrationConfigPatch(cfg.Registration)}); err != nil {
		t.Fatalf("disable registration verification: %v", err)
	}
}

func assertQueuedAuthMailLink(t *testing.T, svc *Service, subject string, linkPrefix string) {
	t.Helper()
	for _, mail := range svc.mails {
		if mail.Subject != subject {
			continue
		}
		if !strings.Contains(mail.Body, linkPrefix) {
			t.Fatalf("expected %q mail to contain link prefix %q, got body %q", subject, linkPrefix, mail.Body)
		}
		if strings.Contains(mail.Body, "/?verificationToken=") ||
			strings.Contains(mail.Body, "/?magicToken=") ||
			strings.Contains(mail.Body, "/?resetToken=") {
			t.Fatalf("expected %q mail to avoid legacy root token links, got body %q", subject, mail.Body)
		}
		return
	}
	t.Fatalf("expected queued mail subject %q, got %#v", subject, svc.mails)
}

func seedAdminTestUser(t *testing.T, svc *Service, email string) UserView {
	t.Helper()
	admin, err := svc.SeedAdmin(email, "password123")
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	return admin
}

func createTestPaste(t *testing.T, svc *Service, userID string, input PasteInput) PasteView {
	t.Helper()
	paste, err := svc.CreatePaste(userID, input)
	if err != nil {
		t.Fatalf("create paste: %v", err)
	}
	return paste
}

func testTags(count int) []string {
	tags := make([]string, 0, count)
	for i := 0; i < count; i++ {
		tags = append(tags, "tag-"+strconv.Itoa(i))
	}
	return tags
}

func addTestAttachment(t *testing.T, svc *Service, userID string, pasteID string, fileName string, content []byte) AttachmentView {
	t.Helper()
	attachment, err := svc.AddAttachment(userID, pasteID, fileName, "application/octet-stream", content)
	if err != nil {
		t.Fatalf("add attachment: %v", err)
	}
	return attachment
}

func runCleanScan(t *testing.T, svc *Service, attachmentID string) {
	t.Helper()
	if err := svc.RunAttachmentScan(staticScanner{result: ScanResult{Status: "clean"}}, attachmentID); err != nil {
		t.Fatalf("run clean scan: %v", err)
	}
}

type staticScanner struct {
	result ScanResult
	err    error
}

func (s staticScanner) Scan(_ context.Context, _ string, _ string, _ []byte) (ScanResult, error) {
	return s.result, s.err
}

func createTestShare(t *testing.T, svc *Service, userID string, pasteID string, input ShareInput) ShareView {
	t.Helper()
	share, err := svc.CreateShare(userID, pasteID, input)
	if err != nil {
		t.Fatalf("create share: %v", err)
	}
	return share
}

func pngFixture(t *testing.T, width int, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 15, G: 118, B: 110, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode test png: %v", err)
	}
	return buf.Bytes()
}

func hasAppCode(err error, code string) bool {
	var appErr *Error
	return errors.As(err, &appErr) && appErr.Code == code
}

func hasAppStatus(err error, status int) bool {
	var appErr *Error
	return errors.As(err, &appErr) && appErr.Status == status
}

func ptr[T any](value T) *T {
	return &value
}

func registrationConfigPatch(cfg RegistrationConfig) *RegistrationConfigPatch {
	return &RegistrationConfigPatch{
		AllowedDomains:           ptr(append([]string{}, cfg.AllowedDomains...)),
		RequireEmailVerification: ptr(cfg.RequireEmailVerification),
		RequireTurnstile:         ptr(cfg.RequireTurnstile),
		TurnstileSiteKey:         ptr(cfg.TurnstileSiteKey),
	}
}

func assertAuditAction(t *testing.T, logs []AuditLog, action string) {
	t.Helper()
	for _, log := range logs {
		if log.Action == action {
			return
		}
	}
	t.Fatalf("expected audit action %q in %#v", action, logs)
}

func assertBillingPaidAuditReason(t *testing.T, logs []AuditLog, orderID string, reason string) {
	t.Helper()
	for _, log := range logs {
		if log.Action != "billing.order_paid" || log.Target != orderID {
			continue
		}
		if log.Metadata["reason"] != reason || log.Metadata["manual"] != true {
			t.Fatalf("expected manual payment reason in audit log, got %#v", log)
		}
		return
	}
	t.Fatalf("expected billing.order_paid audit log for %s in %#v", orderID, logs)
}

func assertAdminPlanAuditMetadata(t *testing.T, logs []AuditLog, userID string, oldPlanID string, newPlanID string, reason string, ticketID string) {
	t.Helper()
	for _, log := range logs {
		if log.Action != "admin.user_plan_set" || log.Target != userID {
			continue
		}
		if log.Metadata["oldPlanId"] != oldPlanID ||
			log.Metadata["newPlanId"] != newPlanID ||
			log.Metadata["reason"] != reason ||
			log.Metadata["ticketId"] != ticketID {
			t.Fatalf("expected plan audit metadata, got %#v", log)
		}
		return
	}
	t.Fatalf("expected admin.user_plan_set audit log for %s in %#v", userID, logs)
}

func requireOrderStatus(t *testing.T, svc *Service, userID string, orderID string, status string) Order {
	t.Helper()
	orders, err := svc.ListOrders(userID)
	if err != nil {
		t.Fatalf("list orders: %v", err)
	}
	for _, order := range orders {
		if order.ID == orderID {
			if order.Status != status {
				t.Fatalf("expected order %s status %q, got %#v", orderID, status, order)
			}
			return order
		}
	}
	t.Fatalf("expected order %s in %#v", orderID, orders)
	return Order{}
}

func hasWebhookEvent(events []WebhookEvent, idempotencyKey string) bool {
	for _, event := range events {
		if event.IdempotencyKey == idempotencyKey {
			return true
		}
	}
	return false
}

func hasWebhookEventForTarget(events []WebhookEvent, targetID string, eventType string) bool {
	for _, event := range events {
		if event.TargetID == targetID && event.EventType == eventType {
			return true
		}
	}
	return false
}

func containsAuditTargetAction(logs []AuditLog, target string, action string) bool {
	for _, log := range logs {
		if log.Target == target && log.Action == action {
			return true
		}
	}
	return false
}

func countAuditAction(logs []AuditLog, action string) int {
	count := 0
	for _, log := range logs {
		if log.Action == action {
			count++
		}
	}
	return count
}

func auditValues(logs []*AuditLog) []AuditLog {
	out := make([]AuditLog, 0, len(logs))
	for _, log := range logs {
		if log != nil {
			out = append(out, *log)
		}
	}
	return out
}

func assertRuntimeLogLevelState(t *testing.T, svc *Service, store *memoryRuntimeConfigStore, want string) {
	t.Helper()
	svc.mu.Lock()
	effective := svc.runtimeConfig.LogLevel
	svc.mu.Unlock()
	if effective != want || store.cfg.LogLevel != want {
		t.Fatalf("runtime state split: effective=%q persisted=%q want=%q", effective, store.cfg.LogLevel, want)
	}
}

func hasUserEmail(users []UserView, email string) bool {
	for _, user := range users {
		if user.Email == email {
			return true
		}
	}
	return false
}

type failingSessionStore struct {
	err error
}

type blockingSessionStore struct {
	sessions    map[string]Session
	started     chan struct{}
	release     chan struct{}
	startedOnce sync.Once
	releaseOnce sync.Once
}

func newBlockingSessionStore() *blockingSessionStore {
	return &blockingSessionStore{sessions: map[string]Session{}, started: make(chan struct{}), release: make(chan struct{})}
}

func (s *blockingSessionStore) CreateSession(ctx context.Context, session Session) error {
	s.startedOnce.Do(func() { close(s.started) })
	select {
	case <-s.release:
		s.sessions[session.ID] = session
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *blockingSessionStore) SessionByID(_ context.Context, id string) (Session, error) {
	session, ok := s.sessions[id]
	if !ok {
		return Session{}, ErrStoreNotFound
	}
	return session, nil
}

func (s *blockingSessionStore) RevokeSession(_ context.Context, id string, revokedAt time.Time) error {
	session, ok := s.sessions[id]
	if !ok {
		return ErrStoreNotFound
	}
	session.RevokedAt = &revokedAt
	s.sessions[id] = session
	return nil
}

func (s *blockingSessionStore) RevokeUserSessions(_ context.Context, userID string, revokedAt time.Time) (int64, error) {
	var count int64
	for id, session := range s.sessions {
		if session.UserID != userID || session.RevokedAt != nil {
			continue
		}
		session.RevokedAt = &revokedAt
		s.sessions[id] = session
		count++
	}
	return count, nil
}

func (s *blockingSessionStore) unblock() {
	s.releaseOnce.Do(func() { close(s.release) })
}

func (s failingSessionStore) CreateSession(context.Context, Session) error {
	return s.err
}

func (s failingSessionStore) SessionByID(context.Context, string) (Session, error) {
	return Session{}, s.err
}

func (s failingSessionStore) RevokeSession(context.Context, string, time.Time) error {
	return s.err
}

func (s failingSessionStore) RevokeUserSessions(context.Context, string, time.Time) (int64, error) {
	return 0, s.err
}

type memoryAuthStores struct {
	usersByID     map[string]User
	userIDByEmail map[string]string
	sessions      map[string]Session
	tokens        map[string]AuthToken
	loginFailures map[string]LoginFailure
	oauthByKey    map[string]OAuthIdentity
}

func newMemoryAuthStores() *memoryAuthStores {
	return &memoryAuthStores{
		usersByID:     map[string]User{},
		userIDByEmail: map[string]string{},
		sessions:      map[string]Session{},
		tokens:        map[string]AuthToken{},
		loginFailures: map[string]LoginFailure{},
		oauthByKey:    map[string]OAuthIdentity{},
	}
}

func (s *memoryAuthStores) authStores() AuthStores {
	return AuthStores{
		Users:           s,
		Sessions:        s,
		Tokens:          s,
		LoginFailures:   s,
		OAuthIdentities: s,
	}
}

func (s *memoryAuthStores) CreateUser(_ context.Context, user User) error {
	if _, ok := s.usersByID[user.ID]; ok {
		return ErrStoreConflict
	}
	if _, ok := s.userIDByEmail[user.Email]; ok {
		return ErrStoreConflict
	}
	s.usersByID[user.ID] = user
	s.userIDByEmail[user.Email] = user.ID
	return nil
}

func (s *memoryAuthStores) UserByID(_ context.Context, id string) (User, error) {
	user, ok := s.usersByID[id]
	if !ok {
		return User{}, ErrStoreNotFound
	}
	return user, nil
}

func (s *memoryAuthStores) UserByEmail(_ context.Context, email string) (User, error) {
	userID := s.userIDByEmail[normalizeEmail(email)]
	if userID == "" {
		return User{}, ErrStoreNotFound
	}
	return s.UserByID(context.Background(), userID)
}

func (s *memoryAuthStores) ListUsers(_ context.Context) ([]User, error) {
	users := make([]User, 0, len(s.usersByID))
	for _, user := range s.usersByID {
		users = append(users, user)
	}
	return users, nil
}

func (s *memoryAuthStores) UpdateUser(_ context.Context, user User) error {
	previous, ok := s.usersByID[user.ID]
	if !ok {
		return ErrStoreNotFound
	}
	if previous.Email != user.Email {
		if existing := s.userIDByEmail[user.Email]; existing != "" && existing != user.ID {
			return ErrStoreConflict
		}
		delete(s.userIDByEmail, previous.Email)
	}
	s.usersByID[user.ID] = user
	s.userIDByEmail[user.Email] = user.ID
	return nil
}

func (s *memoryAuthStores) CreateSession(_ context.Context, session Session) error {
	s.sessions[session.ID] = session
	return nil
}

func (s *memoryAuthStores) SessionByID(_ context.Context, id string) (Session, error) {
	session, ok := s.sessions[id]
	if !ok {
		return Session{}, ErrStoreNotFound
	}
	return session, nil
}

func (s *memoryAuthStores) RevokeSession(_ context.Context, id string, revokedAt time.Time) error {
	session, ok := s.sessions[id]
	if !ok {
		return ErrStoreNotFound
	}
	session.RevokedAt = &revokedAt
	s.sessions[id] = session
	return nil
}

func (s *memoryAuthStores) RevokeUserSessions(_ context.Context, userID string, revokedAt time.Time) (int64, error) {
	var count int64
	for id, session := range s.sessions {
		if session.UserID != userID || session.RevokedAt != nil {
			continue
		}
		session.RevokedAt = &revokedAt
		s.sessions[id] = session
		count++
	}
	return count, nil
}

func (s *memoryAuthStores) CreateAuthToken(_ context.Context, kind string, token AuthToken) error {
	s.tokens[kind+"\x00"+token.Hash] = token
	return nil
}

func (s *memoryAuthStores) AuthToken(_ context.Context, kind string, hash string) (AuthToken, error) {
	token, ok := s.tokens[kind+"\x00"+hash]
	if !ok {
		return AuthToken{}, ErrStoreNotFound
	}
	return token, nil
}

func (s *memoryAuthStores) ConsumeAuthToken(_ context.Context, kind string, hash string, usedAt time.Time) (AuthToken, error) {
	key := kind + "\x00" + hash
	token, ok := s.tokens[key]
	if !ok || token.UsedAt != nil || !token.ExpiresAt.After(usedAt) {
		return AuthToken{}, ErrStoreNotFound
	}
	token.UsedAt = &usedAt
	s.tokens[key] = token
	return token, nil
}

func (s *memoryAuthStores) LoginFailure(_ context.Context, email string) (LoginFailure, error) {
	failure, ok := s.loginFailures[email]
	if !ok {
		return LoginFailure{}, ErrStoreNotFound
	}
	return failure, nil
}

func (s *memoryAuthStores) SaveLoginFailure(_ context.Context, email string, failure LoginFailure) error {
	s.loginFailures[email] = failure
	return nil
}

func (s *memoryAuthStores) DeleteLoginFailure(_ context.Context, email string) error {
	delete(s.loginFailures, email)
	return nil
}

func (s *memoryAuthStores) LinkOAuthIdentity(_ context.Context, identity OAuthIdentity) error {
	identity.Provider = normalizeProvider(identity.Provider)
	identity.Subject = strings.TrimSpace(identity.Subject)
	if _, ok := s.oauthByKey[oauthIdentityKey(identity.Provider, identity.Subject)]; ok {
		return ErrStoreConflict
	}
	for _, existing := range s.oauthByKey {
		if existing.UserID == identity.UserID && normalizeProvider(existing.Provider) == identity.Provider {
			return ErrStoreConflict
		}
	}
	s.oauthByKey[oauthIdentityKey(identity.Provider, identity.Subject)] = identity
	return nil
}

func (s *memoryAuthStores) OAuthIdentityByProviderSubject(_ context.Context, provider string, subject string) (OAuthIdentity, error) {
	identity, ok := s.oauthByKey[oauthIdentityKey(provider, subject)]
	if !ok {
		return OAuthIdentity{}, ErrStoreNotFound
	}
	return identity, nil
}

func (s *memoryAuthStores) OAuthIdentitiesByUser(_ context.Context, userID string) ([]OAuthIdentity, error) {
	identities := []OAuthIdentity{}
	for _, identity := range s.oauthByKey {
		if identity.UserID == userID {
			identities = append(identities, identity)
		}
	}
	return identities, nil
}

func (s *memoryAuthStores) DeleteOAuthIdentity(_ context.Context, userID string, provider string) error {
	provider = normalizeProvider(provider)
	for key, identity := range s.oauthByKey {
		if identity.UserID == userID && normalizeProvider(identity.Provider) == provider {
			delete(s.oauthByKey, key)
			return nil
		}
	}
	return ErrStoreNotFound
}

func TestAccountDeletionMarksAttachmentsPendingDeleteAndScheduledSweepDeletesDueAccounts(t *testing.T) {
	now := time.Date(2026, 12, 6, 3, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	auth := registerTestUser(t, svc, "delete-sweep@example.com")
	paste := createTestPaste(t, svc, auth.User.ID, PasteInput{
		Title:            "Attachment To Clean",
		Text:             "body",
		ExpiresInSeconds: 24 * 3600,
	})
	att := addTestAttachment(t, svc, auth.User.ID, paste.ID, "secret.bin", []byte("secret-bytes"))

	if _, err := svc.RequestAccountDeletionWithContext(context.Background(), auth.User.ID); err != nil {
		t.Fatalf("request account deletion: %v", err)
	}
	// Before 7 days, scheduled sweep does not delete the account.
	now = now.Add(6 * 24 * time.Hour)
	if deleted, err := svc.RunScheduledAccountDeletionsWithContext(context.Background()); err != nil || deleted != 0 {
		t.Fatalf("expected 0 deletions before 7d grace window, got count=%d err=%v", deleted, err)
	}

	// Past 7 days, scheduled sweep deletes the account and marks its attachments pending_delete.
	now = now.Add(25 * time.Hour)
	if deleted, err := svc.RunScheduledAccountDeletionsWithContext(context.Background()); err != nil || deleted != 1 {
		t.Fatalf("expected 1 scheduled deletion after 7d window, got count=%d err=%v", deleted, err)
	}
	cleanupSummary, err := svc.RunCleanupWithContext(context.Background(), "")
	if err != nil {
		t.Fatalf("run cleanup after scheduled account deletion: %v", err)
	}
	if cleanupSummary["deletedAttachments"] != 1 || cleanupSummary["deletedPastes"] != 1 {
		t.Fatalf("expected attachment and paste to be physically cleaned up, got %#v", cleanupSummary)
	}
	if storedAtt := svc.attachmentsByID[att.ID]; storedAtt == nil || storedAtt.Status != "deleted" {
		t.Fatalf("expected attachment status deleted, got %#v", storedAtt)
	}
}
