-- name: LockRatings :many
SELECT id, race_rating
FROM players
WHERE id = ANY(sqlc.arg(ids)::uuid[])
  AND kind = 'user'
  AND banned_at IS NULL
ORDER BY id
FOR NO KEY UPDATE;

-- name: SetRating :exec
UPDATE players
SET race_rating = sqlc.arg(rating),
    rated_races = rated_races + 1,
    race_wins   = race_wins + CASE WHEN sqlc.arg(won)::boolean THEN 1 ELSE 0 END
WHERE id = sqlc.arg(player_id);

-- name: RecordRatingChange :exec
UPDATE race_participants
SET rating_before = sqlc.arg(rating_before)::float8,
    rating_after  = sqlc.arg(rating_after)::float8
WHERE race_id = sqlc.arg(race_id)
  AND player_id = sqlc.arg(player_id)::uuid;
