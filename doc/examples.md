# SQL Usage Examples for webManager

## Creating a User
```sql
INSERT INTO users (name, email, password) VALUES ('Alice', 'alice@example.com', 'hashedpassword');
```

## Creating a Role
```sql
INSERT INTO roles (code, name, description) VALUES ('admin', 'Administrator', 'Full access to all resources');
```

## Assigning a Role to a User
```sql
INSERT INTO user_roles (user_id, role_id) VALUES (1, 1);
```

## Creating a Permission
```sql
INSERT INTO permissions (resource, action, scope, description) VALUES ('project', 'edit', 'any', 'Edit any project');
```

## Assigning a Permission to a Role
```sql
INSERT INTO role_permissions (role_id, permission_id, allow) VALUES (1, 1, 1);
```

## Per-user Permission Override
```sql
INSERT INTO user_permissions (user_id, permission_id, allow, scope_ref) VALUES (1, 1, 0, '42');
```

## Resource Ownership
```sql
INSERT INTO resource_ownership (resource, ref, owner_user_id) VALUES ('project', '42', 1);
```
