-- Times are RFC 3339 text in UTC. JSON documents are stored as text.

CREATE TABLE meta (
    key   TEXT NOT NULL PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE files (
    path        TEXT NOT NULL PRIMARY KEY,
    hash        TEXT NOT NULL,
    language    TEXT NOT NULL,
    size        INTEGER NOT NULL,
    analyzed_at TEXT NOT NULL
);

CREATE TABLE facts (
    id        TEXT NOT NULL PRIMARY KEY,
    kind      TEXT NOT NULL,
    operation TEXT,
    subject   TEXT,
    body      TEXT NOT NULL CHECK (json_valid(body)),
    stale     INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX facts_by_operation ON facts (operation, kind);
CREATE INDEX facts_by_subject ON facts (subject, kind);

CREATE TABLE gaps (
    id        TEXT NOT NULL PRIMARY KEY,
    reason    TEXT NOT NULL,
    operation TEXT,
    body      TEXT NOT NULL CHECK (json_valid(body))
);
CREATE INDEX gaps_by_operation ON gaps (operation);

CREATE TABLE traces (
    id         TEXT NOT NULL PRIMARY KEY,
    gap_id     TEXT NOT NULL,
    body       TEXT NOT NULL CHECK (json_valid(body)),
    created_at TEXT NOT NULL
);
CREATE INDEX traces_by_gap ON traces (gap_id, created_at);

CREATE TABLE observations (
    id          INTEGER PRIMARY KEY,
    fact_id     TEXT NOT NULL,
    run_id      TEXT NOT NULL,
    step_id     TEXT NOT NULL,
    environment TEXT NOT NULL,
    result      TEXT NOT NULL,
    at          TEXT NOT NULL
);
CREATE INDEX observations_by_fact ON observations (fact_id, at);
CREATE INDEX observations_by_run ON observations (run_id);

CREATE TABLE runs (
    id            TEXT NOT NULL PRIMARY KEY,
    scenario_id   TEXT NOT NULL,
    scenario_hash TEXT NOT NULL,
    environment   TEXT NOT NULL,
    state         TEXT NOT NULL,
    started_at    TEXT NOT NULL,
    finished_at   TEXT,
    body          TEXT NOT NULL CHECK (json_valid(body))
);
CREATE INDEX runs_by_scenario ON runs (scenario_id, started_at);

CREATE TABLE approvals (
    id            TEXT NOT NULL PRIMARY KEY,
    kind          TEXT NOT NULL,
    scenario_id   TEXT NOT NULL,
    scenario_hash TEXT NOT NULL,
    environment   TEXT,
    state         TEXT NOT NULL,
    code          TEXT,
    body          TEXT CHECK (body IS NULL OR json_valid(body)),
    created_at    TEXT NOT NULL,
    expires_at    TEXT,
    decided_at    TEXT
);
CREATE INDEX approvals_by_state ON approvals (state, created_at);
CREATE INDEX approvals_by_scenario ON approvals (scenario_id);

CREATE TABLE scenario_approvals (
    scenario_id TEXT NOT NULL PRIMARY KEY,
    hash        TEXT NOT NULL,
    approved_at TEXT NOT NULL
);

CREATE TABLE changes (
    id    INTEGER PRIMARY KEY AUTOINCREMENT,
    topic TEXT NOT NULL,
    at    TEXT NOT NULL
);
