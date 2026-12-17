-- +goose Up
ALTER TABLE sessions ADD COLUMN guest_result_id uuid REFERENCES results (id) ON DELETE SET NULL;
CREATE INDEX sessions_guest_result_id_idx ON sessions (guest_result_id) WHERE guest_result_id IS NOT NULL;

-- +goose Down
DROP INDEX sessions_guest_result_id_idx;
ALTER TABLE sessions DROP COLUMN guest_result_id;
