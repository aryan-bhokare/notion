-- +goose Up
-- Enable the pgvector extension. We're not using it yet (RAG is deferred),
-- but enabling it now costs nothing and avoids a future migration.
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS vector;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP EXTENSION IF EXISTS vector;
-- +goose StatementEnd
