DELETE FROM role_permissions WHERE role_id = 'sr_admin';
DELETE FROM user_roles WHERE role_id = 'sr_admin';
DELETE FROM roles WHERE id = 'sr_admin';
DELETE FROM permissions WHERE id = 'sr_admin';

DROP TABLE IF EXISTS directory_sync_runs;
ALTER TABLE users DROP COLUMN IF EXISTS disabled_by_sync;
DROP TABLE IF EXISTS department_managers;

DROP INDEX IF EXISTS idx_user_departments_department;
DROP INDEX IF EXISTS uq_user_primary_department;
ALTER TABLE user_departments DROP COLUMN IF EXISTS is_primary, DROP COLUMN IF EXISTS position_title;

-- Fails when two units share a name: resolve those by hand before going back.
DROP INDEX IF EXISTS uq_departments_local_sibling;
DROP INDEX IF EXISTS idx_departments_parent;
ALTER TABLE departments
    DROP CONSTRAINT IF EXISTS chk_departments_unit_type,
    DROP CONSTRAINT IF EXISTS chk_departments_not_own_parent,
    DROP COLUMN IF EXISTS parent_id,
    DROP COLUMN IF EXISTS unit_type,
    DROP COLUMN IF EXISTS external_id,
    DROP COLUMN IF EXISTS source,
    DROP COLUMN IF EXISTS is_active,
    ADD CONSTRAINT departments_name_key UNIQUE (name);
