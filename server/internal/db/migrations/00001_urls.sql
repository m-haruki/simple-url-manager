-- +goose Up
CREATE TABLE urls (
  id uuid NOT NULL DEFAULT gen_random_uuid(),
  slug text NOT NULL,
  to_url text NOT NULL,
  method text NOT NULL,
  created_at timestamptz NOT NULL, -- Set by Go for consistent timestamp handling
  expire timestamptz NOT NULL,
  PRIMARY KEY (id)
);

-- +goose Down
DROP TABLE urls;
