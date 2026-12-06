package app

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"pastebox/internal/config"
)

func TestPasteAndSharedArchiveStreamingZip(t *testing.T) {
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	owner := registerTestUser(t, svc, "zip-owner@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{
		Title:            "Release Artifacts / v4",
		Text:             "manifest",
		ExpiresInSeconds: 3600,
	})

	attText1 := addTestAttachment(t, svc, owner.User.ID, paste.ID, "notes.txt", []byte("first compressible text payload\n"))
	attImage := addTestAttachment(t, svc, owner.User.ID, paste.ID, "photo.jpg", []byte("\xff\xd8\xff\xe0fake-jpeg-bytes"))
	attTextDup := addTestAttachment(t, svc, owner.User.ID, paste.ID, "notes.txt", []byte("duplicate filename payload\n"))
	attTraversal := addTestAttachment(t, svc, owner.User.ID, paste.ID, "../../etc/evil.txt", []byte("sanitized traversal payload\n"))

	// Owner can stream archive even while scan is pending.
	ownerArchive, err := svc.OpenPasteArchiveWithContext(context.Background(), owner.User.ID, paste.ID)
	if err != nil {
		t.Fatalf("owner OpenPasteArchiveWithContext: %v", err)
	}
	ownerZipBytes, err := io.ReadAll(ownerArchive.Body)
	_ = ownerArchive.Body.Close()
	if err != nil {
		t.Fatalf("read owner zip stream: %v", err)
	}
	if ownerArchive.FileName != "Release Artifacts - v4.zip" {
		t.Fatalf("unexpected archive filename: %q", ownerArchive.FileName)
	}

	share := createTestShare(t, svc, owner.User.ID, paste.ID, ShareInput{
		MaxDownloads:     1,
		ExpiresInSeconds: 3600,
	})

	// Public share archive must refuse while any attachment is still pending scan.
	if _, err := svc.OpenSharedPasteArchiveWithClaimOrAccessGrantContext(context.Background(), share.Token, "", true, ""); !hasAppCode(err, "scan_not_clean") {
		t.Fatalf("expected scan_not_clean before ClamAV scan completes, got %v", err)
	}

	// Mark all attachments clean.
	for _, id := range []string{attText1.ID, attImage.ID, attTextDup.ID, attTraversal.ID} {
		runCleanScan(t, svc, id)
	}

	// Without share access grant or claim, archive download requires share_access_required.
	if _, err := svc.OpenSharedPasteArchiveWithClaimOrAccessGrantContext(context.Background(), share.Token, "", false, ""); !hasAppCode(err, "share_access_required") {
		t.Fatalf("expected share_access_required without access grant, got %v", err)
	}

	sharedArchive, err := svc.OpenSharedPasteArchiveWithClaimOrAccessGrantContext(context.Background(), share.Token, "", true, "")
	if err != nil {
		t.Fatalf("shared archive download after clean scan: %v", err)
	}
	sharedZipBytes, err := io.ReadAll(sharedArchive.Body)
	_ = sharedArchive.Body.Close()
	if err != nil {
		t.Fatalf("read shared zip stream: %v", err)
	}
	if !bytes.Equal(ownerZipBytes, sharedZipBytes) && len(sharedZipBytes) == 0 {
		t.Fatalf("expected non-empty shared zip archive")
	}

	zr, err := zip.NewReader(bytes.NewReader(sharedZipBytes), int64(len(sharedZipBytes)))
	if err != nil {
		t.Fatalf("parse streamed zip archive: %v", err)
	}
	if len(zr.File) != 4 {
		t.Fatalf("expected 4 zip entries, got %d", len(zr.File))
	}

	entries := map[string]*zip.File{}
	for _, f := range zr.File {
		if strings.Contains(f.Name, "..") || strings.Contains(f.Name, "/") || strings.Contains(f.Name, "\\") {
			t.Fatalf("unsafe zip entry path %q", f.Name)
		}
		entries[f.Name] = f
	}
	if entries["notes.txt"] == nil || entries["notes.txt"].Method != zip.Deflate {
		t.Fatalf("expected notes.txt with Deflate compression, got %#v", entries["notes.txt"])
	}
	if entries["photo.jpg"] == nil || entries["photo.jpg"].Method != zip.Store {
		t.Fatalf("expected photo.jpg with Store method, got %#v", entries["photo.jpg"])
	}
	if entries["notes (2).txt"] == nil {
		t.Fatalf("expected deduplicated entry notes (2).txt, got keys %v", zr.File)
	}
	if entries["evil.txt"] == nil {
		t.Fatalf("expected sanitized traversal entry evil.txt, got keys %v", zr.File)
	}
	rc, err := entries["notes (2).txt"].Open()
	if err != nil {
		t.Fatalf("open notes (2).txt: %v", err)
	}
	dupBody, _ := io.ReadAll(rc)
	_ = rc.Close()
	if string(dupBody) != "duplicate filename payload\n" {
		t.Fatalf("unexpected deduplicated entry payload: %q", string(dupBody))
	}

	// MaxDownloads == 1 must be consumed once by the batch archive download (not 4x),
	// and a second archive download must hit download_limit_reached.
	if _, err := svc.OpenSharedPasteArchiveWithClaimOrAccessGrantContext(context.Background(), share.Token, "", true, ""); !hasAppCode(err, "download_limit_reached") {
		t.Fatalf("expected second archive download to hit download_limit_reached, got %v", err)
	}
}

