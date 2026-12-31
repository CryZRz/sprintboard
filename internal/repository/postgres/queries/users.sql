-- name: CreateUser :one
INSERT INTO Users (
    email, 
    password_hash, 
    name
) VALUES (
    $1,
    $2,
    $3
)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM Users WHERE id = $1 LIMIT 1;

-- name: GetUserByEmail :one
SELECT * FROM Users WHERE email = $1 LIMIT 1;