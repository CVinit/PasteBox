package app

import (
	"context"
	"errors"
	"time"
)

var (
	ErrStoreNotFound         = errors.New("store record not found")
	ErrStoreConflict         = errors.New("store record conflict")
	ErrOAuthIdentityConflict = errors.Join(errors.New("oauth identity conflict"), ErrStoreConflict)
)

type AuthStores struct {
	Users           UserStore
	Sessions        SessionStore
	Tokens          AuthTokenStore
	LoginFailures   LoginFailureStore
	OAuthIdentities OAuthIdentityStore
	APITokens       APITokenStore
}

func (s AuthStores) configured() bool {
	return s.Users != nil || s.Sessions != nil || s.Tokens != nil || s.LoginFailures != nil || s.OAuthIdentities != nil || s.APITokens != nil
}

type UserStore interface {
	CreateUser(ctx context.Context, user User) error
	UserByID(ctx context.Context, id string) (User, error)
	UserByEmail(ctx context.Context, email string) (User, error)
	ListUsers(ctx context.Context) ([]User, error)
	UpdateUser(ctx context.Context, user User) error
}

type SearchableUserStore interface {
	SearchUsersPage(ctx context.Context, query string, limit int, offset int) ([]User, error)
}

type PagedUserStore interface {
	ListUsersPage(ctx context.Context, limit int, offset int) ([]User, error)
}

type ScheduledDeletionUserStore interface {
	ListUsersDueForDeletion(ctx context.Context, now time.Time, limit int) ([]User, error)
}

type SessionStore interface {
	CreateSession(ctx context.Context, session Session) error
	SessionByID(ctx context.Context, id string) (Session, error)
	RevokeSession(ctx context.Context, id string, revokedAt time.Time) error
	RevokeUserSessions(ctx context.Context, userID string, revokedAt time.Time) (int64, error)
}

type AuthTokenStore interface {
	CreateAuthToken(ctx context.Context, kind string, token AuthToken) error
	AuthToken(ctx context.Context, kind string, hash string) (AuthToken, error)
	ConsumeAuthToken(ctx context.Context, kind string, hash string, usedAt time.Time) (AuthToken, error)
}

type LoginFailureStore interface {
	LoginFailure(ctx context.Context, email string) (LoginFailure, error)
	SaveLoginFailure(ctx context.Context, email string, failure LoginFailure) error
	DeleteLoginFailure(ctx context.Context, email string) error
}

type AtomicLoginFailureStore interface {
	RecordLoginFailure(ctx context.Context, key string, now time.Time) (LoginFailure, error)
}

type OAuthIdentityStore interface {
	LinkOAuthIdentity(ctx context.Context, identity OAuthIdentity) error
	OAuthIdentityByProviderSubject(ctx context.Context, provider string, subject string) (OAuthIdentity, error)
	OAuthIdentitiesByUser(ctx context.Context, userID string) ([]OAuthIdentity, error)
	DeleteOAuthIdentity(ctx context.Context, userID string, provider string) error
}

type BatchOAuthIdentityStore interface {
	OAuthIdentitiesByUsers(ctx context.Context, userIDs []string) (map[string][]OAuthIdentity, error)
}

type APITokenStore interface {
	CreateAPIToken(ctx context.Context, token APIToken) error
	APITokenByHash(ctx context.Context, hash string) (APIToken, error)
	ListAPITokensByUser(ctx context.Context, userID string) ([]APIToken, error)
	TouchAPITokenLastUsed(ctx context.Context, id string, usedAt time.Time) error
	RevokeAPIToken(ctx context.Context, userID string, id string, revokedAt time.Time) error
	RevokeUserAPITokens(ctx context.Context, userID string, revokedAt time.Time) error
}
