-- +goose Up
CREATE TABLE IF NOT EXISTS events (
  id TEXT NOT NULL,
  name TEXT NOT NULL,
  date TIMESTAMPTZ NOT NULL,
  data JSONB,
  created_at TIMESTAMPTZ DEFAULT now(),

  PRIMARY KEY (id, name)
);

-- +goose Down
SELECT 'down SQL query';
