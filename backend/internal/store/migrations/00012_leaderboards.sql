-- +goose Up
ALTER TABLE players
    ADD COLUMN hidden_from_leaderboards boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT players_only_accounts_hide CHECK (kind = 'user' OR NOT hidden_from_leaderboards);
ALTER TABLE results
    ADD COLUMN removed_at timestamptz,
    ADD CONSTRAINT results_checked_together CHECK ((consistency IS NULL) = (cheat_check IS NULL));
CREATE INDEX results_leaderboard_idx ON results (mode, test_length, player_id, wpm DESC, accuracy DESC, created_at, id)
    WHERE cheat_check = 'passed' AND removed_at IS NULL;
CREATE INDEX results_typing_time_idx ON results (player_id) INCLUDE (duration_ms);

-- +goose Down
DROP INDEX results_typing_time_idx;
DROP INDEX results_leaderboard_idx;
ALTER TABLE results
    DROP CONSTRAINT results_checked_together,
    DROP COLUMN removed_at;
ALTER TABLE players
    DROP CONSTRAINT players_only_accounts_hide,
    DROP COLUMN hidden_from_leaderboards;
