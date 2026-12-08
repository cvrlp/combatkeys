-- +goose Up
CREATE TABLE players (
    id               uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    nickname         text        NOT NULL,
    kind             text        NOT NULL DEFAULT 'guest' CHECK (kind IN ('guest', 'user')),
    ghost_consent    boolean,
    ghost_consent_at timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT players_ghost_consent_has_time
        CHECK ((ghost_consent IS NULL) = (ghost_consent_at IS NULL))
);

CREATE TABLE sessions (
    token_hash bytea       PRIMARY KEY,
    player_id  uuid        NOT NULL REFERENCES players (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL
);

CREATE INDEX sessions_player_id_idx ON sessions (player_id);

-- +goose Down
DROP TABLE sessions;
DROP TABLE players;
