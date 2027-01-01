-- name: LockOrg :exec
SELECT pg_advisory_xact_lock(hashtext('sr.org'));

-- name: UpsertUnits :exec
INSERT INTO org_units AS t (id, parent_id, name, unit_type, head_user_id, head_source)
SELECT u.id, NULLIF(u.parent_id, ''), u.name, u.unit_type, NULLIF(u.head_user_id, ''), NULLIF(u.head_source, '')
FROM (
    SELECT unnest(sqlc.arg('ids')::text[]) AS id, unnest(sqlc.arg('parent_ids')::text[]) AS parent_id,
        unnest(sqlc.arg('names')::text[]) AS name, unnest(sqlc.arg('unit_types')::text[]) AS unit_type,
        unnest(sqlc.arg('head_user_ids')::text[]) AS head_user_id, unnest(sqlc.arg('head_sources')::text[]) AS head_source
) u
ON CONFLICT (id) DO UPDATE
SET parent_id = EXCLUDED.parent_id, name = EXCLUDED.name, unit_type = EXCLUDED.unit_type,
    head_user_id = EXCLUDED.head_user_id, head_source = EXCLUDED.head_source, is_active = TRUE
WHERE (t.parent_id, t.name, t.unit_type, t.head_user_id, t.head_source, t.is_active)
    IS DISTINCT FROM (EXCLUDED.parent_id, EXCLUDED.name, EXCLUDED.unit_type, EXCLUDED.head_user_id, EXCLUDED.head_source, TRUE);

-- name: DeactivateMissingUnits :exec
UPDATE org_units SET is_active = FALSE WHERE is_active AND id <> ALL(sqlc.arg('ids')::text[]);

-- name: UpsertEmployees :exec
INSERT INTO employees AS t (user_id, username, full_name, email, title, unit_id)
SELECT e.user_id, e.username, e.full_name, e.email, e.title, NULLIF(e.unit_id, '')
FROM (
    SELECT unnest(sqlc.arg('user_ids')::text[]) AS user_id, unnest(sqlc.arg('usernames')::text[]) AS username,
        unnest(sqlc.arg('full_names')::text[]) AS full_name, unnest(sqlc.arg('emails')::text[]) AS email,
        unnest(sqlc.arg('titles')::text[]) AS title, unnest(sqlc.arg('unit_ids')::text[]) AS unit_id
) e
ON CONFLICT (user_id) DO UPDATE
SET username = EXCLUDED.username, full_name = EXCLUDED.full_name, email = EXCLUDED.email,
    title = EXCLUDED.title, unit_id = EXCLUDED.unit_id, is_active = TRUE
WHERE (t.username, t.full_name, t.email, t.title, t.unit_id, t.is_active)
    IS DISTINCT FROM (EXCLUDED.username, EXCLUDED.full_name, EXCLUDED.email, EXCLUDED.title, EXCLUDED.unit_id, TRUE);

-- name: DeactivateMissingEmployees :exec
UPDATE employees SET is_active = FALSE WHERE is_active AND user_id <> ALL(sqlc.arg('user_ids')::text[]);

-- name: UpsertRole :exec
INSERT INTO roles (id, name, user_ids) VALUES ($1, $2, $3)
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, user_ids = EXCLUDED.user_ids;

-- name: DeleteMissingRoles :exec
DELETE FROM roles WHERE id <> ALL(sqlc.arg('ids')::text[]);

-- name: ListUnits :many
SELECT * FROM org_units ORDER BY name, id;

-- name: ListEmployees :many
SELECT * FROM employees ORDER BY full_name, username;

-- name: ListRoles :many
SELECT * FROM roles ORDER BY name;

-- name: IsActiveEmployee :one
SELECT EXISTS (SELECT 1 FROM employees WHERE user_id = $1 AND is_active);
