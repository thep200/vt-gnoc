-- name: InsertUser :exec
INSERT INTO users (
    id,
    email,
    username,
    full_name,
    password,
    status,
    must_change_pass,
    source
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
);

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1;

-- name: GetUserByUsername :one
SELECT * FROM users
WHERE username = $1;

-- name: ListUsers :many
SELECT
    u.*,
    EXISTS (
        SELECT 1 FROM user_roles ur
        WHERE ur.user_id = u.id AND ur.role_id = 'super_admin'
    ) AS is_super_admin
FROM users u
WHERE sqlc.narg('q')::text IS NULL
    OR u.username ILIKE '%' || sqlc.narg('q')::text || '%'
    OR u.full_name ILIKE '%' || sqlc.narg('q')::text || '%'
    OR u.email ILIKE '%' || sqlc.narg('q')::text || '%'
ORDER BY is_super_admin DESC, u.created_at DESC, u.id
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountUsers :one
SELECT COUNT(*) FROM users u
WHERE sqlc.narg('q')::text IS NULL
    OR u.username ILIKE '%' || sqlc.narg('q')::text || '%'
    OR u.full_name ILIKE '%' || sqlc.narg('q')::text || '%'
    OR u.email ILIKE '%' || sqlc.narg('q')::text || '%';

-- name: UpdateUser :execrows
UPDATE users
SET
    email      = COALESCE(sqlc.narg('email'), email),
    full_name  = COALESCE(sqlc.narg('full_name'), full_name),
    status     = COALESCE(sqlc.narg('status'), status),
    disabled_by_sync = disabled_by_sync AND sqlc.narg('status')::text IS NULL,
    updated_at = CURRENT_TIMESTAMP
WHERE id = sqlc.arg('id');

-- name: UpdateUserPassword :execrows
UPDATE users
SET
    password         = $2,
    must_change_pass = $3,
    updated_at       = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: MarkUserAsLDAP :execrows
UPDATE users
SET
    source           = 'ldap',
    password         = $2,
    must_change_pass = FALSE,
    updated_at       = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: DeleteUser :execrows
DELETE FROM users
WHERE id = $1;

-- name: GetUserDepartment :one
SELECT d.*
FROM user_departments ud
JOIN departments d ON d.id = ud.department_id
WHERE ud.user_id = $1
ORDER BY ud.is_primary DESC, d.id
LIMIT 1;

-- name: InsertUserDepartment :exec
INSERT INTO user_departments (user_id, department_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: DeleteUserDepartments :exec
DELETE FROM user_departments
WHERE user_id = $1;

-- name: ListRolesByUser :many
SELECT r.*
FROM user_roles ur
JOIN roles r ON r.id = ur.role_id
WHERE ur.user_id = $1
ORDER BY r.name;

-- name: InsertUserRoles :exec
INSERT INTO user_roles (user_id, role_id)
SELECT sqlc.arg('user_id'), unnest(sqlc.arg('role_ids')::text[])
ON CONFLICT DO NOTHING;

-- name: DeleteUserRoles :exec
DELETE FROM user_roles
WHERE user_id = $1;

-- name: ListPermissionCodesByUser :many
SELECT DISTINCT p.code
FROM user_roles ur
JOIN role_permissions rp ON rp.role_id = ur.role_id
JOIN permissions p ON p.id = rp.permission_id
WHERE ur.user_id = $1
ORDER BY p.code;
