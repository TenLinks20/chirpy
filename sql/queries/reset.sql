-- name: Reset :exec
TRUNCATE TABLE chirps, users RESTART IDENTITY CASCADE;