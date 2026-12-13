-- name: GhostText :one
SELECT texts.*
FROM texts
CROSS JOIN LATERAL (
    (SELECT ghost_pool.wpm - sqlc.arg(target_wpm)::float8 AS gap
     FROM ghost_pool
     WHERE ghost_pool.text_id = texts.id
       AND ghost_pool.rules_version = sqlc.arg(rules_version)
       AND (ghost_pool.player_id = ANY (sqlc.arg(exclude_players)::uuid[])) IS NOT TRUE
       AND ghost_pool.wpm >= sqlc.arg(target_wpm)::float8
     ORDER BY ghost_pool.wpm
     LIMIT sqlc.arg(wanted)::int)
    UNION ALL
    (SELECT sqlc.arg(target_wpm)::float8 - ghost_pool.wpm
     FROM ghost_pool
     WHERE ghost_pool.text_id = texts.id
       AND ghost_pool.rules_version = sqlc.arg(rules_version)
       AND (ghost_pool.player_id = ANY (sqlc.arg(exclude_players)::uuid[])) IS NOT TRUE
       AND ghost_pool.wpm < sqlc.arg(target_wpm)::float8
     ORDER BY ghost_pool.wpm DESC
     LIMIT sqlc.arg(wanted)::int)
    ORDER BY gap
    LIMIT sqlc.arg(wanted)::int
) AS nearest
WHERE texts.active
  AND texts.id <> sqlc.arg(exclude_text)
GROUP BY texts.id
ORDER BY count(*) DESC, floor(max(nearest.gap) / (0.15 * sqlc.arg(target_wpm)::float8)), random()
LIMIT 1;

-- name: GhostRecordings :many
WITH nearest AS (
    (SELECT ghost_pool.id, ghost_pool.mode, ghost_pool.wpm - sqlc.arg(target_wpm)::float8 AS gap
     FROM ghost_pool
     WHERE ghost_pool.text_id = sqlc.arg(text_id)
       AND ghost_pool.rules_version = sqlc.arg(rules_version)
       AND (ghost_pool.player_id = ANY (sqlc.arg(exclude_players)::uuid[])) IS NOT TRUE
       AND ghost_pool.wpm >= sqlc.arg(target_wpm)::float8
     ORDER BY ghost_pool.wpm
     LIMIT sqlc.arg(max_rows)::int)
    UNION ALL
    (SELECT ghost_pool.id, ghost_pool.mode, sqlc.arg(target_wpm)::float8 - ghost_pool.wpm
     FROM ghost_pool
     WHERE ghost_pool.text_id = sqlc.arg(text_id)
       AND ghost_pool.rules_version = sqlc.arg(rules_version)
       AND (ghost_pool.player_id = ANY (sqlc.arg(exclude_players)::uuid[])) IS NOT TRUE
       AND ghost_pool.wpm < sqlc.arg(target_wpm)::float8
     ORDER BY ghost_pool.wpm DESC
     LIMIT sqlc.arg(max_rows)::int)
)
SELECT nearest.id, nearest.mode, keystrokes.events
FROM nearest
JOIN keystrokes ON keystrokes.result_id = nearest.id
ORDER BY floor(nearest.gap / (0.15 * sqlc.arg(target_wpm)::float8)), random()
LIMIT sqlc.arg(max_rows)::int;

-- name: AverageWPM :many
SELECT recent.player_id, avg(recent.wpm)::float8 AS wpm
FROM players
CROSS JOIN LATERAL (
    SELECT results.player_id, results.wpm
    FROM results
    WHERE results.player_id = players.id
    ORDER BY results.created_at DESC
    LIMIT sqlc.arg(last_results)
) AS recent
WHERE players.id = ANY (sqlc.arg(player_ids)::uuid[])
GROUP BY recent.player_id;
