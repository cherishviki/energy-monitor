CREATE TABLE IF NOT EXISTS account_applications (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(64) UNIQUE NOT NULL,
    real_name VARCHAR(64) DEFAULT '',
    phone VARCHAR(20) DEFAULT '',
    email VARCHAR(128) DEFAULT '',
    status VARCHAR(16) DEFAULT 'pending',
    remark TEXT DEFAULT '',
    processed_by BIGINT REFERENCES users(id),
    processed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
