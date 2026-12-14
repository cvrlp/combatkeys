-- name: CreateResult :one
INSERT INTO results (player_id, text_id, mode, test_length, rules_version, wpm, raw_wpm, accuracy, duration_ms, idempotency_key)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (player_id, idempotency_key) DO NOTHING
RETURNING *;

-- name: ResultByIdempotencyKey :one
SELECT *
FROM results
WHERE player_id = $1
  AND idempotency_key = $2;

-- name: CreateKeystrokes :exec
INSERT INTO keystrokes (result_id, events, event_count, words)
VALUES ($1, $2, $3, $4);

-- name: CreateAnticheatJob :exec
INSERT INTO anticheat_jobs (result_id)
VALUES ($1);

-- name: ResultsByPlayer :many
SELECT *
FROM results
WHERE player_id = $1
ORDER BY created_at DESC, id DESC
LIMIT $2;

-- name: KeystrokesByResult :one
SELECT events
FROM keystrokes
WHERE result_id = $1;
