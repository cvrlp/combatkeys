-- name: CreateSession :exec
INSERT INTO sessions (token_hash, player_id, expires_at)
VALUES ($1, $2, $3);

-- name: PlayerBySession :one
SELECT players.*
FROM sessions
JOIN players ON players.id = sessions.player_id
WHERE sessions.token_hash = sqlc.arg(token_hash)
  AND sessions.expires_at > sqlc.arg(now);
