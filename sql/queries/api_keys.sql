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

-- name: SaveApiKey :exec
INSERT INTO api_keys (user_id, provider, value)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, provider) DO UPDATE SET value = EXCLUDED.value;

-- name: DeleteApiKey :execrows
DELETE FROM api_keys
WHERE user_id = $1 AND provider = $2;
