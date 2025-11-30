-- name: CreateUser :one
INSERT INTO users (id, email, hashed_password)
VALUES(
    gen_random_uuid(),
    $1,
    $2
)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1;

-- name: UpdateUser :one
UPDATE users
SET email = $1, hashed_password = $2
WHERE id = $3
RETURNING *;

-- name: UpgradeToChirpyRed :one
UPDATE users
SET is_chirpy_red = true 
WHERE id = $1
RETURNING *;