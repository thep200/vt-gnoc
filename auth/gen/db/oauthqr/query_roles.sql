-- name: InsertRole :exec
INSERT INTO roles (id, name, description)
VALUES ($1, $2, $3);

-- name: GetRoleByID :one
SELECT * FROM roles
WHERE id = $1;

-- name: ListRoles :many
SELECT * FROM roles
WHERE sqlc.narg('q')::text IS NULL
    OR name ILIKE '%' || sqlc.narg('q')::text || '%'
    OR id ILIKE '%' || sqlc.narg('q')::text || '%'
ORDER BY name
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountRoles :one
SELECT COUNT(*) FROM roles
WHERE sqlc.narg('q')::text IS NULL
    OR name ILIKE '%' || sqlc.narg('q')::text || '%'
    OR id ILIKE '%' || sqlc.narg('q')::text || '%';

-- name: UpdateRole :execrows
UPDATE roles
SET
    name        = COALESCE(sqlc.narg('name'), name),
    description = COALESCE(sqlc.narg('description'), description)
WHERE id = sqlc.arg('id');

-- name: DeleteRole :execrows
DELETE FROM roles
WHERE id = $1;

-- name: DeleteRoleUsers :exec
DELETE FROM user_roles
WHERE role_id = $1;

-- name: ListUserIDsByRole :many
SELECT user_id FROM user_roles
WHERE role_id = $1;

-- name: ListPermissionsByRole :many
SELECT p.*
FROM role_permissions rp
JOIN permissions p ON p.id = rp.permission_id
WHERE rp.role_id = $1
ORDER BY p.code;

-- name: InsertRolePermissions :exec
INSERT INTO role_permissions (role_id, permission_id)
SELECT sqlc.arg('role_id'), unnest(sqlc.arg('permission_ids')::text[])
ON CONFLICT DO NOTHING;

-- name: RemoveRolePermissions :exec
DELETE FROM role_permissions
WHERE role_id = sqlc.arg('role_id')
    AND permission_id = ANY(sqlc.arg('permission_ids')::text[]);

-- name: DeleteRolePermissions :exec
DELETE FROM role_permissions
WHERE role_id = $1;

-- name: CountRolesByIDs :one
SELECT COUNT(*) FROM roles
WHERE id = ANY(sqlc.arg('ids')::text[]);

-- name: ListAllRolePermissions :many
SELECT rp.role_id, p.code AS permission_code
FROM role_permissions rp
JOIN permissions p ON p.id = rp.permission_id;

-- name: ListAllActiveUserRoles :many
SELECT ur.user_id, ur.role_id
FROM user_roles ur
JOIN users u ON u.id = ur.user_id
WHERE u.status = 'active';
