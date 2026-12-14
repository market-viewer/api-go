-- name: GetApiKeysByUser :many
SELECT * FROM api_keys
WHERE user_id = $1
ORDER BY provider;

-- name: GetApiKeyProvidersByUser :many
SELECT provider FROM api_keys
WHERE user_id = $1
ORDER BY provider;

-- name: GetApiKeyByUserAndProvider :one
SELECT * FROM api_keys
WHERE user_id = $1 AND provider = $2;

-- name: ExistsApiKeyByUserAndProvider :one
SELECT EXISTS (
    SELECT 1 FROM api_keys WHERE user_id = $1 AND provider = $2
);

-- name: UpdateApiKeyValue :execrows
UPDATE api_keys
SET value = $3
WHERE user_id = $1 AND provider = $2;

-- name: CreateApiKey :one
INSERT INTO api_keys (
    user_id, provider, value
) VALUES ($1, $2, $3)
RETURNING *;

-- name: DeleteApiKey :execrows
DELETE FROM api_keys
WHERE user_id = $1 AND provider = $2;
