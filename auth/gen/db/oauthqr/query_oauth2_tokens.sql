-- name: InsertToken :execrows
INSERT INTO oauth2_tokens (
    id,
    refresh_token_id,
    family_id,
    user_id, 
    client_id,
    status,
    scopes,
    access_expires_at,
    refresh_expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
);

-- name: MarkRefreshTokenUsed :execrows
UPDATE oauth2_tokens
SET refresh_token_used_at = NOW()
WHERE refresh_token_id = $1;

-- name: RevokeToken :execrows
UPDATE oauth2_tokens
SET status = 'revoked'
WHERE
    id = $1
    OR refresh_token_id = $1
    OR family_id = $1;

-- name: FindByID :one
SELECT
    id,
    refresh_token_id,
    family_id,
    user_id,
    client_id,
    scopes,
    status,
    access_expires_at,
    refresh_expires_at,
    refresh_token_used_at,
    created_at
FROM oauth2_tokens
WHERE 
    id = $1
    OR refresh_token_id = $1;

-- name: ListTokens :many
SELECT
    t.id,
    t.family_id,
    t.user_id,
    t.refresh_token_id,
    COALESCE(u.username, '')::text AS username,
    t.client_id,
    t.scopes,
    t.status,
    t.access_expires_at,
    t.refresh_expires_at,
    t.refresh_token_used_at,
    t.created_at
FROM oauth2_tokens t
LEFT JOIN users u ON u.id = t.user_id
WHERE (sqlc.narg('q')::text IS NULL
        OR u.username ILIKE '%' || sqlc.narg('q')::text || '%'
        OR t.user_id = sqlc.narg('q')::text)
    AND (sqlc.narg('status')::text IS NULL OR t.status = sqlc.narg('status')::text)
    AND (sqlc.narg('user_id')::text IS NULL OR t.user_id = sqlc.narg('user_id')::text)
ORDER BY t.created_at DESC, t.id
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountTokens :one
SELECT COUNT(*)
FROM oauth2_tokens t
LEFT JOIN users u ON u.id = t.user_id
WHERE (sqlc.narg('q')::text IS NULL
        OR u.username ILIKE '%' || sqlc.narg('q')::text || '%'
        OR t.user_id = sqlc.narg('q')::text)
    AND (sqlc.narg('status')::text IS NULL OR t.status = sqlc.narg('status')::text)
    AND (sqlc.narg('user_id')::text IS NULL OR t.user_id = sqlc.narg('user_id')::text);
