-- +goose Up
ALTER TABLE players ADD COLUMN signed_up_at timestamptz;
UPDATE players SET signed_up_at = created_at WHERE kind = 'user';
ALTER TABLE players
    ADD CONSTRAINT players_user_has_sign_up_time CHECK ((kind = 'user') = (signed_up_at IS NOT NULL));

-- +goose Down
ALTER TABLE players
    DROP CONSTRAINT players_user_has_sign_up_time,
    DROP COLUMN signed_up_at;
