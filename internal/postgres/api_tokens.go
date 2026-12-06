package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"pastebox/internal/app"
)

var ErrAPITokenNotFound = errors.Join(errors.New("postgres api token not found"), app.ErrStoreNotFound)

type APITokenStore struct {
	pool *pgxpool.Pool
}

func NewAPITokenStore(pool *pgxpool.Pool) *APITokenStore {
	return &APITokenStore{pool: pool}
}

func (s *APITokenStore) CreateAPIToken(ctx context.Context, token app.APIToken) error {
	if _, err := s.pool.Exec(ctx, `
INSERT INTO api_tokens (id, user_id, name, token_prefix, token_hash, scope, created_at, expires_at, last_used_at, revoked_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
`, token.ID, token.UserID, token.Name, token.TokenPrefix, token.TokenHash, token.Scope, token.CreatedAt, token.ExpiresAt, token.LastUsedAt, token.RevokedAt); err != nil {
		return fmt.Errorf("create api token: %w", err)
	}
	return nil
}

func (s *APITokenStore) APITokenByHash(ctx context.Context, hash string) (app.APIToken, error) {
	var token app.APIToken
	var expiresAt, lastUsedAt, revokedAt pgtype.Timestamptz
	err := s.pool.QueryRow(ctx, `
SELECT id, user_id, name, token_prefix, token_hash, scope, created_at, expires_at, last_used_at, revoked_at
FROM api_tokens
WHERE token_hash = $1
`, hash).Scan(
		&token.ID,
		&token.UserID,
		&token.Name,
		&token.TokenPrefix,
		&token.TokenHash,
		&token.Scope,
		&token.CreatedAt,
		&expiresAt,
		&lastUsedAt,
		&revokedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return app.APIToken{}, ErrAPITokenNotFound
		}
		return app.APIToken{}, fmt.Errorf("read api token by hash: %w", err)
	}
	token.ExpiresAt = optionalTime(expiresAt)
	token.LastUsedAt = optionalTime(lastUsedAt)
	token.RevokedAt = optionalTime(revokedAt)
	return token, nil
}

func (s *APITokenStore) ListAPITokensByUser(ctx context.Context, userID string) ([]app.APIToken, error) {
	rows, err := s.pool.Query(ctx, `
SELECT id, user_id, name, token_prefix, token_hash, scope, created_at, expires_at, last_used_at, revoked_at
FROM api_tokens
WHERE user_id = $1
ORDER BY created_at DESC, id DESC
`, userID)
	if err != nil {
		return nil, fmt.Errorf("list api tokens by user: %w", err)
	}
	defer rows.Close()

	tokens := make([]app.APIToken, 0)
	for rows.Next() {
		var token app.APIToken
		var expiresAt, lastUsedAt, revokedAt pgtype.Timestamptz
		if err := rows.Scan(
			&token.ID,
			&token.UserID,
			&token.Name,
			&token.TokenPrefix,
			&token.TokenHash,
			&token.Scope,
			&token.CreatedAt,
			&expiresAt,
			&lastUsedAt,
			&revokedAt,
		); err != nil {
			return nil, fmt.Errorf("scan api token: %w", err)
		}
		token.ExpiresAt = optionalTime(expiresAt)
		token.LastUsedAt = optionalTime(lastUsedAt)
		token.RevokedAt = optionalTime(revokedAt)
		tokens = append(tokens, token)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate api tokens: %w", err)
	}
	return tokens, nil
}

func (s *APITokenStore) TouchAPITokenLastUsed(ctx context.Context, id string, usedAt time.Time) error {
	if _, err := s.pool.Exec(ctx, `
UPDATE api_tokens
SET last_used_at = $2
WHERE id = $1
`, id, usedAt); err != nil {
		return fmt.Errorf("touch api token last_used_at: %w", err)
	}
	return nil
}

func (s *APITokenStore) RevokeAPIToken(ctx context.Context, userID string, id string, revokedAt time.Time) error {
	tag, err := s.pool.Exec(ctx, `
UPDATE api_tokens
SET revoked_at = $3
WHERE id = $2 AND user_id = $1 AND revoked_at IS NULL
`, userID, id, revokedAt)
	if err != nil {
		return fmt.Errorf("revoke api token: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrAPITokenNotFound
	}
	return nil
}

func (s *APITokenStore) RevokeUserAPITokens(ctx context.Context, userID string, revokedAt time.Time) error {
	if _, err := s.pool.Exec(ctx, `
UPDATE api_tokens
SET revoked_at = $2
WHERE user_id = $1 AND revoked_at IS NULL
`, userID, revokedAt); err != nil {
		return fmt.Errorf("revoke user api tokens: %w", err)
	}
	return nil
}
