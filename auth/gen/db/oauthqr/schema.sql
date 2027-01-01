-- users, departments, roles, permissions
CREATE TABLE IF NOT EXISTS users (
    id               VARCHAR(50) PRIMARY KEY,
    email            VARCHAR(255) UNIQUE DEFAULT NULL,
    username         VARCHAR(100) UNIQUE NOT NULL,
    full_name        VARCHAR(255) DEFAULT NULL,
    password         VARCHAR(255) NOT NULL,
    status           VARCHAR(20) NOT NULL,
    must_change_pass BOOLEAN DEFAULT TRUE,
    created_at       TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    source           VARCHAR(20) NOT NULL DEFAULT 'local',
    disabled_by_sync BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS departments (
    id                    VARCHAR(100) PRIMARY KEY,
    name                  VARCHAR(255) NOT NULL,
    description           TEXT,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    parent_id             VARCHAR(100) REFERENCES departments (id),
    unit_type             VARCHAR(20) NOT NULL DEFAULT 'DEPARTMENT',
    external_id           VARCHAR(512) UNIQUE,
    source                VARCHAR(20) NOT NULL DEFAULT 'local',
    is_active             BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS user_departments (
    user_id               VARCHAR(100) NOT NULL,
    department_id         VARCHAR(100) NOT NULL,
    is_primary            BOOLEAN NOT NULL DEFAULT TRUE,
    position_title        VARCHAR(255) NOT NULL DEFAULT '',
    PRIMARY KEY (user_id, department_id)
);

CREATE TABLE IF NOT EXISTS department_managers (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    department_id         VARCHAR(100) NOT NULL,
    user_id               VARCHAR(50) NOT NULL,
    source                VARCHAR(20) NOT NULL,
    assigned_by           VARCHAR(50),
    valid_from            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    valid_to              TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS directory_sync_runs (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    started_at            TIMESTAMPTZ NOT NULL,
    finished_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    status                VARCHAR(20) NOT NULL,
    units                 INT NOT NULL DEFAULT 0,
    users                 INT NOT NULL DEFAULT 0,
    units_deactivated     INT NOT NULL DEFAULT 0,
    users_deactivated     INT NOT NULL DEFAULT 0,
    units_without_head    INT NOT NULL DEFAULT 0,
    error                 TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS roles (
    id                    VARCHAR(100) PRIMARY KEY,
    name                  VARCHAR(100) NOT NULL UNIQUE,
    description           TEXT,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id               VARCHAR(100) NOT NULL,
    role_id               VARCHAR(100) NOT NULL,
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE IF NOT EXISTS permissions (
    id                    VARCHAR(100) PRIMARY KEY,
    code                  VARCHAR(100) NOT NULL UNIQUE,
    name                  VARCHAR(100) NOT NULL UNIQUE,
    description           TEXT,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id               VARCHAR(100) NOT NULL,
    permission_id         VARCHAR(100) NOT NULL,
    PRIMARY KEY (role_id, permission_id)
);

-- oauth2_tokens
CREATE TABLE IF NOT EXISTS oauth2_tokens (
    id                    VARCHAR(100) PRIMARY KEY,
    refresh_token_id      VARCHAR(100) NOT NULL UNIQUE,
    family_id             VARCHAR(100) NOT NULL,
    user_id               VARCHAR(50) NOT NULL,
    client_id             VARCHAR(100) NOT NULL,
    scopes                TEXT[],
    status                VARCHAR(20) NOT NULL DEFAULT 'active',
    access_expires_at     TIMESTAMPTZ NOT NULL,
    refresh_expires_at    TIMESTAMPTZ NOT NULL,
    refresh_token_used_at TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_oauth2_tokens_status CHECK (status IN ('active', 'used', 'revoked'))
);

-- Indexes
CREATE INDEX idx_oauth2_tokens_user_id ON oauth2_tokens(user_id);
CREATE INDEX idx_oauth2_tokens_family_id ON oauth2_tokens(family_id);
CREATE INDEX idx_oauth2_tokens_refresh_token_id ON oauth2_tokens(refresh_token_id);
CREATE INDEX idx_oauth2_tokens_status_expires ON oauth2_tokens(status, refresh_expires_at);
CREATE INDEX idx_oauth2_tokens_family_status ON oauth2_tokens(family_id, status);

-- Comment
COMMENT ON COLUMN oauth2_tokens.status IS 'active | used | revoked';

-- user_mfas
CREATE TABLE IF NOT EXISTS user_mfas (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(50) UNIQUE NOT NULL,
    method VARCHAR(50) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    secret VARCHAR(255),
    recovery_codes TEXT[],
    verified_at TIMESTAMPTZ DEFAULT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
