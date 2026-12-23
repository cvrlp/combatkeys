-- name: CreateResult :one
INSERT INTO results (player_id, text_id, mode, test_length, rules_version, wpm, raw_wpm, accuracy, duration_ms, idempotency_key, consistency, cheat_check)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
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
WHERE player_id = sqlc.arg(player_id)
  AND (sqlc.narg(mode)::text IS NULL OR mode = sqlc.narg(mode)::text)
  AND (sqlc.narg(length)::bigint IS NULL OR test_length = sqlc.narg(length)::bigint)
  AND (sqlc.narg(before_at)::timestamptz IS NULL
       OR (created_at, id) < (sqlc.narg(before_at)::timestamptz, sqlc.narg(before_id)::uuid))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(max_results);

-- name: KeystrokesByResult :one
SELECT events
FROM keystrokes
WHERE result_id = $1;

-- name: DeleteExpiredKeystrokes :execrows
DELETE FROM keystrokes
WHERE NOT EXISTS (SELECT 1 FROM ghost_pool WHERE ghost_pool.id = keystrokes.result_id)
  AND (keystrokes.created_at < sqlc.arg(saved_before)::timestamptz
       OR EXISTS (SELECT 1
                  FROM anticheat_jobs
                  WHERE anticheat_jobs.result_id = keystrokes.result_id
                    AND anticheat_jobs.processed_at < sqlc.arg(processed_before)::timestamptz));

-- name: UncheckedResults :many
SELECT results.id, results.duration_ms, keystrokes.events
FROM results
JOIN keystrokes ON keystrokes.result_id = results.id
WHERE results.cheat_check IS NULL
ORDER BY results.id
LIMIT sqlc.arg(max_results);

-- name: SetChecks :execrows
UPDATE results
SET consistency = checked.consistency,
    cheat_check = checked.verdict
FROM (SELECT unnest(sqlc.arg(ids)::uuid[])             AS id,
             unnest(sqlc.arg(consistencies)::float8[]) AS consistency,
             unnest(sqlc.arg(verdicts)::text[])        AS verdict) AS checked
WHERE results.id = checked.id;

-- name: LastTypingTest :one
SELECT *
FROM results
WHERE player_id = sqlc.arg(player_id)
  AND mode IN ('solo', 'time', 'words')
  AND created_at > sqlc.arg(since)
ORDER BY created_at DESC, id DESC
LIMIT 1;

-- name: MoveResult :exec
UPDATE results
SET player_id = sqlc.arg(player_id)
WHERE results.id = sqlc.arg(id)
  AND NOT EXISTS (
      SELECT 1
      FROM results AS kept
      WHERE kept.player_id = sqlc.arg(player_id)
        AND kept.idempotency_key = results.idempotency_key
  );

-- name: PreviousBest :one
SELECT COALESCE(max(wpm), 0)::float8 AS wpm
FROM results
WHERE player_id = sqlc.arg(player_id)
  AND mode = sqlc.arg(mode)
  AND test_length = sqlc.arg(length)::integer
  AND (created_at, id) < (sqlc.arg(before_at)::timestamptz, sqlc.arg(before_id)::uuid);
