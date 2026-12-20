-- name: CreateSession :exec
INSERT INTO sessions (token_hash, player_id, expires_at, guest_result_id)
VALUES ($1, $2, $3, $4);

-- name: PlayerBySession :one
SELECT players.*
FROM sessions
JOIN players ON players.id = sessions.player_id
WHERE sessions.token_hash = sqlc.arg(token_hash)
  AND sessions.expires_at > sqlc.arg(now)
  AND players.banned_at IS NULL;

-- name: DeleteSession :exec
DELETE FROM sessions
WHERE token_hash = $1;

-- name: TakeGuestResult :one
SELECT player_id, guest_result_id
FROM sessions
WHERE token_hash = $1
  AND guest_result_id IS NOT NULL
FOR UPDATE;

-- name: ClearGuestResult :exec
UPDATE sessions
SET guest_result_id = NULL
WHERE token_hash = $1;
