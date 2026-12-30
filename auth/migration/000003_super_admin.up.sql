-- super_admin bypasses every permission check (casbin matcher) and is the only role allowed into /admin.
INSERT INTO roles (id, name, description) VALUES
    ('super_admin', 'super_admin', 'Toàn quyền + truy cập trang quản trị RBAC')
ON CONFLICT DO NOTHING;

-- Default password VT@!2026 (bcrypt); must be changed on first login.
INSERT INTO users (id, email, username, full_name, password, status, must_change_pass) VALUES
    ('00000000000000000000000001', NULL, 'admin', 'Super Administrator',
     '$2a$10$rBt.qGSl5zGsMxfTsWr7ou/pBaoNvrL.soakxVyu0IT6gQw4RqbO2', 'active', TRUE)
ON CONFLICT DO NOTHING;

INSERT INTO user_roles (user_id, role_id) VALUES
    ('00000000000000000000000001', 'super_admin')
ON CONFLICT DO NOTHING;
