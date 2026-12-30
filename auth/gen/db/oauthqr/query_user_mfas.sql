-- name: CreateUserMFA :execrows
INSERT INTO user_mfas (user_id, method, secret)
VALUES ($1, $2, $3)
ON CONFLICT (user_id) DO NOTHING;

-- name: GetUserMFA :one
SELECT *
FROM user_mfas
WHERE user_id = $1;

-- name: EnableUserMFA :execrows
UPDATE user_mfas
SET
    enabled = TRUE,
    recovery_codes = $2,
    updated_at = CURRENT_TIMESTAMP,
    verified_at = CURRENT_TIMESTAMP
WHERE user_id = $1;

-- name: UpdateRecoveryCodes :execrows
UPDATE user_mfas
SET
    recovery_codes = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE user_id = $1;

-- name: DeleteUserMFA :execrows
DELETE FROM user_mfas
WHERE user_id = $1;
