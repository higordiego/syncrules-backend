-- Accounts and Projects Schema
-- This migration creates the foundation for the Context Governance Platform

-- Accounts Table (Organizations/Enterprises)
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

-- Account Members Table (Many-to-Many relationship between Users and Accounts)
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

-- Projects Table
CREATE TABLE projects (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  name VARCHAR(255) NOT NULL,
  slug VARCHAR(255) NOT NULL,
  description TEXT,
  inheritance_mode VARCHAR(50) DEFAULT 'full' CHECK (inheritance_mode IN ('full', 'partial', 'none')),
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

-- Project Permissions Table
CREATE TABLE project_permissions (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  target_type VARCHAR(50) NOT NULL CHECK (target_type IN ('user', 'group')),
  target_id UUID NOT NULL, -- User ID or Group ID
  permission_type VARCHAR(50) NOT NULL CHECK (permission_type IN ('read', 'write', 'admin', 'none')),
  granted_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  granted_at TIMESTAMP DEFAULT NOW(),
  UNIQUE(project_id, target_type, target_id)
);

CREATE INDEX idx_project_permissions_project_id ON project_permissions(project_id);
CREATE INDEX idx_project_permissions_target ON project_permissions(target_type, target_id);

-- Folders Table (Account-level and Project-level folders)
CREATE TABLE folders (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  account_id UUID REFERENCES accounts(id) ON DELETE CASCADE,
  project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
  name VARCHAR(255) NOT NULL,
  path VARCHAR(500) NOT NULL,
  sync_status VARCHAR(50) DEFAULT 'local' CHECK (sync_status IN ('synced', 'detached', 'local')),
  folder_status VARCHAR(50) DEFAULT 'editable' CHECK (folder_status IN ('read-only', 'editable')),
  inherited_from UUID REFERENCES accounts(id) ON DELETE SET NULL,
  source_of_truth VARCHAR(50) DEFAULT 'project' CHECK (source_of_truth IN ('account', 'project')),
  inherit_permissions BOOLEAN DEFAULT FALSE,
  created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  -- Ensure folder belongs to either account or project, but not both
  CONSTRAINT folder_ownership CHECK (
    (account_id IS NOT NULL AND project_id IS NULL) OR
    (account_id IS NULL AND project_id IS NOT NULL)
  )
);

CREATE INDEX idx_folders_account_id ON folders(account_id);
CREATE INDEX idx_folders_project_id ON folders(project_id);
CREATE INDEX idx_folders_path ON folders(path);

-- Folder Permissions Table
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

-- Rules Table (Markdown files used as AI context)
CREATE TABLE rules (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  account_id UUID REFERENCES accounts(id) ON DELETE CASCADE,
  project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
  folder_id UUID REFERENCES folders(id) ON DELETE CASCADE,
  name VARCHAR(255) NOT NULL,
  path VARCHAR(500) NOT NULL,
  content TEXT NOT NULL,
  size BIGINT DEFAULT 0,
  created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  deleted_at TIMESTAMP,
  -- Ensure rule belongs to account or project
  CONSTRAINT rule_ownership CHECK (
    (account_id IS NOT NULL AND project_id IS NULL) OR
    (account_id IS NULL AND project_id IS NOT NULL)
  )
);

CREATE INDEX idx_rules_account_id ON rules(account_id);
CREATE INDEX idx_rules_project_id ON rules(project_id);
CREATE INDEX idx_rules_folder_id ON rules(folder_id);
CREATE INDEX idx_rules_path ON rules(path);
CREATE INDEX idx_rules_deleted_at ON rules(deleted_at);

-- Groups Table (User groups within an account)
CREATE TABLE groups (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  name VARCHAR(255) NOT NULL,
  description TEXT,
  created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  UNIQUE(account_id, name)
);

CREATE INDEX idx_groups_account_id ON groups(account_id);
CREATE INDEX idx_groups_name ON groups(name);

-- Group Members Table (Many-to-Many relationship between Users and Groups)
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

-- Update MCP Keys to support account and project scoping
ALTER TABLE mcp_keys
  ADD COLUMN account_id UUID REFERENCES accounts(id) ON DELETE CASCADE,
  ADD COLUMN project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
  ADD COLUMN scope VARCHAR(50) DEFAULT 'all_projects' CHECK (scope IN ('all_projects', 'account', 'project'));

CREATE INDEX idx_mcp_keys_account_id ON mcp_keys(account_id);
CREATE INDEX idx_mcp_keys_project_id ON mcp_keys(project_id);
CREATE INDEX idx_mcp_keys_scope ON mcp_keys(scope);

-- Update Audit Logs to include account_id and project_id
ALTER TABLE audit_logs
  ADD COLUMN account_id UUID REFERENCES accounts(id) ON DELETE SET NULL,
  ADD COLUMN project_id UUID REFERENCES projects(id) ON DELETE SET NULL;

CREATE INDEX idx_audit_logs_account_id ON audit_logs(account_id);
CREATE INDEX idx_audit_logs_project_id ON audit_logs(project_id);

