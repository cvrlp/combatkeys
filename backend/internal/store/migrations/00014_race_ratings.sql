-- +goose Up
ALTER TABLE players
    ADD COLUMN race_rating double precision NOT NULL DEFAULT 1000,
    ADD COLUMN rated_races integer          NOT NULL DEFAULT 0,
    ADD COLUMN race_wins   integer          NOT NULL DEFAULT 0,
    ADD CONSTRAINT players_wins_within_races CHECK (race_wins BETWEEN 0 AND rated_races),
    ADD CONSTRAINT players_only_accounts_rated CHECK (kind = 'user' OR (race_rating = 1000 AND rated_races = 0));
ALTER TABLE race_participants
    ADD COLUMN rating_before double precision,
    ADD COLUMN rating_after  double precision,
    ADD CONSTRAINT race_participants_rated_together CHECK ((rating_before IS NULL) = (rating_after IS NULL));

-- +goose Down
ALTER TABLE race_participants
    DROP CONSTRAINT race_participants_rated_together,
    DROP COLUMN rating_after,
    DROP COLUMN rating_before;
ALTER TABLE players
    DROP CONSTRAINT players_only_accounts_rated,
    DROP CONSTRAINT players_wins_within_races,
    DROP COLUMN race_wins,
    DROP COLUMN rated_races,
    DROP COLUMN race_rating;
