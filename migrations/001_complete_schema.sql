-- Complete Database Schema for Sync Rules Backend
-- This is a consolidated migration that includes all schema changes
-- Created by consolidating migrations 001-012

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ============================================================================
-- USERS
-- ============================================================================
CREATE TABLE users (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  email VARCHAR(255) UNIQUE NOT NULL,
  name VARCHAR(255) NOT NULL,
  picture TEXT,
  plan VARCHAR(50) DEFAULT 'freemium' CHECK (plan IN ('freemium', 'pro', 'enterprise')),
  google_id VARCHAR(255) UNIQUE,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  deleted_at TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_google_id ON users(google_id);
CREATE INDEX idx_users_deleted_at ON users(deleted_at);

-- ============================================================================
-- ACCOUNTS (Organizations/Enterprises)
-- ============================================================================
CREATE TABLE accounts (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  name VARCHAR(255) NOT NULL,
  slug VARCHAR(255) UNIQUE NOT NULL,
  created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  plan VARCHAR(50) DEFAULT 'freemium' CHECK (plan IN ('freemium', 'pro', 'enterprise')),
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  deleted_at TIMESTAMP
);

CREATE INDEX idx_accounts_slug ON accounts(slug);
CREATE INDEX idx_accounts_created_by ON accounts(created_by);
CREATE INDEX idx_accounts_deleted_at ON accounts(deleted_at);

-- ============================================================================
-- ACCOUNT MEMBERS
-- ============================================================================
CREATE TABLE account_members (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role VARCHAR(50) DEFAULT 'member' CHECK (role IN ('owner', 'admin', 'member')),
  created_at TIMESTAMP DEFAULT NOW(),
  UNIQUE(account_id, user_id)
);

CREATE INDEX idx_account_members_account_id ON account_members(account_id);
CREATE INDEX idx_account_members_user_id ON account_members(user_id);
CREATE INDEX idx_account_members_role ON account_members(role);

-- ============================================================================
-- PROJECTS
-- ============================================================================
CREATE TABLE projects (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  name VARCHAR(255) NOT NULL,
  slug VARCHAR(255) NOT NULL,
  description TEXT,
  inherit_permissions BOOLEAN DEFAULT FALSE,
  created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  deleted_at TIMESTAMP,
  UNIQUE(account_id, slug)
);

CREATE INDEX idx_projects_account_id ON projects(account_id);
CREATE INDEX idx_projects_slug ON projects(slug);
CREATE INDEX idx_projects_created_by ON projects(created_by);
CREATE INDEX idx_projects_deleted_at ON projects(deleted_at);

-- ============================================================================
-- PROJECT PERMISSIONS
-- ============================================================================
CREATE TABLE project_permissions (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  target_type VARCHAR(50) NOT NULL CHECK (target_type IN ('user', 'group')),
  target_id UUID NOT NULL,
  permission_type VARCHAR(50) NOT NULL CHECK (permission_type IN ('read', 'write', 'admin', 'none')),
  granted_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  granted_at TIMESTAMP DEFAULT NOW(),
  UNIQUE(project_id, target_type, target_id)
);

CREATE INDEX idx_project_permissions_project_id ON project_permissions(project_id);
CREATE INDEX idx_project_permissions_target ON project_permissions(target_type, target_id);

-- ============================================================================
-- FOLDERS
-- ============================================================================
CREATE TABLE folders (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
  parent_folder_id UUID REFERENCES folders(id) ON DELETE SET NULL,
  name VARCHAR(255) NOT NULL,
  path VARCHAR(500) NOT NULL,
  sync_status VARCHAR(50) DEFAULT 'local' CHECK (sync_status IN ('synced', 'detached', 'local')),
  folder_status VARCHAR(50) DEFAULT 'editable' CHECK (folder_status IN ('read-only', 'editable')),
  inherited_from UUID REFERENCES accounts(id) ON DELETE SET NULL,
  source_of_truth VARCHAR(50) DEFAULT 'project' CHECK (source_of_truth IN ('account', 'project')),
  inherit_permissions BOOLEAN DEFAULT FALSE,
  display_order INTEGER DEFAULT 0 NOT NULL,
  created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  CONSTRAINT folder_account_required CHECK (account_id IS NOT NULL)
);

CREATE INDEX idx_folders_account_id ON folders(account_id);
CREATE INDEX idx_folders_project_id ON folders(project_id);
CREATE INDEX idx_folders_parent_folder_id ON folders(parent_folder_id);
CREATE INDEX idx_folders_path ON folders(path);
CREATE INDEX idx_folders_display_order ON folders(display_order);
CREATE UNIQUE INDEX unique_folder_account_path ON folders(account_id, path) WHERE account_id IS NOT NULL;
CREATE INDEX idx_folders_account_id_path ON folders(account_id, path);

-- ============================================================================
-- FOLDER PERMISSIONS
-- ============================================================================
CREATE TABLE folder_permissions (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  folder_id UUID NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
  target_type VARCHAR(50) NOT NULL CHECK (target_type IN ('user', 'group')),
  target_id UUID NOT NULL,
  permission_type VARCHAR(50) NOT NULL CHECK (permission_type IN ('read', 'write', 'admin', 'none')),
  granted_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  granted_at TIMESTAMP DEFAULT NOW(),
  UNIQUE(folder_id, target_type, target_id)
);

CREATE INDEX idx_folder_permissions_folder_id ON folder_permissions(folder_id);
CREATE INDEX idx_folder_permissions_target ON folder_permissions(target_type, target_id);

-- ============================================================================
-- FOLDER PROJECT SHARES
-- ============================================================================
CREATE TABLE folder_project_shares (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  folder_id UUID NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  shared_by UUID NOT NULL REFERENCES users(id),
  shared_at TIMESTAMP NOT NULL DEFAULT NOW(),
  CONSTRAINT unique_folder_project_share UNIQUE(folder_id, project_id)
);

CREATE INDEX idx_folder_project_shares_folder ON folder_project_shares(folder_id);
CREATE INDEX idx_folder_project_shares_project ON folder_project_shares(project_id);
CREATE INDEX idx_folder_project_shares_shared_by ON folder_project_shares(shared_by);

COMMENT ON TABLE folder_project_shares IS 'Junction table tracking which projects have access to account-level folders';
COMMENT ON COLUMN folder_project_shares.folder_id IS 'Reference to the account-level folder being shared';
COMMENT ON COLUMN folder_project_shares.project_id IS 'Reference to the project that has access to the folder';
COMMENT ON COLUMN folder_project_shares.shared_by IS 'User who granted the sharing permission';
COMMENT ON COLUMN folder_project_shares.shared_at IS 'Timestamp when the folder was shared with the project';

-- ============================================================================
-- RULES
-- ============================================================================
CREATE TABLE rules (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
  folder_id UUID REFERENCES folders(id) ON DELETE CASCADE,
  name VARCHAR(255) NOT NULL,
  path VARCHAR(500) NOT NULL,
  content TEXT NOT NULL,
  size BIGINT DEFAULT 0,
  display_order INTEGER DEFAULT 0 NOT NULL,
  created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  deleted_at TIMESTAMP,
  CONSTRAINT rule_account_required CHECK (account_id IS NOT NULL)
);

CREATE INDEX idx_rules_account_id ON rules(account_id);
CREATE INDEX idx_rules_project_id ON rules(project_id);
CREATE INDEX idx_rules_folder_id ON rules(folder_id);
CREATE INDEX idx_rules_path ON rules(path);
CREATE INDEX idx_rules_display_order ON rules(display_order);
CREATE INDEX idx_rules_deleted_at ON rules(deleted_at);
CREATE UNIQUE INDEX unique_rule_account_path ON rules(account_id, path) WHERE account_id IS NOT NULL;
CREATE INDEX idx_rules_account_id_path ON rules(account_id, path);

-- ============================================================================
-- GROUPS
-- ============================================================================
CREATE TABLE groups (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  name VARCHAR(255) NOT NULL,
  description TEXT,
  created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_groups_account_id ON groups(account_id);
CREATE INDEX idx_groups_name ON groups(name);

-- ============================================================================
-- GROUP MEMBERS
-- ============================================================================
CREATE TABLE group_members (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  group_id UUID NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  added_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  added_at TIMESTAMP DEFAULT NOW(),
  UNIQUE(group_id, user_id)
);

CREATE INDEX idx_group_members_group_id ON group_members(group_id);
CREATE INDEX idx_group_members_user_id ON group_members(user_id);

-- ============================================================================
-- GROUP ACCOUNTS (Many-to-Many)
-- ============================================================================
CREATE TABLE group_accounts (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  group_id UUID NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
  account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  created_at TIMESTAMP DEFAULT NOW(),
  UNIQUE(group_id, account_id)
);

CREATE INDEX idx_group_accounts_group_id ON group_accounts(group_id);
CREATE INDEX idx_group_accounts_account_id ON group_accounts(account_id);

-- ============================================================================
-- INVITES
-- ============================================================================
CREATE TABLE invites (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  email VARCHAR(255) NOT NULL,
  account_id UUID REFERENCES accounts(id) ON DELETE CASCADE,
  group_id UUID REFERENCES groups(id) ON DELETE CASCADE,
  role VARCHAR(50) DEFAULT 'member' CHECK (role IN ('owner', 'admin', 'member')),
  invited_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'expired', 'cancelled')),
  expires_at TIMESTAMP NOT NULL,
  accepted_at TIMESTAMP,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  CONSTRAINT invite_target CHECK (
    (account_id IS NOT NULL AND group_id IS NULL) OR
    (account_id IS NULL AND group_id IS NOT NULL)
  )
);

