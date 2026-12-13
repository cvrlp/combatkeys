-- +goose Up
CREATE VIEW ghost_pool AS
SELECT results.id,
       results.player_id,
       results.text_id,
       results.mode,
       results.rules_version,
       results.wpm
FROM results
JOIN players ON players.id = results.player_id
JOIN keystrokes ON keystrokes.result_id = results.id
LEFT JOIN races ON races.id = results.race_id
WHERE players.ghost_consent
  AND (results.mode = 'solo' OR races.kind = 'public');

CREATE INDEX results_text_id_rules_version_wpm_idx ON results (text_id, rules_version, wpm);

ALTER TABLE race_participants
    ALTER COLUMN player_id DROP NOT NULL,
    ADD COLUMN is_ghost        boolean NOT NULL DEFAULT false,
    ADD COLUMN ghost_result_id uuid    REFERENCES results (id) ON DELETE SET NULL,
    ADD CONSTRAINT race_participants_player_unless_ghost
        CHECK ((player_id IS NULL) = is_ghost),
    ADD CONSTRAINT race_participants_source_only_for_ghosts
        CHECK (is_ghost OR ghost_result_id IS NULL);

CREATE INDEX race_participants_ghost_result_id_idx ON race_participants (ghost_result_id);

-- +goose Down
DELETE FROM race_participants WHERE is_ghost;
ALTER TABLE race_participants
    DROP COLUMN ghost_result_id,
    DROP COLUMN is_ghost,
    ALTER COLUMN player_id SET NOT NULL;
DROP INDEX results_text_id_rules_version_wpm_idx;
DROP VIEW ghost_pool;
