CREATE TABLE alert_rules (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    server_id        UUID REFERENCES servers(id) ON DELETE CASCADE,
    metric           VARCHAR(100) NOT NULL,
    operator         VARCHAR(10) NOT NULL,
    threshold        DOUBLE PRECISION NOT NULL,
    duration_seconds INTEGER NOT NULL DEFAULT 60,
    severity         VARCHAR(50) NOT NULL DEFAULT 'warning',
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    created_by       UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE alerts (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    rule_id      UUID REFERENCES alert_rules(id) ON DELETE SET NULL,
    server_id    UUID NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
    severity     VARCHAR(50) NOT NULL,
    message      TEXT NOT NULL DEFAULT '',
    is_resolved  BOOLEAN NOT NULL DEFAULT FALSE,
    triggered_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at  TIMESTAMPTZ
);

CREATE INDEX idx_alerts_server_id ON alerts(server_id);
CREATE INDEX idx_alerts_is_resolved ON alerts(is_resolved);
CREATE INDEX idx_alerts_triggered_at ON alerts(triggered_at DESC);
