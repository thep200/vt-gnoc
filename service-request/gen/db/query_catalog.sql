-- name: ListCategories :many
SELECT * FROM service_categories ORDER BY name;

-- name: InsertCategory :exec
INSERT INTO service_categories (id, code, name) VALUES ($1, $2, $3);

-- name: ListServiceTypes :many
SELECT st.*, c.name AS category_name, u.name AS owner_unit_name,
    (SELECT COALESCE(MAX(f.version_no), 0) FROM form_versions f WHERE f.service_type_id = st.id)::int AS form_version,
    COALESCE((SELECT jsonb_array_length(w.steps) FROM workflows w
        WHERE w.service_type_id = st.id AND w.status = 'published' AND w.scope_unit_id IS NULL), 0)::int AS step_count
FROM service_types st
JOIN service_categories c ON c.id = st.category_id
JOIN org_units u ON u.id = st.owner_unit_id
WHERE st.is_active OR NOT sqlc.arg('only_active')::boolean
ORDER BY c.name, st.name;

-- name: GetServiceType :one
SELECT st.*, c.name AS category_name, u.name AS owner_unit_name
FROM service_types st
JOIN service_categories c ON c.id = st.category_id
JOIN org_units u ON u.id = st.owner_unit_id
WHERE st.id = $1;

-- name: LockServiceType :one
SELECT id FROM service_types WHERE id = $1 FOR UPDATE;

-- name: InsertServiceType :exec
INSERT INTO service_types (id, category_id, owner_unit_id, code, name, description)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: UpdateServiceType :exec
UPDATE service_types
SET category_id = $2, owner_unit_id = $3, name = $4, description = $5, is_active = $6, fallback_user_id = $7
WHERE id = $1;

-- name: GetLatestForm :one
SELECT * FROM form_versions WHERE service_type_id = $1 ORDER BY version_no DESC LIMIT 1;

-- name: GetForm :one
SELECT * FROM form_versions WHERE id = $1;

-- name: InsertForm :exec
INSERT INTO form_versions (id, service_type_id, version_no, fields, created_by) VALUES ($1, $2, $3, $4, $5);

-- name: ListPublishedWorkflows :many
SELECT * FROM workflows WHERE service_type_id = $1 AND status = 'published'
ORDER BY scope_unit_id NULLS FIRST;

-- name: RetireWorkflow :exec
UPDATE workflows SET status = 'retired'
WHERE service_type_id = $1 AND scope_unit_id IS NOT DISTINCT FROM sqlc.narg('scope_unit_id') AND status = 'published';

-- name: NextWorkflowVersion :one
SELECT (COALESCE(MAX(version_no), 0) + 1)::int FROM workflows
WHERE service_type_id = $1 AND scope_unit_id IS NOT DISTINCT FROM sqlc.narg('scope_unit_id');

-- name: InsertWorkflow :exec
INSERT INTO workflows (id, service_type_id, scope_unit_id, version_no, steps, created_by)
VALUES ($1, $2, $3, $4, $5, $6);
