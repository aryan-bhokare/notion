-- +goose Up

-- users: every person who can log in.
CREATE TABLE users (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    name          TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- workspaces: the top-level container. Every table will carry workspace_id
-- so we can shard by it later (mirrors how Notion scales Postgres).
CREATE TABLE workspaces (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT        NOT NULL,
    created_by UUID        NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- memberships: who belongs to which workspace and at what role.
CREATE TABLE memberships (
    workspace_id UUID        NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    user_id      UUID        NOT NULL REFERENCES users(id)       ON DELETE CASCADE,
    role         TEXT        NOT NULL CHECK (role IN ('owner', 'admin', 'member')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (workspace_id, user_id)
);

-- Fast lookup: "which workspaces does this user belong to?"
CREATE INDEX idx_memberships_user_id ON memberships(user_id);

-- +goose Down
DROP INDEX  IF EXISTS idx_memberships_user_id;
DROP TABLE  IF EXISTS memberships;
DROP TABLE  IF EXISTS workspaces;
DROP TABLE  IF EXISTS users;
