-- Group Accounts Table (Many-to-Many relationship)
-- This migration creates the group_accounts table to allow groups to be linked to multiple accounts

-- First, we need to update the groups table to remove account_id constraint
-- and create a new many-to-many relationship table

-- Create group_accounts junction table
CREATE TABLE IF NOT EXISTS group_accounts (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  group_id UUID NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
  account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  created_at TIMESTAMP DEFAULT NOW(),
  UNIQUE(group_id, account_id)
);

CREATE INDEX idx_group_accounts_group_id ON group_accounts(group_id);
CREATE INDEX idx_group_accounts_account_id ON group_accounts(account_id);

-- Migrate existing data: if groups table has account_id, migrate it
DO $$
BEGIN
  -- Check if account_id column exists in groups table
  IF EXISTS (
    SELECT 1 FROM information_schema.columns 
    WHERE table_name = 'groups' AND column_name = 'account_id'
  ) THEN
    -- Migrate existing account_id relationships to group_accounts
    INSERT INTO group_accounts (group_id, account_id, created_at)
    SELECT id, account_id, created_at
    FROM groups
    WHERE account_id IS NOT NULL
    ON CONFLICT (group_id, account_id) DO NOTHING;
    
    -- Note: We keep account_id column for backward compatibility
    -- It can be removed in a future migration if needed
  END IF;
END $$;

