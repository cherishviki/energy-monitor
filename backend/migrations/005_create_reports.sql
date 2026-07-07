 CREATE TABLE IF NOT EXISTS kpi_targets (
     id BIGSERIAL PRIMARY KEY,
     line_id BIGINT REFERENCES production_lines(id),
     team_id BIGINT REFERENCES teams(id),
     energy_type_id BIGINT REFERENCES energy_types(id),
     target_period DATE NOT NULL,
     target_value NUMERIC(16,4) NOT NULL,
     actual_value NUMERIC(16,4),
     unit VARCHAR(16) DEFAULT '',
     created_by BIGINT REFERENCES users(id),
     created_at TIMESTAMPTZ DEFAULT NOW()
 );
 
 CREATE TABLE IF NOT EXISTS reports (
     id BIGSERIAL PRIMARY KEY,
     report_name VARCHAR(256) NOT NULL,
     report_type VARCHAR(32) NOT NULL,
     period_start DATE NOT NULL,
     period_end DATE NOT NULL,
     parameters JSONB DEFAULT '{}',
     file_path VARCHAR(512) DEFAULT '',
     file_format VARCHAR(16) DEFAULT 'pdf',
     status VARCHAR(16) DEFAULT 'pending',
     error_message TEXT DEFAULT '',
     generated_by BIGINT REFERENCES users(id),
     created_at TIMESTAMPTZ DEFAULT NOW()
 );
 
 CREATE TABLE IF NOT EXISTS manual_data_entries (
     id BIGSERIAL PRIMARY KEY,
     device_id BIGINT REFERENCES devices(id),
     energy_type_id BIGINT REFERENCES energy_types(id),
     reading_time TIMESTAMPTZ NOT NULL,
     value NUMERIC(16,4) NOT NULL,
     entered_by BIGINT REFERENCES users(id),
     remark TEXT DEFAULT '',
     created_at TIMESTAMPTZ DEFAULT NOW()
 );
