-- +goose Up
ALTER TABLE results
    ADD COLUMN consistency double precision,
    ADD COLUMN cheat_check text CHECK (cheat_check IN ('passed', 'too_even', 'too_fast'));

-- +goose Down
ALTER TABLE results
    DROP COLUMN cheat_check,
    DROP COLUMN consistency;
