-- name: MakeAccount :one
UPDATE players
SET kind         = 'user',
    firebase_uid = sqlc.arg(firebase_uid),
    nickname     = sqlc.arg(username),
    signed_up_at = sqlc.arg(signed_up_at)
WHERE id = sqlc.arg(id)
  AND kind = 'guest'
RETURNING *;

-- name: DeletePlayerSessions :exec
DELETE FROM sessions
WHERE player_id = $1;

-- name: FirebaseUserHasAccount :one
SELECT EXISTS (
    SELECT 1
    FROM players
    WHERE firebase_uid = $1
);

-- name: NameTaken :one
SELECT EXISTS (
    SELECT 1
    FROM players
    WHERE kind = 'user'
      AND lower(nickname) = lower(sqlc.arg(name))
);

-- name: AccountByFirebaseUID :one
SELECT *
FROM players
WHERE firebase_uid = $1;

-- name: RenameAccount :one
UPDATE players
SET nickname        = sqlc.arg(username),
    name_changed_at = sqlc.arg(now)
WHERE id = sqlc.arg(id)
  AND kind = 'user'
RETURNING *;

-- name: BanAccount :one
UPDATE players
SET banned_at = COALESCE(banned_at, sqlc.arg(now)::timestamptz)
WHERE kind = 'user'
  AND lower(nickname) = lower(sqlc.arg(name))
RETURNING *;

-- name: UnbanAccount :one
UPDATE players
SET banned_at = NULL
WHERE kind = 'user'
  AND lower(nickname) = lower(sqlc.arg(name))
RETURNING *;

-- name: Notify :exec
SELECT pg_notify(sqlc.arg(channel)::text, sqlc.arg(payload)::text);
