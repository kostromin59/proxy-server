-- +goose Up
CREATE TABLE IF NOT EXISTS accounts (
  login VARCHAR(255) NOT NULL UNIQUE PRIMARY KEY,
  hash TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
SELECT 'down SQL query';
