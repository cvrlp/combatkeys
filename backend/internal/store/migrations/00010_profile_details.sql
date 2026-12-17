-- +goose Up
ALTER TABLE players
    ADD COLUMN bio        text,
    ADD COLUMN github     text,
    ADD COLUMN x_username text,
    ADD COLUMN website    text,
    ADD CONSTRAINT players_only_accounts_have_details CHECK (
        kind = 'user' OR (bio IS NULL AND github IS NULL AND x_username IS NULL AND website IS NULL)
    ),
    ADD CONSTRAINT players_details_fit CHECK (
        length(bio) BETWEEN 1 AND 250
        AND length(github) BETWEEN 1 AND 39
        AND length(x_username) BETWEEN 1 AND 15
        AND length(website) BETWEEN 1 AND 200
    );

-- +goose Down
ALTER TABLE players
    DROP CONSTRAINT players_details_fit,
    DROP CONSTRAINT players_only_accounts_have_details,
    DROP COLUMN website,
    DROP COLUMN x_username,
    DROP COLUMN github,
    DROP COLUMN bio;
