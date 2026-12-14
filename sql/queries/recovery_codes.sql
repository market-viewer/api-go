-- name: CreateRecoveryCode :exec
INSERT INTO recovery_codes (
    user_id, hashed_code
) VALUES ($1, $2);

-- name: GetUnusedRecoveryCodesByUser :many
SELECT * FROM recovery_codes
WHERE user_id = $1 AND is_used = false;

-- name: MarkRecoveryCodeUsed :execrows
UPDATE recovery_codes
SET is_used = true
WHERE id = $1 AND is_used = false;