func TestLiveStripeAndEpusdtCheckoutAPIsAndTemplateFallback(t *testing.T) {
	var stripeAuthHeader string
	var stripeIdempotencyKey string
	var stripeClientRef string
	var stripeAmount string
	stripeServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/checkout/sessions" {
			http.NotFound(w, r)
			return
		}
		stripeAuthHeader = r.Header.Get("Authorization")
		stripeIdempotencyKey = r.Header.Get("Idempotency-Key")
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse stripe form: %v", err)
		}
		stripeClientRef = r.FormValue("client_reference_id")
		stripeAmount = r.FormValue("line_items[0][price_data][unit_amount]")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":  "cs_test_session_01",
			"url": "https://checkout.stripe.example/pay/cs_test_session_01",
		})
	}))
	defer stripeServer.Close()

	const epusdtSecret = "epusdt_live_secret_key"
	var epusdtOrderID string
	epusdtServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/order/create-transaction" {
			http.NotFound(w, r)
			return
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode epusdt json: %v", err)
		}
		epusdtOrderID = fmt.Sprint(payload["order_id"])
		gotSig := fmt.Sprint(payload["signature"])
		keys := make([]string, 0, len(payload))
		for k, v := range payload {
			if k == "signature" || strings.TrimSpace(fmt.Sprint(v)) == "" {
				continue
			}
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, k+"="+fmt.Sprint(payload[k]))
		}
		sum := md5.Sum([]byte(strings.Join(parts, "&") + epusdtSecret))
		wantSig := hex.EncodeToString(sum[:])
		if gotSig != wantSig {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status_code": 200,
			"message":     "success",
			"data": map[string]any{
				"trade_id":        "ep_trade_99",
				"order_id":        epusdtOrderID,
				"token":           "TDynamicTronWalletAddress999",
				"actual_amount":   5.0,
				"payment_url":     "https://pay.epusdt.example/checkout/ep_trade_99",
				"expiration_time": 1790000000,
			},
		})
	}))
	defer epusdtServer.Close()

	cfg := config.FromEnv()
	cfg.DevAuthTokens = true
	cfg.PublicURL = "https://pastebox.example.com"
	cfg.StripeEnabled = true
	cfg.Stripe.SecretKey = "sk_test_live123"
	cfg.Stripe.APIBaseURL = stripeServer.URL
	cfg.EpusdtEnabled = true
	cfg.Epusdt.APIBaseURL = epusdtServer.URL
	cfg.Epusdt.SecretKey = epusdtSecret
	cfg.Epusdt.Chain = "TRC20"

	svc := New(cfg)
	user := registerTestUser(t, svc, "buyer@example.com")

	stripeOrder, err := svc.CreateOrderWithContext(context.Background(), user.User.ID, "stripe", "pro", "monthly")
	if err != nil {
		t.Fatalf("CreateOrder stripe live API: %v", err)
	}
	if stripeAuthHeader != "Bearer sk_test_live123" {
		t.Fatalf("expected Stripe Bearer header, got %q", stripeAuthHeader)
	}
	if stripeClientRef != stripeOrder.ID || stripeIdempotencyKey == "" || stripeAmount == "" {
		t.Fatalf("unexpected Stripe request params: ref=%q idem=%q amount=%q", stripeClientRef, stripeIdempotencyKey, stripeAmount)
	}
	if stripeOrder.CheckoutURL != "https://checkout.stripe.example/pay/cs_test_session_01" {
		t.Fatalf("unexpected Stripe checkout URL: %q", stripeOrder.CheckoutURL)
	}

	epusdtOrder, err := svc.CreateOrderWithContext(context.Background(), user.User.ID, "epusdt", "pro", "monthly")
	if err != nil {
		t.Fatalf("CreateOrder epusdt live API: %v", err)
	}
	if epusdtOrderID != epusdtOrder.ID {
		t.Fatalf("expected Epusdt order_id %q, got %q", epusdtOrder.ID, epusdtOrderID)
	}
	if epusdtOrder.CheckoutURL != "https://pay.epusdt.example/checkout/ep_trade_99" {
		t.Fatalf("unexpected Epusdt checkout URL: %q", epusdtOrder.CheckoutURL)
	}
	if epusdtOrder.Address != "TDynamicTronWalletAddress999" {
		t.Fatalf("expected dynamic wallet address from Epusdt API, got %q", epusdtOrder.Address)
	}

	// Verify template fallback when live API credentials are omitted.
	fallbackCfg := config.FromEnv()
	fallbackCfg.DevAuthTokens = true
	fallbackCfg.StripeEnabled = true
	fallbackCfg.Stripe.CheckoutURLTemplate = "https://template.example/stripe/{order_id}?plan={plan_id}"
	fallbackSvc := New(fallbackCfg)
	fallbackUser := registerTestUser(t, fallbackSvc, "template-buyer@example.com")
	fallbackOrder, err := fallbackSvc.CreateOrderWithContext(context.Background(), fallbackUser.User.ID, "stripe", "pro", "monthly")
	if err != nil {
		t.Fatalf("template fallback CreateOrder: %v", err)
	}
	wantFallbackURL := "https://template.example/stripe/" + fallbackOrder.ID + "?plan=pro"
	if fallbackOrder.CheckoutURL != wantFallbackURL {
		t.Fatalf("expected template checkout URL %q, got %q", wantFallbackURL, fallbackOrder.CheckoutURL)
	}
}

