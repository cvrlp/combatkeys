-- name: CreatePlayer :one
INSERT INTO players (nickname)
VALUES ($1)
RETURNING *;

-- name: UpdatePlayer :one
UPDATE players
SET nickname                 = COALESCE(sqlc.narg(nickname), nickname),
    ghost_consent            = COALESCE(sqlc.narg(ghost_consent), ghost_consent),
    ghost_consent_at         = CASE WHEN sqlc.narg(ghost_consent)::boolean IS NULL THEN ghost_consent_at ELSE now() END,
    hidden_from_leaderboards = COALESCE(sqlc.narg(hidden_from_leaderboards), hidden_from_leaderboards)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeletePlayer :execrows
DELETE FROM players
WHERE id = $1;
