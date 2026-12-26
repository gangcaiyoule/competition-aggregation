CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS research_runs (
    id TEXT PRIMARY KEY,
    run_date DATE NOT NULL,
    run_type TEXT NOT NULL,
    status TEXT NOT NULL,
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    raw_result_count INTEGER NOT NULL DEFAULT 0,
    created_count INTEGER NOT NULL DEFAULT 0,
    updated_count INTEGER NOT NULL DEFAULT 0,
    skipped_count INTEGER NOT NULL DEFAULT 0,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT research_runs_run_date_type_key UNIQUE (run_date, run_type),
    CONSTRAINT research_runs_status_check CHECK (status IN ('pending', 'running', 'succeeded', 'partial_success', 'failed'))
);

CREATE TABLE IF NOT EXISTS research_results (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id TEXT NOT NULL REFERENCES research_runs(id) ON DELETE CASCADE,
    raw_json JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS competitions (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    normalized_title TEXT NOT NULL,
    organizer TEXT,
    company TEXT,
    summary TEXT NOT NULL DEFAULT '',
    summary_short TEXT NOT NULL DEFAULT '',
    competition_type TEXT NOT NULL,
    status TEXT NOT NULL,
    registration_deadline DATE,
    submission_deadline DATE,
    official_url TEXT,
    normalized_official_url TEXT,
    source_url TEXT,
    confidence DOUBLE PRECISION,
    first_seen_at TIMESTAMPTZ NOT NULL,
    last_seen_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS competitions_normalized_official_url_key
    ON competitions (normalized_official_url)
    WHERE normalized_official_url IS NOT NULL AND normalized_official_url <> '';
CREATE INDEX IF NOT EXISTS competitions_status_idx ON competitions (status);
CREATE INDEX IF NOT EXISTS competitions_company_idx ON competitions (company);
CREATE INDEX IF NOT EXISTS competitions_organizer_idx ON competitions (organizer);
CREATE INDEX IF NOT EXISTS competitions_updated_at_idx ON competitions (updated_at DESC);
CREATE INDEX IF NOT EXISTS competitions_registration_deadline_idx ON competitions (registration_deadline);

CREATE TABLE IF NOT EXISTS competition_changes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    competition_id TEXT NOT NULL REFERENCES competitions(id) ON DELETE CASCADE,
    field_name TEXT NOT NULL,
    old_value TEXT,
    new_value TEXT,
    detected_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
