CREATE EXTENSION IF NOT EXISTS timescaledb;

CREATE TABLE metrics (
    time            TIMESTAMPTZ NOT NULL,
    server_id       UUID NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
    cpu_usage       DOUBLE PRECISION NOT NULL DEFAULT 0,
    memory_used     BIGINT NOT NULL DEFAULT 0,
    memory_total    BIGINT NOT NULL DEFAULT 0,
    disk_used       BIGINT NOT NULL DEFAULT 0,
    disk_total      BIGINT NOT NULL DEFAULT 0,
    net_rx_bytes    BIGINT NOT NULL DEFAULT 0,
    net_tx_bytes    BIGINT NOT NULL DEFAULT 0,
    load_1m         DOUBLE PRECISION NOT NULL DEFAULT 0,
    load_5m         DOUBLE PRECISION NOT NULL DEFAULT 0,
    load_15m        DOUBLE PRECISION NOT NULL DEFAULT 0,
    uptime_seconds  BIGINT NOT NULL DEFAULT 0
);

SELECT create_hypertable('metrics', 'time');

CREATE INDEX ON metrics (server_id, time DESC);

CREATE TABLE processes (
    time            TIMESTAMPTZ NOT NULL,
    server_id       UUID NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
    pid             INTEGER NOT NULL,
    name            VARCHAR(255) NOT NULL DEFAULT '',
    cpu_percent     DOUBLE PRECISION NOT NULL DEFAULT 0,
    memory_percent  DOUBLE PRECISION NOT NULL DEFAULT 0,
    status          VARCHAR(50) NOT NULL DEFAULT 'unknown'
);

SELECT create_hypertable('processes', 'time');

CREATE INDEX ON processes (server_id, time DESC);
