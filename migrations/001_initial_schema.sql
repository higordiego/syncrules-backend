-- Initial database schema for Sync Rules backend

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Users Table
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

-- Documents Table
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

-- MCP Keys Table
CREATE TABLE mcp_keys (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name VARCHAR(255) NOT NULL,
  key_encrypted TEXT NOT NULL,
  key_hash VARCHAR(255) NOT NULL,
  description TEXT,
  last_used TIMESTAMP,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_mcp_keys_user_id ON mcp_keys(user_id);
CREATE INDEX idx_mcp_keys_created_at ON mcp_keys(created_at DESC);

-- Activities Table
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

-- IDE Connections Table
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

-- MCP Settings Table
CREATE TABLE mcp_settings (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  configured BOOLEAN DEFAULT FALSE,
  last_sync TIMESTAMP,
  server_url VARCHAR(255) DEFAULT 'https://mcp.syncrules.io',
  updated_at TIMESTAMP DEFAULT NOW()
);

-- Usage Stats Table
CREATE TABLE usage_stats (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  files_used INTEGER DEFAULT 0,
  requests_used INTEGER DEFAULT 0,
  storage_used BIGINT DEFAULT 0,
  period_start TIMESTAMP DEFAULT NOW(),
  period_end TIMESTAMP DEFAULT (NOW() + INTERVAL '1 month'),
  updated_at TIMESTAMP DEFAULT NOW()
);

-- Plan Limits Table (reference data)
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

