-- Audit Logs Table for comprehensive audit trail
CREATE TABLE audit_logs (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID REFERENCES users(id) ON DELETE SET NULL,
  action VARCHAR(100) NOT NULL, -- e.g., "user.create", "document.update", "mcp_key.delete"
  resource_type VARCHAR(50) NOT NULL, -- e.g., "user", "document", "mcp_key"
  resource_id UUID, -- ID of the affected resource
  method VARCHAR(10) NOT NULL, -- HTTP method: GET, POST, PUT, DELETE
  endpoint VARCHAR(255) NOT NULL, -- API endpoint
  ip_address INET,
  user_agent TEXT,
  request_body JSONB, -- Request payload (sanitized)
  response_status INTEGER, -- HTTP status code
  response_body JSONB, -- Response payload (sanitized, only for errors)
  metadata JSONB, -- Additional context (changes, before/after, etc.)
  error_message TEXT, -- Error message if operation failed
  duration_ms INTEGER, -- Request duration in milliseconds
  created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes for performance
CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_action ON audit_logs(action);
CREATE INDEX idx_audit_logs_resource_type ON audit_logs(resource_type);
CREATE INDEX idx_audit_logs_resource_id ON audit_logs(resource_id);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at DESC);
CREATE INDEX idx_audit_logs_endpoint ON audit_logs(endpoint);

-- Composite index for common queries
CREATE INDEX idx_audit_logs_user_action ON audit_logs(user_id, action, created_at DESC);
CREATE INDEX idx_audit_logs_resource ON audit_logs(resource_type, resource_id, created_at DESC);

-- Partitioning by month for better performance (optional, for high volume)
-- CREATE TABLE audit_logs_2024_12 PARTITION OF audit_logs
--   FOR VALUES FROM ('2024-12-01') TO ('2025-01-01');

