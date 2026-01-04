-- Relax ownership constraints to allow Folder/Rule to belong to both Account and Project
-- This is necessary because we want to populate account_id for efficient querying

-- 1. FOLDERS
-- Drop the restrictive constraint
ALTER TABLE folders DROP CONSTRAINT IF EXISTS folder_ownership;

-- Backfill account_id for existing project-level folders
UPDATE folders
SET account_id = projects.account_id
FROM projects
WHERE folders.project_id = projects.id
AND folders.account_id IS NULL;

-- Ensure account_id is always present (simplifies queries)
ALTER TABLE folders ADD CONSTRAINT folder_account_required CHECK (account_id IS NOT NULL);


-- 2. RULES
-- Drop the restrictive constraint
ALTER TABLE rules DROP CONSTRAINT IF EXISTS rule_ownership;

-- Backfill account_id for existing project-level rules
UPDATE rules
SET account_id = projects.account_id
FROM projects
WHERE rules.project_id = projects.id
AND rules.account_id IS NULL;

-- Ensure account_id is always present
ALTER TABLE rules ADD CONSTRAINT rule_account_required CHECK (account_id IS NOT NULL);
