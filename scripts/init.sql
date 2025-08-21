-- Database initialization script for Identity Service
-- This script runs when the PostgreSQL container starts for the first time

-- Create initial roles for the RBAC system
INSERT INTO roles (id, name, description, created_at, updated_at) VALUES
    (gen_random_uuid(), 'admin', 'Administrator with full system access', NOW(), NOW()),
    (gen_random_uuid(), 'user', 'Standard user with basic access', NOW(), NOW()),
    (gen_random_uuid(), 'moderator', 'Moderator with elevated permissions', NOW(), NOW())
ON CONFLICT (name) DO NOTHING;

-- Create indexes for better performance (if not already created by GORM)
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_phone ON users(phone);
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at);

-- Create indexes for user roles
CREATE INDEX IF NOT EXISTS idx_user_roles_user_id ON user_roles(user_id);
CREATE INDEX IF NOT EXISTS idx_user_roles_role_id ON user_roles(role_id);

-- Grant necessary permissions (adjust as needed)
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO postgres;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO postgres; 