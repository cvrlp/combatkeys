-- name: CreateRace :exec
INSERT INTO races (id, room_code, kind, text_id, started_at, finished_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: CreateRaceParticipant :execrows
INSERT INTO race_participants (race_id, player_id, position, finished_at, did_not_finish)
SELECT sqlc.arg(race_id)::uuid, players.id, sqlc.narg(position)::integer, sqlc.narg(finished_at)::timestamptz, sqlc.arg(did_not_finish)::boolean
FROM players
WHERE players.id = sqlc.arg(player_id);

-- name: CreateGhostParticipant :exec
INSERT INTO race_participants (race_id, is_ghost, ghost_result_id, position, finished_at, did_not_finish)
VALUES (sqlc.arg(race_id), true, (SELECT results.id FROM results WHERE results.id = sqlc.arg(result_id)), sqlc.arg(position), sqlc.arg(finished_at), false);

-- name: CreateRaceResult :one
INSERT INTO results (player_id, text_id, mode, race_id, rules_version, wpm, raw_wpm, accuracy, duration_ms, vs_ghosts, consistency, cheat_check)
VALUES ($1, $2, 'race', $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;
