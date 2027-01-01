DROP TABLE IF EXISTS idempotency_keys, processed_events, outbox_events, request_events, request_comments,
    approval_tasks, request_steps, requests, workflows, form_versions, service_types, service_categories,
    roles, employees, org_units;
DROP SEQUENCE IF EXISTS request_code_seq;
DROP FUNCTION IF EXISTS refuse_change;
