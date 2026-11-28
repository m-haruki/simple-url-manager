-- +goose Up
CREATE TABLE test_table (
  id uuid NOT NULL DEFAULT gen_random_uuid(),
  name text NOT NULL
);

-- +goose Down
DROP TABLE test_table;
