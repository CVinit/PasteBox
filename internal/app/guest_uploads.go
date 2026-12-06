package app

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"time"

	"pastebox/internal/plans"
)

type GuestCreatePasteInput struct {
	Token            string
	Title            string
	Text             string
	Tags             []string
	ExpiresInSeconds int64
	TurnstileToken   string
	RemoteIP         string
}

func (s *Service) CreateGuestPasteWithContext(ctx context.Context, input GuestCreatePasteInput) (string, PasteView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg := s.runtimeConfig.GuestUploads
	if !cfg.Enabled {
		return "", PasteView{}, E(http.StatusForbidden, "guest_uploads_disabled", "guest uploads are disabled")
	}
	if cfg.RequireTurnstile {
		if err := s.verifyTurnstileLocked(ctx, input.TurnstileToken, input.RemoteIP); err != nil {
			return "", PasteView{}, err
		}
	}
	token := strings.TrimSpace(input.Token)
	if token == "" {
		token = newToken()
	}
	user, err := s.guestUserForTokenLocked(ctx, token)
	if err != nil {
		return "", PasteView{}, err
	}
	plan := guestPlan(cfg)
	tags := normalizeTags(input.Tags)
	if err := s.ensureCanCreatePasteLocked(ctx, user, plan, PasteInput{Title: input.Title, Text: input.Text, Tags: tags, ExpiresInSeconds: input.ExpiresInSeconds}, 0, 0); err != nil {
		return "", PasteView{}, err
	}
	now := s.now().UTC()
	expiresSeconds := input.ExpiresInSeconds
	if expiresSeconds <= 0 || expiresSeconds > cfg.RetentionSeconds {
		expiresSeconds = cfg.RetentionSeconds
	}
	paste := &Paste{
		ID:         s.newID("gstpst"),
		UserID:     user.ID,
		Title:      strings.TrimSpace(input.Title),
		Text:       input.Text,
		Tags:       tags,
		Status:     "active",
		ScanStatus: "clean",
		ExpiresAt:  now.Add(time.Duration(expiresSeconds) * time.Second),
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if textBytes := int64(len([]byte(paste.Text))); textBytes > 0 {
		if tx, ok := s.transactions.(PasteDailyMetricTransactionStore); ok {
			s.mu.Unlock()
			err := tx.CreatePasteWithDailyMetric(ctx, *paste, now, textBytes)
			s.mu.Lock()
			if err != nil {
				return "", PasteView{}, err
			}
			s.cachePasteLocked(*paste)
			return token, s.viewPasteLocked(paste), nil
		}
		if err := s.recordDailyUploadLocked(ctx, user.ID, textBytes); err != nil {
			return "", PasteView{}, err
		}
	}
	if err := s.createPasteLocked(ctx, paste); err != nil {
		return "", PasteView{}, err
	}
	return token, s.viewPasteLocked(paste), nil
}

func (s *Service) AddGuestAttachmentWithContext(ctx context.Context, token string, pasteID string, fileName string, contentType string, content []byte, turnstileToken string, remoteIP string) (AttachmentView, error) {
	return s.AddGuestAttachmentStreamWithContext(ctx, token, pasteID, fileName, contentType, bytes.NewReader(content), turnstileToken, remoteIP)
}

func (s *Service) CreateGuestShareWithContext(ctx context.Context, token string, pasteID string, input ShareInput) (ShareView, error) {
	passwordHash, err := hashSharePassword(input.Password)
	if err != nil {
		return ShareView{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg := s.runtimeConfig.GuestUploads
	if !cfg.Enabled {
		return ShareView{}, E(http.StatusForbidden, "guest_uploads_disabled", "guest uploads are disabled")
	}
	if input.LoginRequired {
		return ShareView{}, E(http.StatusBadRequest, "guest_share_login_required", "guest shares cannot require login")
	}
	user, err := s.guestUserForTokenLocked(ctx, strings.TrimSpace(token))
	if err != nil {
		return ShareView{}, err
	}
	paste, err := s.pasteByIDLocked(ctx, pasteID)
	if err != nil || paste.UserID != user.ID {
		return ShareView{}, E(http.StatusNotFound, "paste_not_found", "paste not found")
	}
	if !s.isPasteVisibleLocked(paste) {
		return ShareView{}, E(http.StatusGone, "paste_expired", "paste has expired")
	}
	return s.createShareForPasteLocked(ctx, user.ID, paste, input, passwordHash)
}

func guestPlan(cfg GuestUploadConfig) plans.Plan {
	return plans.Plan{
		ID:                       "guest",
		Name:                     "Guest",
		ActivePasteLimit:         cfg.ActivePasteLimit,
		ActiveStorageBytes:       cfg.ActiveStorageBytes,
		SingleTextBytes:          cfg.SingleTextBytes,
		SingleFileBytes:          cfg.SingleFileBytes,
		SinglePasteBytes:         cfg.SinglePasteBytes,
		AttachmentsPerPasteLimit: cfg.AttachmentsPerPasteLimit,
		TagsPerPasteLimit:        0,
		MaxRetentionSeconds:      cfg.RetentionSeconds,
		DailyUploadBytes:         cfg.DailyUploadBytes,
		DailyShareDownloadBytes:  cfg.DailyShareDownloadBytes,
	}
}

func (s *Service) guestUserForTokenLocked(ctx context.Context, token string) (*User, error) {
	if strings.TrimSpace(token) == "" {
		return nil, E(http.StatusUnauthorized, "guest_token_required", "guest token is required")
	}
	hash := tokenHash(token)
	email := "guest+" + hash[:16] + "@" + guestEmailDomain
	if user, err := s.userByEmailLocked(ctx, email); err == nil {
		return user, nil
	} else if !isStoreNotFound(err) && !isAppStatus(err, http.StatusNotFound) {
		return nil, err
	}
	now := s.now().UTC()
	placeholderHash, err := unloginablePasswordHash()
	if err != nil {
		return nil, err
	}
	user := &User{
		ID:            s.newID("gst"),
		Email:         email,
		DisplayName:   "Guest",
		Language:      "en",
		PasswordHash:  placeholderHash,
		Role:          "user",
		EmailVerified: true,
		PlanID:        "free",
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.createUserLocked(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Service) CreateGuestShare(token string, pasteID string, input ShareInput) (ShareView, error) {
	return s.CreateGuestShareWithContext(context.Background(), token, pasteID, input)
}

func (s *Service) AddGuestAttachment(token string, pasteID string, fileName string, contentType string, content []byte, turnstileToken string, remoteIP string) (AttachmentView, error) {
	return s.AddGuestAttachmentWithContext(context.Background(), token, pasteID, fileName, contentType, content, turnstileToken, remoteIP)
}

func (s *Service) CreateGuestPaste(input GuestCreatePasteInput) (string, PasteView, error) {
	return s.CreateGuestPasteWithContext(context.Background(), input)
}
