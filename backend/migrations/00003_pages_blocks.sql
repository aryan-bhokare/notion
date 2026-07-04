-- +goose Up

-- pages: the top-level document. A page is the root that owns a tree of blocks.
-- workspace_id on every table is the shard key — required for future Postgres sharding.
CREATE TABLE pages (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID        NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    title        TEXT        NOT NULL DEFAULT '',
    icon         TEXT        NOT NULL DEFAULT '',
    created_by   UUID        NOT NULL REFERENCES users(id),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_pages_workspace ON pages(workspace_id);

-- blocks: EVERY piece of content is a block — paragraph, heading, image, to-do, etc.
-- This is the materialized read-model: always up-to-date, always directly queryable.
-- Load a page = SELECT * FROM blocks WHERE page_id = ?  (no replay, no blob).
CREATE TABLE blocks (
    id           UUID             PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID             NOT NULL,
    page_id      UUID             NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
    parent_id    UUID             REFERENCES blocks(id) ON DELETE CASCADE,
    type         TEXT             NOT NULL,
    properties   JSONB            NOT NULL DEFAULT '{}',
    -- position is a float so we can always insert between two items by taking the
    -- midpoint. No renumbering needed. (float64 gives ~52 bisections before precision
    -- issues — plenty for v1. We'll upgrade to string-based fractional index later.)
    position     DOUBLE PRECISION NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ      NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_blocks_page    ON blocks(page_id);
CREATE INDEX idx_blocks_parent  ON blocks(parent_id);

-- block_operations: the append-only log of every change ever made to a page.
-- This is the write-model. seq is monotonically increasing per page.
-- Purpose: catch-up for reconnecting clients (Phase 4), audit trail, undo (later).
-- Rule: NEVER delete rows. Only append.
CREATE TABLE block_operations (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    page_id    UUID        NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
    seq        BIGINT      NOT NULL,
    op_type    TEXT        NOT NULL,  -- insert_block | update_block_property | move_block | delete_block
    payload    JSONB       NOT NULL,
    actor_id   UUID        NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    -- (page_id, seq) must be unique — no two ops can have the same seq on the same page.
    UNIQUE (page_id, seq)
);

CREATE INDEX idx_block_ops_page_seq ON block_operations(page_id, seq);

-- +goose Down
DROP INDEX IF EXISTS idx_block_ops_page_seq;
DROP TABLE IF EXISTS block_operations;
DROP INDEX IF EXISTS idx_blocks_parent;
DROP INDEX IF EXISTS idx_blocks_page;
DROP TABLE IF EXISTS blocks;
DROP INDEX IF EXISTS idx_pages_workspace;
DROP TABLE IF EXISTS pages;
