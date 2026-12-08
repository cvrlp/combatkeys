-- name: UpsertText :exec
INSERT INTO texts (id, body, source, license, word_count)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (id) DO UPDATE
SET body       = EXCLUDED.body,
    source     = EXCLUDED.source,
    license    = EXCLUDED.license,
    word_count = EXCLUDED.word_count,
    active     = true;

-- name: DeactivateTextsExcept :exec
UPDATE texts
SET active = false
WHERE active
  AND NOT (id = ANY (sqlc.arg(keep_ids)::text[]));

-- name: RandomText :one
SELECT *
FROM texts
WHERE active
ORDER BY (id = sqlc.arg(exclude_id)), random()
LIMIT 1;

-- name: TextByID :one
SELECT *
FROM texts
WHERE id = $1;
