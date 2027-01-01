DROP INDEX IF EXISTS idx_steps_remind;
ALTER TABLE request_steps
    DROP COLUMN IF EXISTS remind_at,
    DROP COLUMN IF EXISTS due_at,
    DROP COLUMN IF EXISTS sla_hours;
