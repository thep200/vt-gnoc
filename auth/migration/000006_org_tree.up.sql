-- Organisation tree and unit heads, synchronised from LDAP or maintained by hand.
ALTER TABLE departments
    ALTER COLUMN name TYPE VARCHAR(255),
    DROP CONSTRAINT IF EXISTS departments_name_key,
    ADD COLUMN IF NOT EXISTS parent_id   VARCHAR(100) REFERENCES departments (id),
    ADD COLUMN IF NOT EXISTS unit_type   VARCHAR(20)  NOT NULL DEFAULT 'DEPARTMENT',
    ADD COLUMN IF NOT EXISTS external_id VARCHAR(512) UNIQUE,
    ADD COLUMN IF NOT EXISTS source      VARCHAR(20)  NOT NULL DEFAULT 'local',
    ADD COLUMN IF NOT EXISTS is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    ADD CONSTRAINT chk_departments_unit_type
        CHECK (unit_type IN ('COMPANY', 'BOARD', 'DEPARTMENT', 'CENTER', 'BRANCH', 'TEAM')),
    ADD CONSTRAINT chk_departments_not_own_parent CHECK (parent_id <> id);

-- LDAP already guarantees unique siblings; checking it here would break renames within one sync.
CREATE UNIQUE INDEX uq_departments_local_sibling ON departments (COALESCE(parent_id, ''), name)
    WHERE source = 'local' AND is_active;
CREATE INDEX idx_departments_parent ON departments (parent_id);

ALTER TABLE user_departments
    ADD COLUMN IF NOT EXISTS is_primary     BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS position_title VARCHAR(255) NOT NULL DEFAULT '';
UPDATE user_departments ud SET is_primary = FALSE
WHERE EXISTS (
    SELECT 1 FROM user_departments o
    WHERE o.user_id = ud.user_id AND o.department_id < ud.department_id
);
CREATE UNIQUE INDEX uq_user_primary_department ON user_departments (user_id) WHERE is_primary;
CREATE INDEX idx_user_departments_department ON user_departments (department_id);

-- One open row per source; a manual head takes precedence over the LDAP one.
CREATE TABLE IF NOT EXISTS department_managers (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    department_id VARCHAR(100) NOT NULL REFERENCES departments (id) ON DELETE CASCADE,
    user_id       VARCHAR(50)  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    source        VARCHAR(20)  NOT NULL CHECK (source IN ('ldap', 'manual')),
    assigned_by   VARCHAR(50),
    valid_from    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    valid_to      TIMESTAMPTZ
);
CREATE UNIQUE INDEX uq_department_head ON department_managers (department_id, source) WHERE valid_to IS NULL;

-- Tells an account the sync switched off (may be switched on again) from one an administrator disabled.
ALTER TABLE users ADD COLUMN IF NOT EXISTS disabled_by_sync BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE IF NOT EXISTS directory_sync_runs (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    started_at        TIMESTAMPTZ NOT NULL,
    finished_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    status            VARCHAR(20) NOT NULL CHECK (status IN ('success', 'failed')),
    units             INT NOT NULL DEFAULT 0,
    users             INT NOT NULL DEFAULT 0,
    units_deactivated INT NOT NULL DEFAULT 0,
    users_deactivated INT NOT NULL DEFAULT 0,
    units_without_head INT NOT NULL DEFAULT 0,
    error             TEXT NOT NULL DEFAULT ''
);

-- Lets its holders administer service requests; assign the role from the admin UI.
INSERT INTO permissions (id, code, name, description) VALUES
    ('sr_admin', 'sr:admin', 'Quản trị yêu cầu dịch vụ', 'Cấu hình dịch vụ, tổ chức và xử lý yêu cầu bị kẹt')
ON CONFLICT DO NOTHING;
INSERT INTO roles (id, name, description) VALUES
    ('sr_admin', 'sr_admin', 'Quản trị yêu cầu dịch vụ')
ON CONFLICT DO NOTHING;
INSERT INTO role_permissions (role_id, permission_id) VALUES ('sr_admin', 'sr_admin') ON CONFLICT DO NOTHING;
