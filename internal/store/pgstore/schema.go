package pgstore

const schemaSQL = `
CREATE EXTENSION IF NOT EXISTS vector;

-- Repos table
CREATE TABLE IF NOT EXISTS repos (
    id          TEXT PRIMARY KEY,
    url         TEXT UNIQUE NOT NULL,
    name        TEXT NOT NULL,
    domain      TEXT NOT NULL DEFAULT '',
    rules_content   TEXT NOT NULL DEFAULT '',
    rules_updated   TIMESTAMPTZ,
    patterns_json   JSONB NOT NULL DEFAULT '[]',
    patterns_updated TIMESTAMPTZ,
    specs_json      JSONB NOT NULL DEFAULT '[]',
    specs_updated   TIMESTAMPTZ,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by  TEXT NOT NULL DEFAULT ''
);

-- Knowledge items (extracted from layers for search)
CREATE TABLE IF NOT EXISTS knowledge (
    id          TEXT PRIMARY KEY,
    repo_url    TEXT NOT NULL DEFAULT '',
    domain      TEXT NOT NULL DEFAULT '',
    scope       TEXT NOT NULL DEFAULT 'repo',
    type        TEXT NOT NULL,
    title       TEXT NOT NULL,
    content     TEXT NOT NULL,
    tags        TEXT[] NOT NULL DEFAULT '{}',
    status      TEXT NOT NULL DEFAULT 'auto',
    embedding   vector(1536),
    hit_count   INTEGER NOT NULL DEFAULT 0,
    useful_count INTEGER NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Add columns if not exist (for existing databases)
DO $$ BEGIN
    ALTER TABLE knowledge ADD COLUMN IF NOT EXISTS hit_count INTEGER NOT NULL DEFAULT 0;
    ALTER TABLE knowledge ADD COLUMN IF NOT EXISTS useful_count INTEGER NOT NULL DEFAULT 0;
EXCEPTION WHEN OTHERS THEN NULL;
END $$;

-- Full-text search index
CREATE INDEX IF NOT EXISTS idx_knowledge_fts ON knowledge
    USING gin(to_tsvector('simple', title || ' ' || content));

-- Vector similarity index (IVFFlat, create after data exists)
-- CREATE INDEX IF NOT EXISTS idx_knowledge_embedding ON knowledge
--     USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);

-- Scope/type filtering indexes
CREATE INDEX IF NOT EXISTS idx_knowledge_repo ON knowledge(repo_url);
CREATE INDEX IF NOT EXISTS idx_knowledge_domain ON knowledge(domain);
CREATE INDEX IF NOT EXISTS idx_knowledge_type ON knowledge(type);
CREATE INDEX IF NOT EXISTS idx_knowledge_scope ON knowledge(scope);

-- Domains view
CREATE INDEX IF NOT EXISTS idx_repos_domain ON repos(domain);

-- Migration: resize embedding column if needed (1024 -> 1536)
DO $$ BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'knowledge' AND column_name = 'embedding'
        AND udt_name = 'vector' AND character_maximum_length IS NULL
    ) THEN
        -- Drop old embeddings and resize column
        UPDATE knowledge SET embedding = NULL;
        ALTER TABLE knowledge ALTER COLUMN embedding TYPE vector(1536);
    END IF;
EXCEPTION WHEN OTHERS THEN NULL;
END $$;
`
