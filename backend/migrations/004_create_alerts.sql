 CREATE TABLE IF NOT EXISTS alert_rules (
     id BIGSERIAL PRIMARY KEY,
     rule_name VARCHAR(128) NOT NULL,
     device_id BIGINT REFERENCES devices(id),
     energy_type_id BIGINT REFERENCES energy_types(id),
     alert_type VARCHAR(32) NOT NULL,
     condition JSONB NOT NULL DEFAULT '{}',
     severity VARCHAR(16) DEFAULT 'warning',
     enabled BOOLEAN DEFAULT true,
     notify_channels JSONB DEFAULT '[]',
     cooldown_minutes INT DEFAULT 30,
     created_at TIMESTAMPTZ DEFAULT NOW()
 );
 
 CREATE TABLE IF NOT EXISTS alerts (
     id BIGSERIAL PRIMARY KEY,
     rule_id BIGINT REFERENCES alert_rules(id),
     device_id BIGINT REFERENCES devices(id),
     alert_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
     actual_value NUMERIC(16,4) DEFAULT 0,
     threshold_value NUMERIC(16,4) DEFAULT 0,
     message TEXT DEFAULT '',
     status VARCHAR(16) DEFAULT 'unconfirmed',
    confirmed_by BIGINT REFERENCES users(id),
    confirmed_at TIMESTAMPTZ,
    resolved_by BIGINT REFERENCES users(id),
    resolved_at TIMESTAMPTZ,
    resolution_note TEXT DEFAULT ''
 );
