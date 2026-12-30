CREATE TABLE IF NOT EXISTS user_mfas (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        VARCHAR(50) UNIQUE NOT NULL,
    method         VARCHAR(50) NOT NULL,
    enabled        BOOLEAN NOT NULL DEFAULT FALSE,
    secret         VARCHAR(255),
    recovery_codes TEXT[],
    verified_at    TIMESTAMPTZ DEFAULT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
