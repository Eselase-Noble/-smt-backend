CREATE TABLE servers (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name        VARCHAR(255) NOT NULL,
    hostname    VARCHAR(255) NOT NULL DEFAULT '',
    ip_address  VARCHAR(45) NOT NULL DEFAULT '',
    agent_token VARCHAR(255) UNIQUE NOT NULL,
    status      VARCHAR(50) NOT NULL DEFAULT 'unknown',
    os          VARCHAR(100) NOT NULL DEFAULT '',
    arch        VARCHAR(50) NOT NULL DEFAULT '',
    tags        TEXT[] NOT NULL DEFAULT '{}',
    last_seen   TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_servers_agent_token ON servers(agent_token);
CREATE INDEX idx_servers_status ON servers(status);
