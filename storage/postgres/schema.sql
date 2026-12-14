-- Initial product-owned schema, apply explicitly to a dedicated Tasks database.
CREATE TABLE IF NOT EXISTS tasks (
    scope_id text NOT NULL,
    task_id text NOT NULL,
    revision bigint NOT NULL CHECK (revision > 0),
    snapshot jsonb NOT NULL,
    PRIMARY KEY (scope_id, task_id),
    CHECK (length(scope_id) BETWEEN 1 AND 128),
    CHECK (length(task_id) BETWEEN 1 AND 128)
);
CREATE TABLE IF NOT EXISTS task_completions (
    scope_id text NOT NULL,
    task_id text NOT NULL,
    revision bigint NOT NULL CHECK (revision > 1),
    receipt jsonb NOT NULL,
    PRIMARY KEY (scope_id, task_id, revision),
    FOREIGN KEY (scope_id, task_id) REFERENCES tasks(scope_id, task_id)
);