CREATE INDEX idx_invites_email ON invites(email);
CREATE INDEX idx_invites_account_id ON invites(account_id);
CREATE INDEX idx_invites_group_id ON invites(group_id);
CREATE INDEX idx_invites_status ON invites(status);
CREATE INDEX idx_invites_expires_at ON invites(expires_at);
CREATE INDEX idx_invites_email_status ON invites(email, status);

-- ============================================================================
-- MCP KEYS
-- ============================================================================
CREATE TABLE mcp_keys (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  name VARCHAR(255) NOT NULL,
  key_encrypted TEXT NOT NULL,
  key_hash VARCHAR(255) NOT NULL,
  description TEXT,
  scope VARCHAR(50) DEFAULT 'all_projects' CHECK (scope IN ('all_projects', 'account', 'project')),
  last_used TIMESTAMP,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  CONSTRAINT mcp_keys_account_id_required CHECK (account_id IS NOT NULL)
);

CREATE INDEX idx_mcp_keys_user_id ON mcp_keys(user_id);
CREATE INDEX idx_mcp_keys_account_id ON mcp_keys(account_id);
CREATE INDEX idx_mcp_keys_created_at ON mcp_keys(created_at DESC);
CREATE INDEX idx_mcp_keys_scope ON mcp_keys(scope);
CREATE UNIQUE INDEX unique_mcp_key_account_name ON mcp_keys(account_id, name) WHERE account_id IS NOT NULL;
CREATE INDEX idx_mcp_keys_account_id_name ON mcp_keys(account_id, name);

