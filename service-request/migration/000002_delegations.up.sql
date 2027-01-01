-- An approver hands the approvals of a period to someone else.
CREATE TABLE delegations (
    id           UUID PRIMARY KEY,
    delegator_id VARCHAR(50) NOT NULL REFERENCES employees (user_id),
    delegate_id  VARCHAR(50) NOT NULL REFERENCES employees (user_id),
    starts_at    TIMESTAMPTZ NOT NULL,
    ends_at      TIMESTAMPTZ NOT NULL,
    reason       TEXT        NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at   TIMESTAMPTZ,
    CHECK (starts_at < ends_at),
    CHECK (delegator_id <> delegate_id)
);
CREATE INDEX idx_delegations_delegator ON delegations (delegator_id, ends_at DESC);
CREATE INDEX idx_delegations_delegate ON delegations (delegate_id, ends_at DESC);

-- NULL: the assignee approves in their own name.
ALTER TABLE approval_tasks ADD COLUMN delegated_from_id VARCHAR(50) REFERENCES employees (user_id);
CREATE INDEX idx_task_delegated_from ON approval_tasks (delegated_from_id, step_id) WHERE delegated_from_id IS NOT NULL;
