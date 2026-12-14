-- name: CreateUser :one
INSERT INTO users (
    username, password, oauth_provider, oauth_provider_id
) VALUES (
    $1, $2, $3, $4
)
RETURNING *;

-- name: GetUserById :one
SELECT * FROM users 
WHERE id = $1;

-- name: GetUserByUsername :one
SELECT * FROM users
WHERE username = $1;

-- name: GetUserByOAuth :one
SELECT * FROM users
WHERE oauth_provider = $1 AND oauth_provider_id = $2;

-- name: ExistsUserByUsername :one
SELECT EXISTS (
    SELECT 1 FROM users WHERE username = $1
);

-- name: UpdateUsername :exec
UPDATE users
SET username = $2
WHERE id = $1;

-- name: UpdatePassword :exec
UPDATE users
SET password = $2
WHERE id = $1;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;

-- name: GetUserTokenVersion :one
SELECT token_version FROM users
WHERE id = $1;

-- name: IncrementTokenVersion :one
UPDATE users
SET token_version = token_version + 1
WHERE id = $1
RETURNING token_version;

-- name: IncrementTokenVersionIfMatches :one
UPDATE users
SET token_version = token_version + 1
WHERE id = $1 AND token_version = $2
RETURNING token_version;