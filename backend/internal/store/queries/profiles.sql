-- name: AccountByName :one
SELECT *
FROM players
WHERE kind = 'user'
  AND lower(nickname) = lower(sqlc.arg(name));

-- name: ResultTotals :one
SELECT count(*) FILTER (WHERE mode IN ('solo', 'time', 'words')) AS tests_completed,
       (COALESCE(sum(duration_ms), 0) / 1000)::bigint           AS seconds_typing
FROM results
WHERE player_id = $1;

-- name: BestResults :many
SELECT DISTINCT ON (mode, test_length) *
FROM results
WHERE player_id = $1
  AND mode IN ('time', 'words')
ORDER BY mode, test_length, wpm DESC, accuracy DESC, created_at, id;
