-- name: Leaderboard :many
WITH best AS (
    SELECT DISTINCT ON (results.player_id) results.id, results.player_id
    FROM results
    WHERE results.mode = sqlc.arg(mode)
      AND results.test_length = sqlc.arg(length)::integer
      AND results.cheat_check = 'passed'
      AND results.removed_at IS NULL
      AND (sqlc.narg(since)::timestamptz IS NULL OR results.created_at >= sqlc.narg(since)::timestamptz)
    ORDER BY results.player_id, results.wpm DESC, results.accuracy DESC, results.created_at, results.id
)
SELECT row_number() OVER (ORDER BY results.wpm DESC, results.accuracy DESC, results.created_at, results.id) AS rank,
       players.nickname AS name,
       sqlc.embed(results)
FROM best
JOIN results ON results.id = best.id
JOIN players ON players.id = best.player_id
WHERE players.kind = 'user'
  AND players.banned_at IS NULL
  AND NOT players.hidden_from_leaderboards
  AND (SELECT sum(typed.duration_ms) FROM results AS typed WHERE typed.player_id = players.id) >= sqlc.arg(min_typing_ms)::bigint
ORDER BY rank
LIMIT sqlc.arg(max_entries) OFFSET sqlc.arg(skip);

-- name: Places :many
WITH best AS (
    SELECT DISTINCT ON (mode, test_length, player_id) id, player_id, mode, test_length, wpm, accuracy, created_at
    FROM results
    WHERE mode IN ('time', 'words')
      AND cheat_check = 'passed'
      AND removed_at IS NULL
    ORDER BY mode, test_length, player_id, wpm DESC, accuracy DESC, created_at, id
),
ranked AS (
    SELECT best.player_id, best.mode, best.test_length,
           row_number() OVER (PARTITION BY best.mode, best.test_length
                              ORDER BY best.wpm DESC, best.accuracy DESC, best.created_at, best.id) AS rank
    FROM best
    JOIN players ON players.id = best.player_id
    WHERE players.kind = 'user'
      AND players.banned_at IS NULL
      AND NOT players.hidden_from_leaderboards
      AND (SELECT sum(typed.duration_ms) FROM results AS typed WHERE typed.player_id = players.id) >= sqlc.arg(min_typing_ms)::bigint
)
SELECT ranked.mode, ranked.test_length::integer AS length, ranked.rank
FROM ranked
WHERE ranked.player_id = sqlc.arg(player_id)::uuid
ORDER BY ranked.mode, ranked.test_length;

-- name: RecentEntries :many
SELECT players.nickname AS name,
       sqlc.embed(results)
FROM results
JOIN players ON players.id = results.player_id
WHERE players.kind = 'user'
  AND results.mode IN ('time', 'words')
ORDER BY results.created_at DESC, results.id DESC
LIMIT sqlc.arg(max_entries);

-- name: SetResultRemoved :execrows
UPDATE results
SET removed_at = sqlc.narg(removed_at)
WHERE id = sqlc.arg(id);