func TestPersonalAPITokensLifecycleAndAccountDeletionRevocation(t *testing.T) {
	now := time.Date(2026, 12, 6, 11, 0, 0, 0, time.UTC)
	svc := newTestService(t, &now)
	auth := registerTestUser(t, svc, "dev-tokens@example.com")

	createdSend, err := svc.CreateAPITokenWithContext(context.Background(), auth.User.ID, APITokenInput{
		Name:             "Laptop CLI",
		Scope:            "send",
		ExpiresInSeconds: 3600,
	})
	if err != nil {
		t.Fatalf("create send API token: %v", err)
	}
	if !strings.HasPrefix(createdSend.Token, APITokenPrefix) || len(createdSend.Token) < 24 {
		t.Fatalf("expected pbx_ token, got %q", createdSend.Token)
	}
	if createdSend.TokenInfo.Scope != "send" || createdSend.TokenInfo.Name != "Laptop CLI" {
		t.Fatalf("unexpected token metadata: %#v", createdSend.TokenInfo)
	}

	createdFull, err := svc.CreateAPITokenWithContext(context.Background(), auth.User.ID, APITokenInput{
		Name:  "CI Runner",
		Scope: "full",
	})
	if err != nil {
		t.Fatalf("create full API token: %v", err)
	}

	listed, err := svc.ListAPITokensWithContext(context.Background(), auth.User.ID)
	if err != nil || len(listed) != 2 {
		t.Fatalf("expected 2 listed tokens, got len=%d err=%v", len(listed), err)
	}

	now = now.Add(5 * time.Minute)
	authedUser, authedMeta, err := svc.UserForAPITokenWithContext(context.Background(), createdSend.Token)
	if err != nil {
		t.Fatalf("authenticate send token: %v", err)
	}
	if authedUser.ID != auth.User.ID || authedMeta.Scope != "send" || authedMeta.LastUsedAt == nil {
		t.Fatalf("unexpected authenticated user/meta: user=%#v meta=%#v", authedUser, authedMeta)
	}

	// Expire the first token and confirm authentication fails with api_token_expired.
	now = now.Add(2 * time.Hour)
	if _, _, err := svc.UserForAPITokenWithContext(context.Background(), createdSend.Token); !hasAppCode(err, "api_token_expired") {
		t.Fatalf("expected expired token to fail with api_token_expired, got %v", err)
	}

	// Second token has no expiry and remains valid until account deletion or revocation.
	if _, _, err := svc.UserForAPITokenWithContext(context.Background(), createdFull.Token); err != nil {
		t.Fatalf("expected non-expiring token to remain valid, got %v", err)
	}

	// Request & execute account deletion and verify active API tokens are revoked.
	if _, err := svc.RequestAccountDeletionWithContext(context.Background(), auth.User.ID); err != nil {
		t.Fatalf("request account deletion: %v", err)
	}
	if err := svc.ExecuteAccountDeletionWithContext(context.Background(), auth.User.ID); err != nil {
		t.Fatalf("execute account deletion: %v", err)
	}
	if _, _, err := svc.UserForAPITokenWithContext(context.Background(), createdFull.Token); !hasAppCode(err, "api_token_revoked") {
		t.Fatalf("expected token of deleted account to be revoked with api_token_revoked, got %v", err)
	}
}
