# Example: Creating a User

-- Insert a new user
INSERT INTO users (name, email, password) VALUES ('Alice', 'alice@example.com', 'hashedpassword');

# Example: Creating a Role

-- Insert a new role
INSERT INTO roles (code, name, description) VALUES ('admin', 'Administrator', 'Full access to all resources');

# Example: Assigning a Role to a User

-- Assign the 'admin' role to Alice
INSERT INTO user_roles (user_id, role_id) VALUES (1, 1);

# Example: Creating a Permission

-- Insert a new permission
INSERT INTO permissions (resource, action, scope, description) VALUES ('project', 'edit', 'any', 'Edit any project');

# Example: Assigning a Permission to a Role

-- Allow 'admin' role to edit any project
INSERT INTO role_permissions (role_id, permission_id, allow) VALUES (1, 1, 1);

# Example: Per-user Permission Override

-- Deny Alice permission to edit a specific project (project_id=42)
INSERT INTO user_permissions (user_id, permission_id, allow, scope_ref) VALUES (1, 1, 0, '42');

# Example: Resource Ownership

-- Assign Alice as owner of project 42
INSERT INTO resource_ownership (resource, ref, owner_user_id) VALUES ('project', '42', 1);
