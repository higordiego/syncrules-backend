-- Migration: Add drag-and-drop support for folders and rules
-- This migration adds parent_folder_id for folder hierarchy and display_order for ordering

-- Add parent_folder_id to folders table for hierarchical structure
ALTER TABLE folders
  ADD COLUMN parent_folder_id UUID REFERENCES folders(id) ON DELETE SET NULL,
  ADD COLUMN display_order INTEGER DEFAULT 0 NOT NULL;

-- Add display_order to rules table for ordering within folders
ALTER TABLE rules
  ADD COLUMN display_order INTEGER DEFAULT 0 NOT NULL;

-- Create indexes for better query performance
CREATE INDEX idx_folders_parent_folder_id ON folders(parent_folder_id);
CREATE INDEX idx_folders_display_order ON folders(display_order);
CREATE INDEX idx_rules_display_order ON rules(display_order);

-- Update existing records to have sequential display_order
-- Folders: order by created_at within same parent/account/project
UPDATE folders f1
SET display_order = (
  SELECT COUNT(*) 
  FROM folders f2 
  WHERE (
    (f1.account_id IS NOT NULL AND f2.account_id = f1.account_id AND f2.parent_folder_id IS NULL AND f1.parent_folder_id IS NULL) OR
    (f1.project_id IS NOT NULL AND f2.project_id = f1.project_id AND f2.parent_folder_id IS NULL AND f1.parent_folder_id IS NULL) OR
    (f1.parent_folder_id IS NOT NULL AND f2.parent_folder_id = f1.parent_folder_id)
  )
  AND f2.created_at <= f1.created_at
  AND f2.id != f1.id
);

-- Rules: order by created_at within same folder
UPDATE rules r1
SET display_order = (
  SELECT COUNT(*) 
  FROM rules r2 
  WHERE r2.folder_id = r1.folder_id
  AND r2.created_at <= r1.created_at
  AND r2.id != r1.id
);

