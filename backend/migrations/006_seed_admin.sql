 -- 默认管理员账号
 -- 用户名: admin
 -- 密码: admin123
 -- 注意：生产环境务必修改密码！
 
 INSERT INTO users (username, password_hash, role_id, real_name, status)
 VALUES ('admin', '$2a$10$KwvL7fqAQP1cPN/DWK3WyeVQ2dPYyZxQDRRJS7Jw5rYaZcv7Kgsde', 1, '系统管理员', 1)
 ON CONFLICT (username) DO NOTHING;
