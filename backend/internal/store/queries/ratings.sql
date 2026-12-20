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

-- name: RaceLeaderboard :many
WITH listed AS (
    SELECT id, nickname, race_rating, rated_races, race_wins,
           row_number() OVER (ORDER BY race_rating DESC, race_wins DESC, id) AS rank
    FROM players
    WHERE kind = 'user'
      AND banned_at IS NULL
      AND NOT hidden_from_leaderboards
      AND rated_races >= sqlc.arg(min_races)
    ORDER BY rank
    LIMIT sqlc.arg(max_entries) OFFSET sqlc.arg(skip)
)
SELECT listed.rank, listed.nickname AS name, listed.race_rating, listed.rated_races, listed.race_wins,
       COALESCE(clean.races, 0)               AS clean_races,
       COALESCE(clean.average_wpm, 0)::float8 AS average_wpm
FROM listed
LEFT JOIN (
    SELECT results.player_id, count(*) AS races, avg(results.wpm) AS average_wpm
    FROM results
    JOIN races ON races.id = results.race_id
    WHERE results.player_id IN (SELECT id FROM listed)
      AND races.kind = 'public'
      AND results.cheat_check = 'passed'
      AND results.removed_at IS NULL
    GROUP BY results.player_id
) AS clean ON clean.player_id = listed.id
ORDER BY listed.rank;

-- name: RaceRank :one
WITH listed AS (
    SELECT id, row_number() OVER (ORDER BY race_rating DESC, race_wins DESC, id) AS rank
    FROM players
    WHERE kind = 'user'
      AND banned_at IS NULL
      AND NOT hidden_from_leaderboards
      AND rated_races >= sqlc.arg(min_races)
)
SELECT rank
FROM listed
WHERE id = sqlc.arg(player_id);
