CREATE TABLE IF NOT EXISTS oauth2_tokens (
    id                    VARCHAR(100) PRIMARY KEY,
    refresh_token_id      VARCHAR(100) NOT NULL UNIQUE,
    family_id             VARCHAR(100) NOT NULL,
    user_id               VARCHAR(50) NOT NULL,
    client_id             VARCHAR(100) NOT NULL,
    scopes                TEXT[],
    status                VARCHAR(20) NOT NULL,
    access_expires_at     TIMESTAMPTZ NOT NULL,
    refresh_expires_at    TIMESTAMPTZ NOT NULL,
    refresh_token_used_at TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_oauth2_tokens_user_id ON oauth2_tokens(user_id);
CREATE INDEX idx_oauth2_tokens_family_id ON oauth2_tokens(family_id);
CREATE INDEX idx_oauth2_tokens_refresh_token_id ON oauth2_tokens(refresh_token_id);
CREATE INDEX idx_oauth2_tokens_status_expires ON oauth2_tokens(status, refresh_expires_at);
CREATE INDEX idx_oauth2_tokens_family_status ON oauth2_tokens(family_id, status);
