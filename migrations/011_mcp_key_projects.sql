-- MCP Key Projects Junction Table
-- Supports many-to-many relationship between MCP keys and projects

CREATE TABLE IF NOT EXISTS mcp_key_projects (
  mcp_key_id UUID NOT NULL REFERENCES mcp_keys(id) ON DELETE CASCADE,
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  created_at TIMESTAMP DEFAULT NOW(),
  PRIMARY KEY (mcp_key_id, project_id)
);

CREATE INDEX IF NOT EXISTS idx_mcp_key_projects_key_id ON mcp_key_projects(mcp_key_id);
CREATE INDEX IF NOT EXISTS idx_mcp_key_projects_project_id ON mcp_key_projects(project_id);

COMMENT ON TABLE mcp_key_projects IS 'Junction table for many-to-many relationship between MCP keys and projects';

