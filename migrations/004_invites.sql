-- Invites Table
-- This migration creates the invites table for inviting users to organizations and groups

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
  -- Ensure invite is for either account or group, but not both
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

