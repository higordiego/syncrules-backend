-- Migration: Add folder_project_shares table for per-project folder sharing
-- This table tracks which projects have access to account-level folders

CREATE TABLE IF NOT EXISTS folder_project_shares (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    folder_id UUID NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    shared_by UUID NOT NULL REFERENCES users(id),
    shared_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT unique_folder_project_share UNIQUE(folder_id, project_id)
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_folder_project_shares_folder ON folder_project_shares(folder_id);
CREATE INDEX IF NOT EXISTS idx_folder_project_shares_project ON folder_project_shares(project_id);
CREATE INDEX IF NOT EXISTS idx_folder_project_shares_shared_by ON folder_project_shares(shared_by);

-- Comments for documentation
COMMENT ON TABLE folder_project_shares IS 'Junction table tracking which projects have access to account-level folders';
COMMENT ON COLUMN folder_project_shares.folder_id IS 'Reference to the account-level folder being shared';
COMMENT ON COLUMN folder_project_shares.project_id IS 'Reference to the project that has access to the folder';
COMMENT ON COLUMN folder_project_shares.shared_by IS 'User who granted the sharing permission';
COMMENT ON COLUMN folder_project_shares.shared_at IS 'Timestamp when the folder was shared with the project';
