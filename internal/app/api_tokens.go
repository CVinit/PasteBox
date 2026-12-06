package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"sort"
	"strings"
	"time"
)

const (
	APITokenPrefix            = "pbx_"
	MaxActiveAPITokensPerUser = 20
	MaxAPITokenDuration       = 365 * 24 * time.Hour
)

type APIToken struct {
	ID          string
	UserID      string
	Name        string
	TokenPrefix string
	TokenHash   string
	Scope       string
	CreatedAt   time.Time
	ExpiresAt   *time.Time
	LastUsedAt  *time.Time
	RevokedAt   *time.Time
}

type APITokenView struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	TokenPrefix string     `json:"tokenPrefix"`
	Scope       string     `json:"scope"`
	CreatedAt   time.Time  `json:"createdAt"`
	ExpiresAt   *time.Time `json:"expiresAt,omitempty"`
	LastUsedAt  *time.Time `json:"lastUsedAt,omitempty"`
	RevokedAt   *time.Time `json:"revokedAt,omitempty"`
	Expired     bool       `json:"expired"`
}

type CreatedAPIToken struct {
	Token     string       `json:"token"`
	TokenInfo APITokenView `json:"tokenInfo"`
}

type APITokenInput struct {
	Name             string `json:"name"`
	Scope            string `json:"scope"`
	ExpiresInSeconds int64  `json:"expiresInSeconds"`
}

func normalizeAPITokenScope(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "send":
		return "send", true
	case "read":
		return "read", true
	case "full":
		return "full", true
	default:
		return "", false
	}
}

func hashAPIToken(raw string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(raw)))
	return hex.EncodeToString(sum[:])
}

func generatePlainAPIToken() (string, string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", "", err
	}
	raw := APITokenPrefix + base64.RawURLEncoding.EncodeToString(buf[:])
	prefix := raw
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}
	return raw, prefix, nil
}

func viewAPIToken(token APIToken, now time.Time) APITokenView {
	expired := token.ExpiresAt != nil && !token.ExpiresAt.After(now)
	return APITokenView{
		ID:          token.ID,
		Name:        token.Name,
		TokenPrefix: token.TokenPrefix,
		Scope:       token.Scope,
		CreatedAt:   token.CreatedAt,
		ExpiresAt:   token.ExpiresAt,
		LastUsedAt:  token.LastUsedAt,
		RevokedAt:   token.RevokedAt,
		Expired:     expired,
	}
}

func (s *Service) ListAPITokensWithContext(ctx context.Context, userID string) ([]APITokenView, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	s.mu.Lock()
	if _, err := s.activeUserLocked(ctx, userID); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	now := s.now().UTC()
	store := s.auth.APITokens
	if store != nil {
		s.mu.Unlock()
		records, err := store.ListAPITokensByUser(ctx, userID)
		if err != nil {
			return nil, err
		}
		views := make([]APITokenView, 0, len(records))
		for _, record := range records {
			if record.RevokedAt != nil {
				continue
			}
			views = append(views, viewAPIToken(record, now))
		}
		return views, nil
	}

	records := make([]APIToken, 0)
	for _, token := range s.apiTokensByID {
		if token != nil && token.UserID == userID && token.RevokedAt == nil {
			records = append(records, *token)
		}
	}
	s.mu.Unlock()

	sort.Slice(records, func(i, j int) bool {
		if records[i].CreatedAt.Equal(records[j].CreatedAt) {
			return records[i].ID > records[j].ID
		}
		return records[i].CreatedAt.After(records[j].CreatedAt)
	})
	views := make([]APITokenView, 0, len(records))
	for _, record := range records {
		views = append(views, viewAPIToken(record, now))
	}
	return views, nil
}

