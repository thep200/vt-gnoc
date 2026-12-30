-- name: InsertPermission :exec
INSERT INTO permissions (id, code, name, description)
VALUES ($1, $2, $3, $4);

-- name: GetPermissionByID :one
SELECT * FROM permissions
WHERE id = $1;

-- name: ListPermissions :many
SELECT * FROM permissions
WHERE sqlc.narg('q')::text IS NULL
    OR code ILIKE '%' || sqlc.narg('q')::text || '%'
    OR name ILIKE '%' || sqlc.narg('q')::text || '%'
ORDER BY code
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountPermissions :one
SELECT COUNT(*) FROM permissions
WHERE sqlc.narg('q')::text IS NULL
    OR code ILIKE '%' || sqlc.narg('q')::text || '%'
    OR name ILIKE '%' || sqlc.narg('q')::text || '%';

-- name: UpdatePermission :execrows
UPDATE permissions
SET
    code        = COALESCE(sqlc.narg('code'), code),
    name        = COALESCE(sqlc.narg('name'), name),
    description = COALESCE(sqlc.narg('description'), description)
WHERE id = sqlc.arg('id');

-- name: DeletePermission :execrows
DELETE FROM permissions
WHERE id = $1;

-- name: DeletePermissionRoles :exec
DELETE FROM role_permissions
WHERE permission_id = $1;

-- name: ListUserIDsByPermission :many
SELECT DISTINCT ur.user_id
FROM role_permissions rp
JOIN user_roles ur ON ur.role_id = rp.role_id
WHERE rp.permission_id = $1;

-- name: CountPermissionsByIDs :one
SELECT COUNT(*) FROM permissions
WHERE id = ANY(sqlc.arg('ids')::text[]);
