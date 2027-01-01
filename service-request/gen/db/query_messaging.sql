-- name: InsertOutbox :exec
INSERT INTO outbox_events (id, topic, message_key, payload) VALUES ($1, $2, $3, $4);

-- name: TryLockRelay :one
SELECT pg_try_advisory_xact_lock(hashtext('sr.outbox'));

-- name: ListUnpublished :many
SELECT * FROM outbox_events WHERE published_at IS NULL ORDER BY seq LIMIT $1;

-- name: MarkPublished :exec
UPDATE outbox_events SET published_at = NOW() WHERE seq = ANY(sqlc.arg('seqs')::bigint[]);

-- name: DeleteOldOutbox :exec
DELETE FROM outbox_events WHERE published_at < sqlc.arg('before')::timestamptz;

-- name: MarkProcessed :execrows
INSERT INTO processed_events (consumer, event_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: DeleteOldProcessed :exec
DELETE FROM processed_events WHERE processed_at < sqlc.arg('before')::timestamptz;

-- name: ReserveIdempotencyKey :execrows
INSERT INTO idempotency_keys (user_id, key, request_hash) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: GetIdempotencyKey :one
SELECT * FROM idempotency_keys WHERE user_id = $1 AND key = $2;

-- name: SaveIdempotentResponse :exec
UPDATE idempotency_keys SET response = $3 WHERE user_id = $1 AND key = $2;

-- name: ReleaseIdempotencyKey :exec
DELETE FROM idempotency_keys WHERE user_id = $1 AND key = $2 AND response IS NULL;

-- name: DeleteOldIdempotencyKeys :exec
DELETE FROM idempotency_keys WHERE created_at < sqlc.arg('before')::timestamptz;
