DELETE FROM user_roles WHERE user_id = '00000000000000000000000001' OR role_id = 'super_admin';
DELETE FROM user_departments WHERE user_id = '00000000000000000000000001';
DELETE FROM users WHERE id = '00000000000000000000000001';
DELETE FROM role_permissions WHERE role_id = 'super_admin';
DELETE FROM roles WHERE id = 'super_admin';
