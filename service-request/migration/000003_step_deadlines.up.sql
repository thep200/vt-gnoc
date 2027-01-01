-- sla_hours is copied from the workflow at submission. NULL: the step has no deadline.
-- Both times are set when the step becomes active; remind_at is cleared once the reminder is sent.
ALTER TABLE request_steps
    ADD COLUMN sla_hours INT CHECK (sla_hours > 0),
    ADD COLUMN due_at    TIMESTAMPTZ,
    ADD COLUMN remind_at TIMESTAMPTZ;
CREATE INDEX idx_steps_remind ON request_steps (remind_at) WHERE status = 'active' AND remind_at IS NOT NULL;