func (s *Service) CreateAPITokenWithContext(ctx context.Context, userID string, input APITokenInput) (CreatedAPIToken, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return CreatedAPIToken{}, E(http.StatusBadRequest, "invalid_token_name", "API token name is required")
	}
	if len([]rune(name)) > 80 {
		return CreatedAPIToken{}, E(http.StatusBadRequest, "invalid_token_name", "API token name must be 80 characters or fewer")
	}
	scope, ok := normalizeAPITokenScope(input.Scope)
	if !ok {
		return CreatedAPIToken{}, E(http.StatusBadRequest, "invalid_token_scope", "API token scope must be send, read, or full")
	}
	if input.ExpiresInSeconds < 0 {
		return CreatedAPIToken{}, E(http.StatusBadRequest, "invalid_token_expiry", "API token expiry cannot be negative")
	}
	if input.ExpiresInSeconds > int64(MaxAPITokenDuration/time.Second) {
		return CreatedAPIToken{}, E(http.StatusBadRequest, "invalid_token_expiry", "API token expiry cannot exceed 365 days")
	}

	raw, prefix, err := generatePlainAPIToken()
	if err != nil {
		return CreatedAPIToken{}, E(http.StatusInternalServerError, "token_generation_failed", "could not generate API token")
	}
	hash := hashAPIToken(raw)

	s.mu.Lock()
	if _, err := s.activeUserLocked(ctx, userID); err != nil {
		s.mu.Unlock()
		return CreatedAPIToken{}, err
	}
	now := s.now().UTC()
	var expiresAt *time.Time
	if input.ExpiresInSeconds > 0 {
		exp := now.Add(time.Duration(input.ExpiresInSeconds) * time.Second)
		expiresAt = &exp
	}
	tokenID := s.newID("tok")
	record := APIToken{
		ID:          tokenID,
		UserID:      userID,
		Name:        name,
		TokenPrefix: prefix,
		TokenHash:   hash,
		Scope:       scope,
		CreatedAt:   now,
		ExpiresAt:   expiresAt,
	}

	store := s.auth.APITokens
	if store != nil {
		s.mu.Unlock()
		existing, listErr := store.ListAPITokensByUser(ctx, userID)
		if listErr != nil {
			return CreatedAPIToken{}, listErr
		}
		activeCount := 0
		for _, item := range existing {
			if item.RevokedAt == nil && (item.ExpiresAt == nil || item.ExpiresAt.After(now)) {
				activeCount++
			}
		}
		if activeCount >= MaxActiveAPITokensPerUser {
			return CreatedAPIToken{}, E(http.StatusForbidden, "api_token_limit", "active API token limit reached")
		}
		if err := store.CreateAPIToken(ctx, record); err != nil {
			return CreatedAPIToken{}, err
		}
		s.mu.Lock()
		_ = s.auditLocked(ctx, userID, "account.api_token_created", record.ID, map[string]any{
			"name":  record.Name,
			"scope": record.Scope,
		})
		s.mu.Unlock()
		return CreatedAPIToken{
			Token:     raw,
			TokenInfo: viewAPIToken(record, now),
		}, nil
	}

	activeCount := 0
	for _, item := range s.apiTokensByID {
		if item != nil && item.UserID == userID && item.RevokedAt == nil && (item.ExpiresAt == nil || item.ExpiresAt.After(now)) {
			activeCount++
		}
	}
	if activeCount >= MaxActiveAPITokensPerUser {
		s.mu.Unlock()
		return CreatedAPIToken{}, E(http.StatusForbidden, "api_token_limit", "active API token limit reached")
	}
	stored := record
	s.apiTokensByID[stored.ID] = &stored
	s.apiTokenIDByHash[stored.TokenHash] = stored.ID
	_ = s.auditLocked(ctx, userID, "account.api_token_created", stored.ID, map[string]any{
		"name":  stored.Name,
		"scope": stored.Scope,
	})
	s.mu.Unlock()

	return CreatedAPIToken{
		Token:     raw,
		TokenInfo: viewAPIToken(record, now),
	}, nil
}

func (s *Service) RevokeAPITokenWithContext(ctx context.Context, userID string, tokenID string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	tokenID = strings.TrimSpace(tokenID)
	if tokenID == "" {
		return E(http.StatusNotFound, "api_token_not_found", "API token not found")
	}

	s.mu.Lock()
	if _, err := s.activeUserLocked(ctx, userID); err != nil {
		s.mu.Unlock()
		return err
	}
	now := s.now().UTC()
	store := s.auth.APITokens
	if store != nil {
		s.mu.Unlock()
		if err := store.RevokeAPIToken(ctx, userID, tokenID, now); err != nil {
			if isStoreNotFound(err) {
				return E(http.StatusNotFound, "api_token_not_found", "API token not found")
			}
			return err
		}
		s.mu.Lock()
		_ = s.auditLocked(ctx, userID, "account.api_token_revoked", tokenID, nil)
		s.mu.Unlock()
		return nil
	}

	target := s.apiTokensByID[tokenID]
	if target == nil || target.UserID != userID || target.RevokedAt != nil {
		s.mu.Unlock()
		return E(http.StatusNotFound, "api_token_not_found", "API token not found")
	}
	target.RevokedAt = &now
	_ = s.auditLocked(ctx, userID, "account.api_token_revoked", tokenID, nil)
	s.mu.Unlock()
	return nil
}

