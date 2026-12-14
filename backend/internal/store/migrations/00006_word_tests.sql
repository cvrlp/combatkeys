-- +goose Up
ALTER TABLE results
    ALTER COLUMN text_id DROP NOT NULL,
    ADD COLUMN test_length integer,
    DROP CONSTRAINT results_mode_check,
    ADD CONSTRAINT results_mode_check CHECK (mode IN ('solo', 'race', 'time', 'words')),
    ADD CONSTRAINT results_text_unless_words CHECK ((text_id IS NULL) = (mode IN ('time', 'words'))),
    ADD CONSTRAINT results_length_only_for_words CHECK ((test_length IS NOT NULL) = (mode IN ('time', 'words')));

ALTER TABLE keystrokes ADD COLUMN words text;

-- +goose Down
DELETE FROM results WHERE mode IN ('time', 'words');
ALTER TABLE keystrokes DROP COLUMN words;
ALTER TABLE results
    DROP CONSTRAINT results_length_only_for_words,
    DROP CONSTRAINT results_text_unless_words,
    DROP CONSTRAINT results_mode_check,
    ADD CONSTRAINT results_mode_check CHECK (mode IN ('solo', 'race')),
    DROP COLUMN test_length,
    ALTER COLUMN text_id SET NOT NULL;
