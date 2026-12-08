-- +goose Up
CREATE TABLE texts (
    id         text        PRIMARY KEY,
    body       text        NOT NULL,
    source     text        NOT NULL,
    license    text        NOT NULL CHECK (license IN ('public-domain', 'original')),
    word_count integer     NOT NULL,
    active     boolean     NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE texts;
