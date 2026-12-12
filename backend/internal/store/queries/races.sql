-- name: CreateRace :exec
INSERT INTO races (id, room_code, kind, text_id, started_at, finished_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: CreateRaceParticipant :exec
INSERT INTO race_participants (race_id, player_id, position, finished_at, did_not_finish)
VALUES ($1, $2, $3, $4, $5);

-- name: CreateRaceResult :one
INSERT INTO results (player_id, text_id, mode, race_id, rules_version, wpm, raw_wpm, accuracy, duration_ms)
VALUES ($1, $2, 'race', $3, $4, $5, $6, $7, $8)
RETURNING *;
