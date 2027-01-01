-- name: ReportRequests :many
-- Requests by the time they were last submitted; drafts have none.
-- A request is overdue when any of its approval steps, in any round, passed its deadline.
-- Steps skipped because the request was cancelled had no decision and do not count.
-- A closed step ended with the last action on its tasks; an active one is still running.
SELECT r.handling_unit_id, r.service_type_id, t.name AS service_type_name,
    COUNT(*) AS total,
    COUNT(r.approved_at) AS approved,
    COALESCE(SUM(EXTRACT(EPOCH FROM r.approved_at - r.submitted_at)), 0)::float8 AS approval_seconds,
    COUNT(r.resolved_at) AS resolved,
    COALESCE(SUM(EXTRACT(EPOCH FROM r.resolved_at - r.approved_at)), 0)::float8 AS handling_seconds,
    COUNT(*) FILTER (WHERE d.steps > 0) AS with_deadline,
    COUNT(*) FILTER (WHERE d.late) AS overdue
FROM requests r
JOIN service_types t ON t.id = r.service_type_id
CROSS JOIN LATERAL (
    SELECT COUNT(*) AS steps, BOOL_OR(s.due_at < CASE WHEN s.status = 'active' THEN NOW() ELSE
        (SELECT MAX(a.acted_at) FROM approval_tasks a WHERE a.step_id = s.id) END) AS late
    FROM request_steps s
    WHERE s.request_id = r.id AND s.due_at IS NOT NULL AND s.status <> 'skipped'
) d
WHERE r.submitted_at >= sqlc.arg('since')::timestamptz AND r.submitted_at < sqlc.arg('before')::timestamptz
    AND (sqlc.arg('any_unit')::boolean OR r.handling_unit_id = ANY(sqlc.arg('unit_ids')::text[]))
GROUP BY r.handling_unit_id, r.service_type_id, t.name
ORDER BY t.name, r.service_type_id, r.handling_unit_id;
