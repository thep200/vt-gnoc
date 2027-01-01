-- name: LockEmployee :one
SELECT user_id FROM employees WHERE user_id = $1 FOR UPDATE;

-- name: HasOverlappingDelegation :one
SELECT EXISTS (
    SELECT 1 FROM delegations
    WHERE delegator_id = $1 AND revoked_at IS NULL
        AND starts_at < sqlc.arg('ends_at') AND ends_at > sqlc.arg('starts_at')
);

-- name: InsertDelegation :one
INSERT INTO delegations (id, delegator_id, delegate_id, starts_at, ends_at, reason)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetDelegation :one
SELECT * FROM delegations WHERE id = $1;

-- name: RevokeDelegation :one
UPDATE delegations SET revoked_at = NOW()
WHERE id = $1 AND revoked_at IS NULL AND ends_at > NOW()
RETURNING *;

-- name: ListGivenDelegations :many
SELECT * FROM delegations WHERE delegator_id = $1 ORDER BY starts_at DESC, id DESC LIMIT 50;

-- name: ListReceivedDelegations :many
SELECT * FROM delegations
WHERE delegate_id = $1 AND revoked_at IS NULL AND ends_at > NOW()
ORDER BY starts_at, id;

-- name: ListActiveDelegations :many
SELECT delegator_id, delegate_id FROM delegations
WHERE revoked_at IS NULL AND starts_at <= NOW() AND ends_at > NOW();
