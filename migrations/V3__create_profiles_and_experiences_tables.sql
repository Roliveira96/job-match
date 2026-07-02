-- Tabelas de Perfil e Histórico Profissional

CREATE TABLE IF NOT EXISTS "project-manager".profiles (
    id            UUID        PRIMARY KEY,
    user_id       UUID        NOT NULL UNIQUE REFERENCES "project-manager".users(id) ON DELETE CASCADE,
    bio           TEXT,
    title         TEXT,
    github_url    TEXT,
    linkedin_url  TEXT,
    portfolio_url TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS "project-manager".experiences (
    id          UUID        PRIMARY KEY,
    user_id     UUID        NOT NULL REFERENCES "project-manager".users(id) ON DELETE CASCADE,
    company     TEXT        NOT NULL,
    role        TEXT        NOT NULL,
    start_date  TIMESTAMPTZ NOT NULL,
    end_date    TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS "project-manager".technologies (
    id   UUID PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS "project-manager".experience_technologies (
    experience_id UUID NOT NULL REFERENCES "project-manager".experiences(id) ON DELETE CASCADE,
    technology_id UUID NOT NULL REFERENCES "project-manager".technologies(id) ON DELETE CASCADE,
    PRIMARY KEY (experience_id, technology_id)
);

-- Popular tecnologias do ecossistema
INSERT INTO "project-manager".technologies (id, name) VALUES
    ('019067b5-7c00-7000-8000-000000000001', 'Go'),
    ('019067b5-7c00-7000-8000-000000000002', 'React'),
    ('019067b5-7c00-7000-8000-000000000003', 'Next.js'),
    ('019067b5-7c00-7000-8000-000000000004', 'TypeScript'),
    ('019067b5-7c00-7000-8000-000000000005', 'PostgreSQL'),
    ('019067b5-7c00-7000-8000-000000000006', 'Redis'),
    ('019067b5-7c00-7000-8000-000000000007', 'NATS'),
    ('019067b5-7c00-7000-8000-000000000008', 'Docker'),
    ('019067b5-7c00-7000-8000-000000000009', 'Python'),
    ('019067b5-7c00-7000-8000-00000000000a', 'Node.js')
ON CONFLICT (name) DO NOTHING;
