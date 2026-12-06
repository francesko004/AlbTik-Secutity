-- 0030_multi_user_auth: Update seed user for rebrand, add role column,
-- and prepare the users table to replace the single-operator auth.
--
-- The seed row from 0029 wrote 'ARTEX' as username; update it to match the
-- rebranded product and copy the password hash from settings so login can
-- move off the settings table onto the users table.

-- 1. Update the break-glass seed user for rebrand
UPDATE users
   SET username     = 'ALBTIK',
       display_name = 'ALBTIK'
 WHERE lower(username) = 'artex'
   AND is_break_glass;

-- 2. Add role column — default to 'admin' for the existing user,
--    'operator' for new users.
ALTER TABLE users ADD COLUMN IF NOT EXISTS role TEXT NOT NULL DEFAULT 'operator'
    CONSTRAINT users_role_valid CHECK (role IN ('admin', 'operator', 'viewer', 'auditor'));

-- The break-glass account is always an admin.
UPDATE users SET role = 'admin' WHERE is_break_glass;

-- 3. Copy the current password hash from settings into the break-glass user
--    so login can switch from reading auth.password_hash to users.password_hash.
--    We cannot do this in pure SQL because the hash lives in the settings
--    key-value table; the application code handles the migration at startup
--    (see server/auth.go:migratePasswordHashToUsers).
--
--    After the migration succeeds, the setting auth.password_hash is kept as a
--    fallback until login has been reading from users for one release cycle.
