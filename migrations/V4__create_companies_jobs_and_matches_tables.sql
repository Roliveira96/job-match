-- Tabelas de Empresas, Vagas e Funil de Match

CREATE TABLE IF NOT EXISTS "project-manager".companies (
    id            UUID        PRIMARY KEY,
    owner_user_id UUID        NOT NULL UNIQUE REFERENCES "project-manager".users(id) ON DELETE CASCADE,
    name          TEXT        NOT NULL,
    description   TEXT,
    website_url   TEXT,
    logo_url      TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS "project-manager".jobs (
    id          UUID        PRIMARY KEY,
    company_id  UUID        NOT NULL REFERENCES "project-manager".companies(id) ON DELETE CASCADE,
    title       TEXT        NOT NULL,
    description TEXT,
    work_model  TEXT        NOT NULL DEFAULT 'remote',  -- remote | hybrid | onsite
    salary_min  INTEGER     NOT NULL DEFAULT 0,
    salary_max  INTEGER     NOT NULL DEFAULT 0,
    status      TEXT        NOT NULL DEFAULT 'draft',   -- draft | published | closed
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_jobs_company ON "project-manager".jobs(company_id);
CREATE INDEX IF NOT EXISTS idx_jobs_status  ON "project-manager".jobs(status);

CREATE TABLE IF NOT EXISTS "project-manager".job_requirements (
    job_id        UUID    NOT NULL REFERENCES "project-manager".jobs(id) ON DELETE CASCADE,
    technology_id UUID    NOT NULL REFERENCES "project-manager".technologies(id) ON DELETE CASCADE,
    min_months    INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (job_id, technology_id)
);

-- Funil de match: fase 1 (prematch/triagem automatizada) e fase 2 (interesse mútuo)
CREATE TABLE IF NOT EXISTS "project-manager".job_matches (
    id               UUID        PRIMARY KEY,
    job_id           UUID        NOT NULL REFERENCES "project-manager".jobs(id) ON DELETE CASCADE,
    user_id          UUID        NOT NULL REFERENCES "project-manager".users(id) ON DELETE CASCADE,
    score            INTEGER     NOT NULL DEFAULT 0,
    status           TEXT        NOT NULL DEFAULT 'prematched', -- prematched | matched | rejected
    company_action   TEXT        NOT NULL DEFAULT 'pending',    -- pending | liked | skipped
    candidate_action TEXT        NOT NULL DEFAULT 'pending',    -- pending | liked | skipped
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (job_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_job_matches_user ON "project-manager".job_matches(user_id);
CREATE INDEX IF NOT EXISTS idx_job_matches_job_status ON "project-manager".job_matches(job_id, status);
