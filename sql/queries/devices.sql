-- name: CreateDevice :one
INSERT INTO devices (
    user_id, name
) VALUES ($1, $2)
RETURNING *;

-- name: GetDeviceByHash :one
SELECT * FROM devices
WHERE device_hash = $1;

-- name: GetDeviceByIdAndUser :one
SELECT * FROM devices
WHERE id = $1 AND user_id = $2;

-- name: GetDevicesWithScreenCountByUser :many
SELECT d.id, d.name, d.device_hash, COUNT(s.id) AS screen_count
FROM devices d
LEFT JOIN screens s ON s.device_id = d.id
WHERE d.user_id = $1
GROUP BY d.id
ORDER BY d.id;

-- name: ExistsDeviceByUserAndName :one
SELECT EXISTS (
    SELECT 1 FROM devices WHERE user_id = $1 AND name = $2
);

-- name: UpdateDeviceName :one
UPDATE devices
SET name = $3
WHERE id = $1 AND user_id = $2
RETURNING *;

-- name: DeleteDevice :execrows
DELETE FROM devices
WHERE id = $1 AND user_id = $2;
