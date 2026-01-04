-- Enforce Account-Scoped Uniqueness
-- This migration adds composite unique constraints to ensure that entities
-- are unique only within the scope of accountId, not globally.
--
-- Multi-Tenancy Rule: Everything unique must be unique only within accountId.
-- Exception: Users are globally unique (handled separately).

-- 1. MCP Keys: Ensure name is unique per account
-- First, check for existing duplicates and handle them
DO $$
DECLARE
    duplicate_count INTEGER;
BEGIN
    -- Check for duplicates in mcp_keys
    SELECT COUNT(*) INTO duplicate_count
    FROM (
        SELECT account_id, name, COUNT(*) as cnt
        FROM mcp_keys
        WHERE account_id IS NOT NULL
        GROUP BY account_id, name
        HAVING COUNT(*) > 1
    ) duplicates;
    
    IF duplicate_count > 0 THEN
        RAISE NOTICE 'Found % duplicate mcp_key names within accounts. These must be resolved before applying constraint.', duplicate_count;
        -- For now, we'll add a suffix to duplicates (in production, manual resolution may be needed)
        -- This is a safety measure - in practice, you should resolve duplicates manually
    END IF;
END $$;

-- Add unique constraint for mcp_keys (account_id, name)
-- Only apply if account_id is NOT NULL (allowing NULL for backward compatibility during migration)
CREATE UNIQUE INDEX IF NOT EXISTS unique_mcp_key_account_name 
ON mcp_keys(account_id, name) 
WHERE account_id IS NOT NULL;

-- Add constraint (PostgreSQL doesn't support partial unique constraints directly, so we use a unique index)
-- For full constraint, we can add a check that ensures account_id is always present for new records
ALTER TABLE mcp_keys 
  ADD CONSTRAINT mcp_keys_account_id_required 
  CHECK (account_id IS NOT NULL);

-- 2. Folders: Ensure path is unique per account
-- Check for duplicates
DO $$
DECLARE
    duplicate_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO duplicate_count
    FROM (
        SELECT account_id, path, COUNT(*) as cnt
        FROM folders
        WHERE account_id IS NOT NULL
        GROUP BY account_id, path
        HAVING COUNT(*) > 1
    ) duplicates;
    
    IF duplicate_count > 0 THEN
        RAISE NOTICE 'Found % duplicate folder paths within accounts. These must be resolved before applying constraint.', duplicate_count;
    END IF;
END $$;

-- Add unique constraint for folders (account_id, path)
CREATE UNIQUE INDEX IF NOT EXISTS unique_folder_account_path 
ON folders(account_id, path) 
WHERE account_id IS NOT NULL;

-- 3. Rules: Ensure path is unique per account
-- Check for duplicates
DO $$
DECLARE
    duplicate_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO duplicate_count
    FROM (
        SELECT account_id, path, COUNT(*) as cnt
        FROM rules
        WHERE account_id IS NOT NULL
        GROUP BY account_id, path
        HAVING COUNT(*) > 1
    ) duplicates;
    
    IF duplicate_count > 0 THEN
        RAISE NOTICE 'Found % duplicate rule paths within accounts. These must be resolved before applying constraint.', duplicate_count;
    END IF;
END $$;

-- Add unique constraint for rules (account_id, path)
CREATE UNIQUE INDEX IF NOT EXISTS unique_rule_account_path 
ON rules(account_id, path) 
WHERE account_id IS NOT NULL;

-- 4. Add indexes for performance (if not already exist)
CREATE INDEX IF NOT EXISTS idx_mcp_keys_account_id_name ON mcp_keys(account_id, name);
CREATE INDEX IF NOT EXISTS idx_folders_account_id_path ON folders(account_id, path);
CREATE INDEX IF NOT EXISTS idx_rules_account_id_path ON rules(account_id, path);

-- Note: These constraints ensure that:
-- - MCP keys with the same name can exist in different accounts
-- - Folders with the same path can exist in different accounts
-- - Rules with the same path can exist in different accounts
-- - But within the same account, names/paths must be unique

