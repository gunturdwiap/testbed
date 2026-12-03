-- +goose Up
CREATE TABLE IF NOT EXISTS tokens (
  hash bytea PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  expiry timestamptz(0) NOT NULL,
  scope text NOT NULL
);



-- +goose Down
DROP TABLE IF EXISTS tokens;
