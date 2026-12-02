-- name: UserPassAndEmailUpdate :one
UPDATE users
SET id = $1, email = $2, hashed_password = $3
RETURNING id, created_at, updated_at, email, is_chirpy_red;

