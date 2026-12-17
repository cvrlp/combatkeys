-- +goose Up
ALTER TABLE players
    ADD COLUMN firebase_uid    text UNIQUE,
    ADD COLUMN name_changed_at timestamptz,
    ADD CONSTRAINT players_user_has_firebase_uid CHECK ((kind = 'user') = (firebase_uid IS NOT NULL));
CREATE UNIQUE INDEX players_username_idx ON players (lower(nickname)) WHERE kind = 'user';

-- +goose Down
DROP INDEX players_username_idx;
ALTER TABLE players
    DROP CONSTRAINT players_user_has_firebase_uid,
    DROP COLUMN name_changed_at,
    DROP COLUMN firebase_uid;
