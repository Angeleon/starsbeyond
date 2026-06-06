CREATE TABLE IF NOT EXISTS context_files (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID        REFERENCES projects(id) ON DELETE CASCADE,
    name       TEXT        NOT NULL,
    body       TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS context_files_project_id_idx ON context_files(project_id);

CREATE TABLE IF NOT EXISTS skills (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID        REFERENCES projects(id) ON DELETE CASCADE,
    name       TEXT        NOT NULL,
    body       TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS skills_project_id_idx ON skills(project_id);
