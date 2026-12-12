-- +goose Up
CREATE TABLE races (
    id          uuid        PRIMARY KEY,
    room_code   text        NOT NULL,
    kind        text        NOT NULL CHECK (kind IN ('public', 'private')),
    text_id     text        NOT NULL REFERENCES texts (id),
    started_at  timestamptz NOT NULL,
    finished_at timestamptz NOT NULL,
    CONSTRAINT races_finish_after_start CHECK (finished_at >= started_at)
);

CREATE TABLE race_participants (
    id             bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    race_id        uuid        NOT NULL REFERENCES races (id) ON DELETE CASCADE,
    player_id      uuid        NOT NULL REFERENCES players (id) ON DELETE CASCADE,
    position       integer     CHECK (position >= 1),
    finished_at    timestamptz,
    did_not_finish boolean     NOT NULL,
    UNIQUE (race_id, player_id),
    UNIQUE (race_id, position),
    CONSTRAINT race_participants_position_unless_dnf
        CHECK ((position IS NULL) = did_not_finish),
    CONSTRAINT race_participants_finish_time_unless_dnf
        CHECK ((finished_at IS NULL) = did_not_finish)
);

CREATE INDEX race_participants_player_id_idx ON race_participants (player_id);

ALTER TABLE results
    ADD COLUMN race_id uuid REFERENCES races (id),
    ADD CONSTRAINT results_race_mode_has_race CHECK ((mode = 'race') = (race_id IS NOT NULL));

CREATE INDEX results_race_id_idx ON results (race_id);

-- +goose Down
ALTER TABLE results DROP COLUMN race_id;
DROP TABLE race_participants;
DROP TABLE races;
