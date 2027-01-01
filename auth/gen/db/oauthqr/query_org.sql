-- name: LockOrg :exec
SELECT pg_advisory_xact_lock(hashtext('auth.org'));

-- name: ListOrgUnits :many
SELECT d.id, d.name, d.parent_id, d.unit_type, d.external_id, d.source, d.is_active,
    COALESCE(h.user_id, '')::text AS head_user_id, COALESCE(h.source, '')::text AS head_source
FROM departments d
LEFT JOIN LATERAL (
    SELECT m.user_id, m.source
    FROM department_managers m
    JOIN users u ON u.id = m.user_id AND u.status = 'active'
    WHERE m.department_id = d.id AND m.valid_to IS NULL
    ORDER BY m.source = 'manual' DESC
    LIMIT 1
) h ON TRUE
ORDER BY d.name, d.id;

-- name: ListOrgMembers :many
SELECT u.id, u.username, u.full_name, u.email, u.status, u.source, u.disabled_by_sync,
    ud.department_id, ud.position_title
FROM users u
LEFT JOIN user_departments ud ON ud.user_id = u.id AND ud.is_primary
ORDER BY u.username;

-- name: ListRoleMembers :many
SELECT r.id AS role_id, r.name AS role_name, u.id AS user_id
FROM roles r
LEFT JOIN user_roles ur ON ur.role_id = r.id
LEFT JOIN users u ON u.id = ur.user_id AND u.status = 'active'
ORDER BY r.name, u.id;

-- name: UpsertLDAPUnit :exec
INSERT INTO departments (id, name, unit_type, external_id, source, is_active)
VALUES ($1, $2, $3, $4, 'ldap', TRUE)
ON CONFLICT (id) DO UPDATE
SET name = EXCLUDED.name, unit_type = EXCLUDED.unit_type, is_active = TRUE;

-- name: SetUnitParent :execrows
UPDATE departments SET parent_id = $2 WHERE id = $1;

-- name: DeactivateUnits :exec
UPDATE departments SET is_active = FALSE WHERE id = ANY(sqlc.arg('ids')::text[]);

-- name: UpsertLDAPUser :exec
INSERT INTO users (id, email, username, full_name, password, status, must_change_pass, source)
VALUES ($1, $2, $3, $4, $5, 'active', FALSE, 'ldap')
ON CONFLICT (id) DO UPDATE
SET email = EXCLUDED.email,
    full_name = EXCLUDED.full_name,
    status = CASE WHEN users.disabled_by_sync THEN 'active' ELSE users.status END,
    disabled_by_sync = FALSE,
    updated_at = CURRENT_TIMESTAMP;

-- name: ClearUserEmails :exec
UPDATE users SET email = NULL WHERE id = ANY(sqlc.arg('ids')::text[]);

-- name: DeactivateUsers :exec
UPDATE users SET status = 'inactive', disabled_by_sync = TRUE, updated_at = CURRENT_TIMESTAMP
WHERE id = ANY(sqlc.arg('ids')::text[]) AND status = 'active';

-- name: InsertPrimaryDepartment :exec
INSERT INTO user_departments (user_id, department_id, is_primary, position_title)
VALUES ($1, $2, TRUE, $3);

-- name: CloseHead :execrows
UPDATE department_managers SET valid_to = NOW()
WHERE department_id = $1 AND source = $2 AND valid_to IS NULL;

-- name: InsertHead :exec
INSERT INTO department_managers (department_id, user_id, source, assigned_by)
VALUES ($1, $2, $3, $4);

-- name: ListOpenLDAPHeads :many
SELECT department_id, user_id FROM department_managers
WHERE source = 'ldap' AND valid_to IS NULL;

-- name: InsertSyncRun :exec
INSERT INTO directory_sync_runs
    (started_at, status, units, users, units_deactivated, users_deactivated, units_without_head, error)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);
