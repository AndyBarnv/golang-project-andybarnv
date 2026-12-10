-- name: AddMovie :exec
INSERT INTO movies (id, title, year, director)
VALUES ($1, $2, $3, $4)  
ON CONFLICT (id) DO NOTHING;

-- name: ListMovies :many
SELECT id, title, year, director
FROM movies
WHERE id BETWEEN sqlc.arg(from_id) AND sqlc.arg(to_id)
ORDER BY id;

-- name: GetLastMovie :one
SELECT id, title, year, director 
FROM movies 
ORDER BY id DESC
LIMIT 1;

-- name: ListMovieIDs :many
SELECT id FROM movies
ORDER BY id;

-- name: ListAllMovies :many
SELECT id, title, year, director
FROM movies
ORDER BY id;

-- name: GetMoviesByID :many
SELECT id, title, year, director
FROM movies
WHERE id = ANY(sqlc.arg(ids)::bigint[])
ORDER BY id;
