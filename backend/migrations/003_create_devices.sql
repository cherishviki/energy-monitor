 CREATE TABLE IF NOT EXISTS energy_types (
     id BIGSERIAL PRIMARY KEY,
     type_code VARCHAR(16) UNIQUE NOT NULL,
     type_name VARCHAR(32) NOT NULL,
     unit VARCHAR(16) NOT NULL,
     price_per_unit NUMERIC(12,4) DEFAULT 0,
     carbon_factor NUMERIC(10,4) DEFAULT 0,
     description TEXT DEFAULT ''
 );
 
 INSERT INTO energy_types (type_code, type_name, unit) VALUES
     ('electricity', '电力', 'kWh'),
     ('water', '水', 't'),
     ('gas', '天然气', 'm³'),
     ('steam', '蒸汽', 't'),
     ('air', '压缩空气', 'm³')
 ON CONFLICT (type_code) DO NOTHING;
 
 CREATE TABLE IF NOT EXISTS devices (
     id BIGSERIAL PRIMARY KEY,
     device_name VARCHAR(128) NOT NULL,
     device_code VARCHAR(64) UNIQUE NOT NULL,
     energy_type_id BIGINT REFERENCES energy_types(id),
     line_id BIGINT REFERENCES production_lines(id),
     protocol_type VARCHAR(32) NOT NULL DEFAULT 'modbus',
     protocol_config JSONB DEFAULT '{}',
     location VARCHAR(256) DEFAULT '',
     status VARCHAR(16) DEFAULT 'online',
     collect_interval INT DEFAULT 60,
     last_reading_time TIMESTAMPTZ,
     created_at TIMESTAMPTZ DEFAULT NOW()
 );
