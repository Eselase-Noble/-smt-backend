CREATE TABLE server_services (
    server_id    UUID NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
    name         VARCHAR(255) NOT NULL,
    load_state   VARCHAR(50)  NOT NULL DEFAULT '',
    active_state VARCHAR(50)  NOT NULL DEFAULT '',
    sub_state    VARCHAR(50)  NOT NULL DEFAULT '',
    description  TEXT         NOT NULL DEFAULT '',
    pid          INTEGER      NOT NULL DEFAULT 0,
    cpu_percent  DOUBLE PRECISION NOT NULL DEFAULT 0,
    memory_bytes BIGINT       NOT NULL DEFAULT 0,
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    PRIMARY KEY (server_id, name)
);

CREATE INDEX idx_server_services_server_id ON server_services(server_id);
