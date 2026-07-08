 CREATE TABLE IF NOT EXISTS production_lines (
     id BIGSERIAL PRIMARY KEY,
     line_name VARCHAR(128) NOT NULL,
     line_code VARCHAR(32) UNIQUE NOT NULL,
     area VARCHAR(128) DEFAULT '',
     description TEXT DEFAULT '',
     status SMALLINT DEFAULT 1,
     created_at TIMESTAMPTZ DEFAULT NOW()
 );
 
 CREATE TABLE IF NOT EXISTS teams (
     id BIGSERIAL PRIMARY KEY,
     team_name VARCHAR(128) NOT NULL,
     team_code VARCHAR(32) UNIQUE NOT NULL,
     leader_id BIGINT REFERENCES users(id),
     shift_type VARCHAR(16) DEFAULT '',
     created_at TIMESTAMPTZ DEFAULT NOW()
 );
 
 CREATE TABLE IF NOT EXISTS line_team_bind (
     id BIGSERIAL PRIMARY KEY,
     line_id BIGINT REFERENCES production_lines(id),
     team_id BIGINT REFERENCES teams(id),
     effective_date DATE DEFAULT CURRENT_DATE,
     UNIQUE(line_id, team_id, effective_date)
 );