func (s *Service) UserForAPITokenWithContext(ctx context.Context, rawToken string) (UserView, APITokenView, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	trimmed := strings.TrimSpace(rawToken)
	if !strings.HasPrefix(trimmed, APITokenPrefix) || len(trimmed) < len(APITokenPrefix)+16 {
		return UserView{}, APITokenView{}, E(http.StatusUnauthorized, "invalid_api_token", "API token is invalid")
	}
	hash := hashAPIToken(trimmed)

	s.mu.Lock()
	now := s.now().UTC()
	store := s.auth.APITokens
	if store != nil {
		s.mu.Unlock()
		record, err := store.APITokenByHash(ctx, hash)
		if err != nil {
			if isStoreNotFound(err) {
				return UserView{}, APITokenView{}, E(http.StatusUnauthorized, "invalid_api_token", "API token is invalid")
			}
			return UserView{}, APITokenView{}, err
		}
		if record.RevokedAt != nil {
			return UserView{}, APITokenView{}, E(http.StatusUnauthorized, "api_token_revoked", "API token has been revoked")
		}
		if record.ExpiresAt != nil && !record.ExpiresAt.After(now) {
			return UserView{}, APITokenView{}, E(http.StatusUnauthorized, "api_token_expired", "API token has expired")
		}
		if record.LastUsedAt == nil || now.Sub(*record.LastUsedAt) >= time.Minute {
			_ = store.TouchAPITokenLastUsed(ctx, record.ID, now)
			record.LastUsedAt = &now
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		user, err := s.activeUserLocked(ctx, record.UserID)
		if err != nil {
			return UserView{}, APITokenView{}, err
		}
		userView, err := s.viewUserLocked(ctx, user)
		if err != nil {
			return UserView{}, APITokenView{}, err
		}
		return userView, viewAPIToken(record, now), nil
	}

	defer s.mu.Unlock()
	id := s.apiTokenIDByHash[hash]
	record := s.apiTokensByID[id]
	if record == nil {
		return UserView{}, APITokenView{}, E(http.StatusUnauthorized, "invalid_api_token", "API token is invalid")
	}
	if record.RevokedAt != nil {
		return UserView{}, APITokenView{}, E(http.StatusUnauthorized, "api_token_revoked", "API token has been revoked")
	}
	if record.ExpiresAt != nil && !record.ExpiresAt.After(now) {
		return UserView{}, APITokenView{}, E(http.StatusUnauthorized, "api_token_expired", "API token has expired")
	}
	user, err := s.activeUserLocked(ctx, record.UserID)
	if err != nil {
		return UserView{}, APITokenView{}, err
	}
	if record.LastUsedAt == nil || now.Sub(*record.LastUsedAt) >= time.Minute {
		usedAt := now
		record.LastUsedAt = &usedAt
	}
	userView, err := s.viewUserLocked(ctx, user)
	if err != nil {
		return UserView{}, APITokenView{}, err
	}
	return userView, viewAPIToken(*record, now), nil
}

func (s *Service) revokeUserAPITokensLocked(ctx context.Context, userID string, revokedAt time.Time) error {
	if s.auth.APITokens != nil {
		store := s.auth.APITokens
		s.mu.Unlock()
		err := store.RevokeUserAPITokens(ctx, userID, revokedAt)
		s.mu.Lock()
		if err != nil {
			return err
		}
	}
	for _, token := range s.apiTokensByID {
		if token != nil && token.UserID == userID && token.RevokedAt == nil {
			revoked := revokedAt
			token.RevokedAt = &revoked
		}
	}
	return nil
}