-- ============================================================================
-- MCP KEY PROJECTS (Many-to-Many)
-- ============================================================================
CREATE TABLE mcp_key_projects (
  mcp_key_id UUID NOT NULL REFERENCES mcp_keys(id) ON DELETE CASCADE,
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  created_at TIMESTAMP DEFAULT NOW(),
  PRIMARY KEY (mcp_key_id, project_id)
);

CREATE INDEX idx_mcp_key_projects_key_id ON mcp_key_projects(mcp_key_id);
CREATE INDEX idx_mcp_key_projects_project_id ON mcp_key_projects(project_id);

COMMENT ON TABLE mcp_key_projects IS 'Junction table for many-to-many relationship between MCP keys and projects';

-- ============================================================================
-- ACTIVITIES
-- ============================================================================
CREATE TABLE activities (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  type VARCHAR(50) NOT NULL CHECK (type IN ('upload', 'folder', 'key', 'edit', 'delete', 'sync', 'request')),
  description TEXT NOT NULL,
  metadata JSONB,
  timestamp TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_activities_user_id ON activities(user_id);
CREATE INDEX idx_activities_timestamp ON activities(timestamp DESC);
CREATE INDEX idx_activities_type ON activities(type);

-- ============================================================================
-- IDE CONNECTIONS
-- ============================================================================
CREATE TABLE ide_connections (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  ide_id VARCHAR(50) NOT NULL CHECK (ide_id IN ('vscode', 'cursor', 'github-copilot', 'jetbrains')),
  name VARCHAR(255) NOT NULL,
  icon VARCHAR(50),
  connected BOOLEAN DEFAULT FALSE,
  last_sync TIMESTAMP,
  api_key TEXT,
  webhook_url TEXT,
  auto_sync BOOLEAN DEFAULT TRUE,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  UNIQUE(user_id, ide_id)
);

CREATE INDEX idx_ide_connections_user_id ON ide_connections(user_id);
CREATE INDEX idx_ide_connections_ide_id ON ide_connections(ide_id);

-- ============================================================================
-- MCP SETTINGS
-- ============================================================================
CREATE TABLE mcp_settings (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  configured BOOLEAN DEFAULT FALSE,
  last_sync TIMESTAMP,
  server_url VARCHAR(255) DEFAULT 'https://mcp.syncrules.io',
  updated_at TIMESTAMP DEFAULT NOW()
);

-- ============================================================================
-- USAGE STATS
-- ============================================================================
CREATE TABLE usage_stats (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  files_used INTEGER DEFAULT 0,
  requests_used INTEGER DEFAULT 0,
  storage_used BIGINT DEFAULT 0,
  period_start TIMESTAMP DEFAULT NOW(),
  period_end TIMESTAMP DEFAULT (NOW() + INTERVAL '1 month'),
  updated_at TIMESTAMP DEFAULT NOW()
);

-- ============================================================================
-- PLAN LIMITS (Reference Data)
-- ============================================================================
CREATE TABLE plan_limits (
  plan VARCHAR(50) PRIMARY KEY,
  files_limit INTEGER,
  requests_limit INTEGER,
  storage_limit BIGINT,
  features JSONB
);

INSERT INTO plan_limits VALUES
  ('freemium', 10, 100, 52428800, '{"markdown_viewer": true}'::jsonb),
  ('pro', -1, -1, 10737418240, '{"markdown_viewer": true, "markdown_editor": true, "versioning": true, "sharing": true, "api_access": true}'::jsonb),
  ('enterprise', -1, -1, -1, '{"markdown_viewer": true, "markdown_editor": true, "versioning": true, "sharing": true, "api_access": true, "sso": true, "audit_logs": true, "white_label": true}'::jsonb);

-- ============================================================================
-- DOCUMENTS
-- ============================================================================
CREATE TABLE documents (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name VARCHAR(255) NOT NULL,
  type VARCHAR(10) NOT NULL CHECK (type IN ('file', 'folder')),
  content TEXT,
  parent_id UUID REFERENCES documents(id) ON DELETE CASCADE,
  size BIGINT DEFAULT 0,
  mime_type VARCHAR(100),
  storage_key TEXT,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  CONSTRAINT no_circular_reference CHECK (id != parent_id)
);

CREATE INDEX idx_documents_user_id ON documents(user_id);
CREATE INDEX idx_documents_parent_id ON documents(parent_id);
CREATE INDEX idx_documents_type ON documents(type);
CREATE INDEX idx_documents_name ON documents(name);

