-- name: AccountByName :one
SELECT *
FROM players
WHERE kind = 'user'
  AND banned_at IS NULL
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

-- name: RecentForm :one
SELECT count(*)                           AS tests,
       COALESCE(avg(wpm), 0)::float8      AS wpm,
       COALESCE(avg(accuracy), 0)::float8 AS accuracy
FROM (SELECT wpm, accuracy
      FROM results
      WHERE player_id = $1
        AND mode IN ('solo', 'time', 'words')
      ORDER BY created_at DESC, id DESC
      LIMIT 10) AS recent;

-- name: SetDetails :execrows
UPDATE players
SET bio        = NULLIF(sqlc.narg(bio)::text, ''),
    github     = NULLIF(sqlc.narg(github)::text, ''),
    x_username = NULLIF(sqlc.narg(x_username)::text, ''),
    website    = NULLIF(sqlc.narg(website)::text, '')
WHERE id = sqlc.arg(id)
  AND kind = 'user';

-- name: ClearDetails :execrows
UPDATE players
SET bio        = NULL,
    github     = NULL,
    x_username = NULL,
    website    = NULL
WHERE kind = 'user'
  AND lower(nickname) = lower(sqlc.arg(name));
