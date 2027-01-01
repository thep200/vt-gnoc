-- name: InsertRequest :one
INSERT INTO requests (id, code, service_type_id, form_version_id, requester_id, requester_unit_id, handling_unit_id,
    title, reason, priority, form_data)
VALUES ($1, 'SR-' || to_char(NOW(), 'YYYY') || '-' || lpad(nextval('request_code_seq')::text, 6, '0'),
    $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: GetRequest :one
SELECT * FROM requests WHERE id = $1;

-- name: LockRequest :one
SELECT * FROM requests WHERE id = $1 FOR UPDATE;

-- name: UpdateRequest :execrows
UPDATE requests
SET form_version_id = $3, workflow_id = $4, requester_unit_id = $5, handling_unit_id = $6, handler_id = $7,
    title = $8, reason = $9, priority = $10, form_data = $11, status = $12, round = $13, resolution = $14,
    submitted_at = $15, approved_at = $16, resolved_at = $17, version = version + 1
WHERE id = $1 AND version = $2;

-- name: ListRequests :many
SELECT * FROM requests r
WHERE (sqlc.narg('requester_id')::text IS NULL OR r.requester_id = sqlc.narg('requester_id'))
    AND (sqlc.narg('handler_id')::text IS NULL OR r.handler_id = sqlc.narg('handler_id'))
    AND (sqlc.arg('any_unit')::boolean OR r.handling_unit_id = ANY(sqlc.arg('unit_ids')::text[]))
    AND r.status = ANY(sqlc.arg('statuses')::text[])
ORDER BY COALESCE(r.submitted_at, r.created_at) DESC, r.id DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountRequests :one
SELECT COUNT(*) FROM requests r
WHERE (sqlc.narg('requester_id')::text IS NULL OR r.requester_id = sqlc.narg('requester_id'))
    AND (sqlc.narg('handler_id')::text IS NULL OR r.handler_id = sqlc.narg('handler_id'))
    AND (sqlc.arg('any_unit')::boolean OR r.handling_unit_id = ANY(sqlc.arg('unit_ids')::text[]))
    AND r.status = ANY(sqlc.arg('statuses')::text[]);

-- name: ListExpiredResolved :many
SELECT id FROM requests WHERE status = 'resolved' AND resolved_at < sqlc.arg('before')::timestamptz
ORDER BY resolved_at LIMIT 100;

-- name: InsertStep :exec
INSERT INTO request_steps (id, request_id, round, step_no, name, mode, rules, status, sla_hours)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: ListSteps :many
SELECT * FROM request_steps WHERE request_id = $1 AND round = $2 ORDER BY step_no;

-- name: ListCurrentSteps :many
SELECT s.* FROM request_steps s
JOIN requests r ON r.id = s.request_id AND r.round = s.round
WHERE s.request_id = ANY(sqlc.arg('request_ids')::uuid[])
ORDER BY s.request_id, s.step_no;

-- name: SetStepStatus :exec
-- Becoming active starts the clock, in calendar hours; the reminder falls due at 80% of the time (48 minutes per hour).
UPDATE request_steps
SET status = sqlc.arg('status')::text, block_reason = sqlc.arg('block_reason'),
    activated_at = CASE WHEN sqlc.arg('status')::text IN ('active', 'blocked') THEN NOW() ELSE activated_at END,
    due_at = CASE sqlc.arg('status')::text
        WHEN 'active' THEN NOW() + sla_hours * INTERVAL '1 hour' WHEN 'blocked' THEN NULL ELSE due_at END,
    remind_at = CASE sqlc.arg('status')::text
        WHEN 'active' THEN NOW() + sla_hours * INTERVAL '48 minutes' ELSE NULL END
WHERE id = sqlc.arg('id');

-- name: ListDueReminders :many
SELECT s.request_id FROM request_steps s
JOIN requests r ON r.id = s.request_id AND r.round = s.round AND r.status = 'pending_approval'
WHERE s.status = 'active' AND s.remind_at <= NOW()
ORDER BY s.remind_at LIMIT 100;

-- name: TakeReminder :execrows
UPDATE request_steps SET remind_at = NULL WHERE id = $1 AND status = 'active' AND remind_at <= NOW();

-- name: UpsertTask :execrows
INSERT INTO approval_tasks (id, step_id, assignee_id, delegated_from_id) VALUES ($1, $2, $3, $4)
ON CONFLICT (step_id, assignee_id) DO UPDATE
SET status = 'pending', acted_at = NULL, delegated_from_id = EXCLUDED.delegated_from_id
WHERE approval_tasks.status = 'cancelled';

-- name: ListTasks :many
SELECT * FROM approval_tasks WHERE step_id = ANY(sqlc.arg('step_ids')::uuid[]) ORDER BY created_at, id;

-- name: GetTaskWithRequest :one
SELECT t.id, t.step_id, t.assignee_id, t.status, s.request_id, s.round
FROM approval_tasks t JOIN request_steps s ON s.id = t.step_id
WHERE t.id = $1;

-- name: ActOnTask :execrows
UPDATE approval_tasks SET status = $2, comment = $3, acted_at = NOW() WHERE id = $1 AND status = 'pending';

-- name: CancelPendingTasks :exec
UPDATE approval_tasks SET status = 'cancelled', acted_at = NOW() WHERE step_id = $1 AND status = 'pending';

-- name: HasTaskOnRequest :one
SELECT EXISTS (
    SELECT 1 FROM approval_tasks t JOIN request_steps s ON s.id = t.step_id
    WHERE s.request_id = sqlc.arg('request_id') AND (t.assignee_id = sqlc.arg('user_id') OR t.delegated_from_id = sqlc.arg('user_id'))
);

-- name: ListPendingApprovals :many
SELECT t.id AS task_id, t.delegated_from_id, s.request_id, s.step_no, s.activated_at,
    (SELECT COUNT(*) FROM request_steps x WHERE x.request_id = s.request_id AND x.round = s.round)::int AS total_steps
FROM approval_tasks t
JOIN request_steps s ON s.id = t.step_id AND s.status = 'active'
JOIN requests r ON r.id = s.request_id AND r.round = s.round AND r.status = 'pending_approval'
WHERE t.assignee_id = $1 AND t.status = 'pending'
ORDER BY s.activated_at, t.id;

-- name: ListBlocked :many
SELECT s.request_id, s.step_no, s.block_reason
FROM request_steps s
JOIN requests r ON r.id = s.request_id AND r.round = s.round AND r.status = 'pending_approval'
WHERE s.status = 'blocked'
ORDER BY s.activated_at;

-- name: ListRequestsByIDs :many
SELECT * FROM requests WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: InsertComment :exec
INSERT INTO request_comments (request_id, author_id, body) VALUES ($1, $2, $3);

-- name: ListComments :many
SELECT * FROM request_comments WHERE request_id = $1 ORDER BY id;

-- name: InsertEvent :exec
INSERT INTO request_events (request_id, actor_id, action, comment) VALUES ($1, $2, $3, $4);

-- name: ListEvents :many
SELECT * FROM request_events WHERE request_id = $1 ORDER BY id;
