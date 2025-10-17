-- Migration: Initial database schema for webManager
--
-- This migration sets up core tables for user, role, and permission management, including support for
-- per-user and per-role permissions, resource ownership, and audit fields. Foreign key constraints
-- and indexes are used to ensure data integrity and efficient lookups.
--
-- Tables:
--   - users: Stores user accounts with unique email and password hash.
--   - roles: Defines roles for grouping permissions.
--   - permissions: Describes allowed actions on resources, with optional scoping.
--   - role_permissions: Maps roles to permissions, with allow/deny flag.
--   - user_roles: Assigns roles to users.
--   - user_permissions: Per-user permission overrides, optionally scoped to a reference.
--   - resource_ownership: Tracks ownership of resources by users.
--
-- Indexes:
--   - idx_users_name: Index for fast user name lookup.
--
-- Foreign keys are set to CASCADE on delete for referential integrity;

PRAGMA foreign_keys = ON;

CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL,
    created_at DATETIME DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
    updated_at DATETIME DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);

CREATE INDEX idx_users_name ON users(name);

CREATE TABLE roles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT,
    created_at DATETIME DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
    updated_at DATETIME DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);

CREATE TABLE permissions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    resource TEXT NOT NULL,
    action TEXT NOT NULL,
    scope TEXT NOT NULL DEFAULT 'any',
    description TEXT,
    created_at DATETIME DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
    updated_at DATETIME DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
    UNIQUE(resource, action, scope)
);

CREATE TABLE role_permissions (
  role_id INTEGER NOT NULL,
  permission_id INTEGER NOT NULL,
  allow BOOLEAN NOT NULL DEFAULT 1, -- allow=1, deny=0
  PRIMARY KEY (role_id, permission_id),
  FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
  FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE
);

CREATE TABLE user_roles (
  user_id INTEGER NOT NULL,
  role_id INTEGER NOT NULL,
  PRIMARY KEY (user_id, role_id),
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE
);

-- Per-user overrides (add or deny a specific permission), optionally scoped to a concrete ref
CREATE TABLE user_permissions (
  user_id INTEGER NOT NULL,
  permission_id INTEGER NOT NULL,
  allow BOOLEAN NOT NULL,                 -- allow=1, deny=0
  scope_ref TEXT,                         -- e.g. project_id "42" when scope='ref'
  PRIMARY KEY (user_id, permission_id, scope_ref),
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE
);

CREATE TABLE resource_ownership (
  resource TEXT NOT NULL,
  ref TEXT NOT NULL,          -- foreign key value (string to support uuids/ints)
  owner_user_id INTEGER NOT NULL,
  PRIMARY KEY (resource, ref),
  FOREIGN KEY (owner_user_id) REFERENCES users(id) ON DELETE CASCADE
);