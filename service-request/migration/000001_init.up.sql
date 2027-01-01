-- Organisation projection, copied from auth.
CREATE TABLE org_units (
    id           VARCHAR(100) PRIMARY KEY,
    parent_id    VARCHAR(100),
    name         VARCHAR(255) NOT NULL,
    unit_type    VARCHAR(20)  NOT NULL,
    head_user_id VARCHAR(50),
    head_source  VARCHAR(20),
    is_active    BOOLEAN      NOT NULL DEFAULT TRUE
);
CREATE TABLE employees (
    user_id   VARCHAR(50) PRIMARY KEY,
    username  VARCHAR(100) NOT NULL,
    full_name VARCHAR(255) NOT NULL DEFAULT '',
    email     VARCHAR(255) NOT NULL DEFAULT '',
    title     VARCHAR(255) NOT NULL DEFAULT '',
    unit_id   VARCHAR(100),
    is_active BOOLEAN      NOT NULL DEFAULT TRUE
);
CREATE TABLE roles (
    id       VARCHAR(100) PRIMARY KEY,
    name     VARCHAR(100) NOT NULL,
    user_ids TEXT[] NOT NULL DEFAULT '{}'
);

-- Catalogue.
CREATE TABLE service_categories (
    id         UUID PRIMARY KEY,
    code       VARCHAR(50)  NOT NULL UNIQUE,
    name       VARCHAR(200) NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE TABLE service_types (
    id               UUID PRIMARY KEY,
    category_id      UUID         NOT NULL REFERENCES service_categories (id),
    owner_unit_id    VARCHAR(100) NOT NULL REFERENCES org_units (id),
    code             VARCHAR(50)  NOT NULL UNIQUE,
    name             VARCHAR(200) NOT NULL,
    description      TEXT         NOT NULL DEFAULT '',
    fallback_user_id VARCHAR(50) REFERENCES employees (user_id),
    is_active        BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
-- The highest version is the published one; older ones stay for the requests that use them.
CREATE TABLE form_versions (
    id              UUID PRIMARY KEY,
    service_type_id UUID        NOT NULL REFERENCES service_types (id),
    version_no      INT         NOT NULL,
    fields          JSONB       NOT NULL,
    created_by      VARCHAR(50) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (service_type_id, version_no)
);
CREATE TABLE workflows (
    id              UUID PRIMARY KEY,
    service_type_id UUID        NOT NULL REFERENCES service_types (id),
    scope_unit_id   VARCHAR(100) REFERENCES org_units (id), -- NULL: the default workflow
    version_no      INT         NOT NULL,
    steps           JSONB       NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'published' CHECK (status IN ('published', 'retired')),
    created_by      VARCHAR(50) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX uq_workflow_published ON workflows (service_type_id, COALESCE(scope_unit_id, ''))
    WHERE status = 'published';

-- Requests.
CREATE SEQUENCE request_code_seq;
CREATE TABLE requests (
    id                UUID PRIMARY KEY,
    code              VARCHAR(20)  NOT NULL UNIQUE,
    service_type_id   UUID         NOT NULL REFERENCES service_types (id),
    form_version_id   UUID         NOT NULL REFERENCES form_versions (id),
    workflow_id       UUID REFERENCES workflows (id),
    requester_id      VARCHAR(50)  NOT NULL REFERENCES employees (user_id),
    requester_unit_id VARCHAR(100) REFERENCES org_units (id),
    handling_unit_id  VARCHAR(100) NOT NULL REFERENCES org_units (id),
    handler_id        VARCHAR(50) REFERENCES employees (user_id),
    title             VARCHAR(200) NOT NULL DEFAULT '',
    reason            TEXT         NOT NULL DEFAULT '',
    priority          VARCHAR(20)  NOT NULL DEFAULT 'normal' CHECK (priority IN ('normal', 'urgent')),
    form_data         JSONB        NOT NULL DEFAULT '{}',
    status            VARCHAR(20)  NOT NULL DEFAULT 'draft' CHECK (status IN
        ('draft', 'pending_approval', 'returned', 'rejected', 'approved', 'in_progress', 'resolved', 'closed', 'cancelled')),
    round             INT          NOT NULL DEFAULT 0,
    version           INT          NOT NULL DEFAULT 1,
    resolution        TEXT         NOT NULL DEFAULT '',
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    submitted_at      TIMESTAMPTZ,
    approved_at       TIMESTAMPTZ,
    resolved_at       TIMESTAMPTZ
);
CREATE INDEX idx_requests_requester ON requests (requester_id, created_at DESC);
CREATE INDEX idx_requests_queue ON requests (handling_unit_id, status);
CREATE INDEX idx_requests_handler ON requests (handler_id, status) WHERE handler_id IS NOT NULL;
CREATE INDEX idx_requests_resolved ON requests (resolved_at) WHERE status = 'resolved';

CREATE TABLE request_steps (
    id           UUID PRIMARY KEY,
    request_id   UUID         NOT NULL REFERENCES requests (id),
    round        INT          NOT NULL,
    step_no      INT          NOT NULL,
    name         VARCHAR(200) NOT NULL,
    mode         VARCHAR(3)   NOT NULL CHECK (mode IN ('ANY', 'ALL')),
    rules        JSONB        NOT NULL,
    status       VARCHAR(20)  NOT NULL CHECK (status IN
        ('waiting', 'active', 'approved', 'rejected', 'returned', 'skipped', 'blocked')),
    block_reason TEXT         NOT NULL DEFAULT '',
    activated_at TIMESTAMPTZ,
    UNIQUE (request_id, round, step_no)
);
CREATE INDEX idx_steps_blocked ON request_steps (activated_at) WHERE status = 'blocked';
CREATE TABLE approval_tasks (
    id          UUID PRIMARY KEY,
    step_id     UUID        NOT NULL REFERENCES request_steps (id),
    assignee_id VARCHAR(50) NOT NULL REFERENCES employees (user_id),
    status      VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN
        ('pending', 'approved', 'rejected', 'returned', 'cancelled')),
    comment     TEXT        NOT NULL DEFAULT '',
    acted_at    TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (step_id, assignee_id)
);
CREATE INDEX idx_task_pending ON approval_tasks (assignee_id) WHERE status = 'pending';
CREATE INDEX idx_task_assignee ON approval_tasks (assignee_id, step_id);

CREATE TABLE request_comments (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    request_id UUID        NOT NULL REFERENCES requests (id),
    author_id  VARCHAR(50) NOT NULL REFERENCES employees (user_id),
    body       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_comments_request ON request_comments (request_id, id);
CREATE TABLE request_events (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    request_id UUID        NOT NULL REFERENCES requests (id),
    actor_id   VARCHAR(50), -- NULL: the system
    action     VARCHAR(50) NOT NULL,
    comment    TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_events_request ON request_events (request_id, id);
CREATE FUNCTION refuse_change() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION '% is append-only', TG_TABLE_NAME;
END $$;
CREATE TRIGGER trg_events_append_only BEFORE UPDATE OR DELETE ON request_events
    FOR EACH ROW EXECUTE FUNCTION refuse_change();

-- Messaging. seq follows the row lock of the request, so events of one request keep their order.
CREATE TABLE outbox_events (
    seq          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    id           UUID         NOT NULL UNIQUE,
    topic        VARCHAR(100) NOT NULL,
    message_key  VARCHAR(100) NOT NULL,
    payload      JSONB        NOT NULL,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ
);
CREATE INDEX idx_outbox_unpublished ON outbox_events (seq) WHERE published_at IS NULL;
CREATE TABLE processed_events (
    consumer     VARCHAR(100) NOT NULL,
    event_id     UUID         NOT NULL,
    processed_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    PRIMARY KEY (consumer, event_id)
);
CREATE TABLE idempotency_keys (
    user_id      VARCHAR(50)  NOT NULL,
    key          VARCHAR(200) NOT NULL,
    request_hash VARCHAR(64)  NOT NULL,
    response     BYTEA, -- NULL while the first call is still running
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, key)
);
CREATE INDEX idx_idempotency_created ON idempotency_keys (created_at);
