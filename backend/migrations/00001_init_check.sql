-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS schema_smoke_test (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS schema_smoke_test;
-- +goose StatementEnd
