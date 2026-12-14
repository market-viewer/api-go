-- +goose Up

-- enums
CREATE TYPE oauth_provider   AS ENUM ('github');
CREATE TYPE api_key_provider AS ENUM ('coingecko', 'twelve_data', 'gemini');
CREATE TYPE screen_type      AS ENUM ('crypto', 'stock', 'clock', 'timer', 'ai_text');
CREATE TYPE asset_time_frame AS ENUM ('5min', '1h', '5h', '24h', '7day', '14day', '30day', '200day', '1year', '5year');
CREATE TYPE graph_type       AS ENUM ('candle', 'line');
CREATE TYPE clock_type       AS ENUM ('analog', 'digital');
CREATE TYPE time_format      AS ENUM ('12h', '24h');

CREATE TABLE users (
    id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username          TEXT    NOT NULL UNIQUE,
    password          TEXT    NOT NULL,
    oauth_provider    oauth_provider,
    oauth_provider_id TEXT,
    token_version     INTEGER NOT NULL DEFAULT 0,
    UNIQUE (oauth_provider, oauth_provider_id)
);


CREATE TABLE api_keys (
    id       BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id  BIGINT           NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    provider api_key_provider NOT NULL,
    value    TEXT             NOT NULL,
    UNIQUE (user_id, provider)
);

CREATE TABLE recovery_codes (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     BIGINT  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    hashed_code TEXT    NOT NULL,
    is_used     BOOLEAN NOT NULL DEFAULT false
);

CREATE INDEX recovery_codes_user_id_idx ON recovery_codes (user_id);

CREATE TABLE devices (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name        TEXT   NOT NULL,
    device_hash UUID   NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    UNIQUE (user_id, name)
);

-- general screen table, concrete screen type is linek to this one 1:1
CREATE TABLE screens (
    id        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    device_id BIGINT      NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    type      screen_type NOT NULL,
    position  INTEGER     NOT NULL
);

CREATE INDEX screens_device_id_idx ON screens (device_id);

CREATE TABLE stock_screens (
    screen_id              BIGINT PRIMARY KEY REFERENCES screens (id) ON DELETE CASCADE,
    -- settings
    symbol                 TEXT             NOT NULL DEFAULT 'AAPL',
    time_frame             asset_time_frame NOT NULL DEFAULT '24h',
    display_graph          BOOLEAN          NOT NULL DEFAULT true,
    graph_type             graph_type       NOT NULL DEFAULT 'line',
    simple_display         BOOLEAN          NOT NULL DEFAULT false,
    fetch_interval_minutes INTEGER          NOT NULL DEFAULT 10 CHECK (fetch_interval_minutes > 0),
    -- fetched price data
    name                   TEXT,
    currency               TEXT,
    price                  DOUBLE PRECISION,
    price_change           DOUBLE PRECISION,
    graph_data             DOUBLE PRECISION[],
    is_market_open         BOOLEAN,
    last_fetch_time        TIMESTAMPTZ
);

CREATE TABLE crypto_screens (
    screen_id              BIGINT PRIMARY KEY REFERENCES screens (id) ON DELETE CASCADE,
    -- settings
    asset_name             TEXT             NOT NULL DEFAULT 'bitcoin',
    currency               TEXT             NOT NULL DEFAULT 'USD',
    time_frame             asset_time_frame NOT NULL DEFAULT '24h',
    display_graph          BOOLEAN          NOT NULL DEFAULT true,
    graph_type             graph_type       NOT NULL DEFAULT 'line',
    simple_display         BOOLEAN          NOT NULL DEFAULT false,
    fetch_interval_minutes INTEGER          NOT NULL DEFAULT 10 CHECK (fetch_interval_minutes > 0),
    -- fetched price data
    price                  DOUBLE PRECISION,
    price_change           DOUBLE PRECISION,
    all_time_high          DOUBLE PRECISION,
    all_time_high_change   DOUBLE PRECISION,
    graph_data             DOUBLE PRECISION[],
    fetch_time_price       TIMESTAMPTZ,
    fetch_time_graph       TIMESTAMPTZ
);

CREATE TABLE clock_screens (
    screen_id   BIGINT PRIMARY KEY REFERENCES screens (id) ON DELETE CASCADE,
    timezone    TEXT        NOT NULL DEFAULT 'Europe/London',
    clock_type  clock_type  NOT NULL DEFAULT 'analog',
    time_format time_format NOT NULL DEFAULT '24h'
);

CREATE TABLE timer_screens (
    screen_id BIGINT PRIMARY KEY REFERENCES screens (id) ON DELETE CASCADE,
    name      TEXT NOT NULL DEFAULT 'Timer'
);

CREATE TABLE ai_text_screens (
    screen_id            BIGINT PRIMARY KEY REFERENCES screens (id) ON DELETE CASCADE,
    prompt               TEXT    NOT NULL DEFAULT 'Tell me today''s news about bitcoin',
    display_text         TEXT    NOT NULL DEFAULT '',
    fetch_interval_hours INTEGER NOT NULL DEFAULT 5 CHECK (fetch_interval_hours > 0),
    last_fetch_time      TIMESTAMPTZ
);

-- +goose Down
DROP TABLE ai_text_screens;
DROP TABLE timer_screens;
DROP TABLE clock_screens;
DROP TABLE crypto_screens;
DROP TABLE stock_screens;
DROP TABLE screens;
DROP TABLE devices;
DROP TABLE recovery_codes;
DROP TABLE api_keys;
DROP TABLE users;

DROP TYPE time_format;
DROP TYPE clock_type;
DROP TYPE graph_type;
DROP TYPE asset_time_frame;
DROP TYPE screen_type;
DROP TYPE api_key_provider;
DROP TYPE oauth_provider;
