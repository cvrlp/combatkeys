-- +goose Up
ALTER TABLE players
    ADD COLUMN banned_at timestamptz,
    ADD CONSTRAINT players_only_accounts_banned CHECK (kind = 'user' OR banned_at IS NULL);

-- +goose Down
ALTER TABLE players
    DROP CONSTRAINT players_only_accounts_banned,
    DROP COLUMN banned_at;
