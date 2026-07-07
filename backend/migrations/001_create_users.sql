 CREATE TABLE IF NOT EXISTS users (
     id BIGSERIAL PRIMARY KEY,
     username VARCHAR(64) UNIQUE NOT NULL,
     password_hash VARCHAR(256) NOT NULL,
     role_id BIGINT NOT NULL DEFAULT 3,
     real_name VARCHAR(64) DEFAULT '',
     phone VARCHAR(20) DEFAULT '',
     email VARCHAR(128) DEFAULT '',
     status SMALLINT DEFAULT 1,
     created_at TIMESTAMPTZ DEFAULT NOW(),
     updated_at TIMESTAMPTZ DEFAULT NOW()
 );
 
 CREATE TABLE IF NOT EXISTS roles (
     id BIGSERIAL PRIMARY KEY,
     role_name VARCHAR(32) UNIQUE NOT NULL,
     description VARCHAR(256) DEFAULT '',
     permissions JSONB DEFAULT '{}'
 );
 
 INSERT INTO roles (id, role_name, description) VALUES
     (1, 'admin', '系统管理员'),
     (2, 'manager', '运营管理员'),
     (3, 'operator', '操作员'),
     (4, 'viewer', '只读用户')
 ON CONFLICT (id) DO NOTHING;
