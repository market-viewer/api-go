-- name: CountScreensByDevice :one
SELECT COUNT(*) FROM screens
WHERE device_id = $1;

-- name: GetScreensForDevice :many
SELECT * FROM screens
WHERE device_id = $1
ORDER BY position;

-- name: GetScreenByDeviceAndPosition :one
SELECT * FROM screens
WHERE device_id = $1 AND position = $2;

-- name: GetScreenByIdAndDeviceId :one
SELECT * FROM screens
WHERE id = $1 AND device_id = $2;

-- name: CreateScreen :one
INSERT INTO screens (
    device_id, type, position
) VALUES ($1, $2, $3)
RETURNING *;

-- name: DeleteScreen :one
DELETE FROM screens
WHERE id = $1
RETURNING *;

-- name: ReindexScreensAfterDelete :exec
UPDATE screens
SET position = position - 1
WHERE device_id = $1 AND position > $2;

-- name: DeleteScreensByIds :execrows
DELETE FROM screens
WHERE device_id = sqlc.arg(device_id)
  AND id = ANY(sqlc.arg(ids)::BIGINT[]);

-- name: CompactScreenPositions :exec
UPDATE screens s
SET position = ordered.new_position
FROM (
    SELECT d.id, (ROW_NUMBER() OVER (ORDER BY d.position) - 1)::INTEGER AS new_position
    FROM screens d
    WHERE d.device_id = sqlc.arg(device_id)
) AS ordered
WHERE s.id = ordered.id;

-- name: ReorderScreens :execrows
UPDATE screens s
SET position = (new_order.ord - 1)::INTEGER
FROM UNNEST(sqlc.arg(ids)::BIGINT[]) WITH ORDINALITY AS new_order(id, ord)
WHERE s.id = new_order.id
  AND s.device_id = sqlc.arg(device_id);


-- name: CreateStockScreen :one
INSERT INTO stock_screens (screen_id) VALUES ($1)
RETURNING *;

-- name: GetStockScreen :one
SELECT * FROM stock_screens
WHERE screen_id = $1;

-- name: GetStockScreensForDevice :many
SELECT st.* FROM stock_screens st
JOIN screens s ON s.id = st.screen_id
WHERE s.device_id = $1;

-- name: UpdateStockScreen :one
UPDATE stock_screens
-- need the COALESCE to be able to change only some parts of the screen on the update
SET symbol                 = COALESCE(sqlc.narg(symbol), symbol),
    time_frame             = COALESCE(sqlc.narg(time_frame), time_frame),
    display_graph          = COALESCE(sqlc.narg(display_graph), display_graph),
    graph_type             = COALESCE(sqlc.narg(graph_type), graph_type),
    simple_display         = COALESCE(sqlc.narg(simple_display), simple_display),
    fetch_interval_minutes = COALESCE(sqlc.narg(fetch_interval_minutes), fetch_interval_minutes),
    name = NULL, currency = NULL, price = NULL, price_change = NULL,
    graph_data = NULL, is_market_open = NULL, last_fetch_time = NULL
WHERE screen_id = sqlc.arg(screen_id)
RETURNING *;

-- name: UpdateStockScreenData :one
UPDATE stock_screens
SET name            = $2,
    currency        = $3,
    price           = $4,
    price_change    = $5,
    graph_data      = $6,
    is_market_open  = $7,
    last_fetch_time = now()
WHERE screen_id = $1
RETURNING *;


-- name: CreateCryptoScreen :one
INSERT INTO crypto_screens (screen_id) VALUES ($1)
RETURNING *;

-- name: GetCryptoScreen :one
SELECT * FROM crypto_screens
WHERE screen_id = $1;

-- name: GetCryptoScreensForDevice :many
SELECT cr.* FROM crypto_screens cr
JOIN screens s ON s.id = cr.screen_id
WHERE s.device_id = $1;

-- reset the price data on screen update 
-- name: UpdateCryptoScreen :one
UPDATE crypto_screens
SET asset_name             = COALESCE(sqlc.narg(asset_name), asset_name),
    currency               = COALESCE(sqlc.narg(currency), currency),
    time_frame             = COALESCE(sqlc.narg(time_frame), time_frame),
    display_graph          = COALESCE(sqlc.narg(display_graph), display_graph),
    graph_type             = COALESCE(sqlc.narg(graph_type), graph_type),
    simple_display         = COALESCE(sqlc.narg(simple_display), simple_display),
    fetch_interval_minutes = COALESCE(sqlc.narg(fetch_interval_minutes), fetch_interval_minutes),
    price = NULL, price_change = NULL, all_time_high = NULL, all_time_high_change = NULL,
    graph_data = NULL, fetch_time_price = NULL, fetch_time_graph = NULL
WHERE screen_id = sqlc.arg(screen_id)
RETURNING *;

-- name: UpdateCryptoScreenPrice :one
UPDATE crypto_screens
SET price                = $2,
    price_change         = $3,
    all_time_high        = $4,
    all_time_high_change = $5,
    fetch_time_price     = now()
WHERE screen_id = $1
RETURNING *;

-- name: UpdateCryptoScreenGraph :one
UPDATE crypto_screens
SET graph_data       = $2,
    fetch_time_graph = now()
WHERE screen_id = $1
RETURNING *;

-- name: CreateClockScreen :one
INSERT INTO clock_screens (screen_id) VALUES ($1)
RETURNING *;

-- name: GetClockScreen :one
SELECT * FROM clock_screens
WHERE screen_id = $1;

-- name: GetClockScreensForDevice :many
SELECT cl.* FROM clock_screens cl
JOIN screens s ON s.id = cl.screen_id
WHERE s.device_id = $1;

-- name: UpdateClockScreen :one
UPDATE clock_screens
SET timezone    = COALESCE(sqlc.narg(timezone), timezone),
    clock_type  = COALESCE(sqlc.narg(clock_type), clock_type),
    time_format = COALESCE(sqlc.narg(time_format), time_format)
WHERE screen_id = sqlc.arg(screen_id)
RETURNING *;

-- name: CreateTimerScreen :one
INSERT INTO timer_screens (screen_id) VALUES ($1)
RETURNING *;

-- name: GetTimerScreen :one
SELECT * FROM timer_screens
WHERE screen_id = $1;

-- name: GetTimerScreensForDevice :many
SELECT t.* FROM timer_screens t
JOIN screens s ON s.id = t.screen_id
WHERE s.device_id = $1;

-- name: UpdateTimerScreen :one
UPDATE timer_screens
SET name = COALESCE(sqlc.narg(name), name)
WHERE screen_id = sqlc.arg(screen_id)
RETURNING *;


-- name: CreateAITextScreen :one
INSERT INTO ai_text_screens (screen_id) VALUES ($1)
RETURNING *;

-- name: GetAITextScreen :one
SELECT * FROM ai_text_screens
WHERE screen_id = $1;

-- name: GetAITextScreensForDevice :many
SELECT ai.* FROM ai_text_screens ai
JOIN screens s ON s.id = ai.screen_id
WHERE s.device_id = $1;

-- name: UpdateAITextScreen :one
UPDATE ai_text_screens
SET prompt               = COALESCE(sqlc.narg(prompt), prompt),
    fetch_interval_hours = COALESCE(sqlc.narg(fetch_interval_hours), fetch_interval_hours),
    last_fetch_time      = NULL
WHERE screen_id = sqlc.arg(screen_id)
RETURNING *;

-- name: UpdateAITextScreenData :one
UPDATE ai_text_screens
SET display_text    = $2,
    last_fetch_time = now()
WHERE screen_id = $1
RETURNING *;
