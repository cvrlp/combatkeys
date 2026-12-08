-- +goose Up
CREATE TABLE results (
    id              uuid             PRIMARY KEY DEFAULT gen_random_uuid(),
    player_id       uuid             NOT NULL REFERENCES players (id) ON DELETE CASCADE,
    text_id         text             NOT NULL REFERENCES texts (id),
    mode            text             NOT NULL CHECK (mode IN ('solo', 'race')),
    rules_version   integer          NOT NULL,
    wpm             double precision NOT NULL,
    raw_wpm         double precision NOT NULL,
    accuracy        double precision NOT NULL,
    duration_ms     integer          NOT NULL,
    vs_ghosts       boolean          NOT NULL DEFAULT false,
    idempotency_key text,
    created_at      timestamptz      NOT NULL DEFAULT now(),
    UNIQUE (player_id, idempotency_key)
);

CREATE INDEX results_player_id_created_at_idx ON results (player_id, created_at DESC);

CREATE TABLE keystrokes (
    result_id   uuid        PRIMARY KEY REFERENCES results (id) ON DELETE CASCADE,
    events      bytea       NOT NULL,
    event_count integer     NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE anticheat_jobs (
    id           bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    result_id    uuid        NOT NULL UNIQUE REFERENCES results (id) ON DELETE CASCADE,
    status       text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processed')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    processed_at timestamptz,
    CONSTRAINT anticheat_jobs_processed_has_time
        CHECK ((status = 'processed') = (processed_at IS NOT NULL))
);

-- +goose Down
DROP TABLE anticheat_jobs;
DROP TABLE keystrokes;
DROP TABLE results;
