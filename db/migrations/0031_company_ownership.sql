-- 0031_company_ownership: Add ownership and membership to companies,
-- preparing for tenant-scoped multi-tenancy.

-- 1. Add owner_user_id to companies. Existing companies get no owner (NULL)
--    which means "unowned" — accessible only by admins.
ALTER TABLE companies ADD COLUMN IF NOT EXISTS owner_user_id BIGINT
    REFERENCES users(id) ON DELETE SET NULL;

-- 2. Company memberships — many users per company with a role.
CREATE TABLE IF NOT EXISTS company_members (
    id         BIGSERIAL PRIMARY KEY,
    company_id BIGINT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role       TEXT NOT NULL DEFAULT 'member'
               CHECK (role IN ('owner', 'admin', 'member', 'viewer')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_company_member UNIQUE (company_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_company_members_user ON company_members (user_id);
CREATE INDEX IF NOT EXISTS idx_company_members_company ON company_members (company_id);

-- 3. Seed: make the break-glass admin the owner of all existing companies.
INSERT INTO company_members (company_id, user_id, role)
SELECT c.id, u.id, 'owner'
  FROM companies c
 CROSS JOIN users u
 WHERE u.is_break_glass
   AND NOT EXISTS (SELECT 1 FROM company_members cm WHERE cm.company_id = c.id AND cm.user_id = u.id);

-- 4. Set owner_user_id for existing companies.
UPDATE companies c
   SET owner_user_id = u.id
  FROM users u
 WHERE u.is_break_glass
   AND c.owner_user_id IS NULL;
