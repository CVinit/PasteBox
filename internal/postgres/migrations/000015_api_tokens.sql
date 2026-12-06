CREATE TABLE IF NOT EXISTS api_tokens (
    id text PRIMARY KEY,
    user_id text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name text NOT NULL,
    token_prefix text NOT NULL,
    token_hash text NOT NULL UNIQUE,
    scope text NOT NULL CHECK (scope IN ('send', 'read', 'full')),
    created_at timestamptz NOT NULL,
    expires_at timestamptz,
    last_used_at timestamptz,
    revoked_at timestamptz
);

CREATE INDEX IF NOT EXISTS api_tokens_user_created_idx
    ON api_tokens (user_id, created_at DESC);
