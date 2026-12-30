-- name: InsertDepartment :exec
INSERT INTO departments (id, name, description)
VALUES ($1, $2, $3);

-- name: GetDepartmentByID :one
SELECT * FROM departments
WHERE id = $1;

-- name: ListDepartments :many
SELECT * FROM departments
WHERE sqlc.narg('q')::text IS NULL
    OR name ILIKE '%' || sqlc.narg('q')::text || '%'
ORDER BY name
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountDepartments :one
SELECT COUNT(*) FROM departments
WHERE sqlc.narg('q')::text IS NULL
    OR name ILIKE '%' || sqlc.narg('q')::text || '%';

-- name: UpdateDepartment :execrows
UPDATE departments
SET
    name        = COALESCE(sqlc.narg('name'), name),
    description = COALESCE(sqlc.narg('description'), description)
WHERE id = sqlc.arg('id');

-- name: DeleteDepartment :execrows
DELETE FROM departments
WHERE id = $1;

-- name: DeleteDepartmentUsers :exec
DELETE FROM user_departments
WHERE department_id = $1;

-- name: ListUserIDsByDepartment :many
SELECT user_id FROM user_departments
WHERE department_id = $1;
