-- 0033_licensing: Add license key validation and activation for SaaS tenants.
-- Each company/tenant has one active license. The license controls access,
-- expiration, and usage limits.

-- 1. License keys table — managed by the vendor, activated by the tenant.
CREATE TABLE IF NOT EXISTS licenses (
    id            BIGSERIAL PRIMARY KEY,
    -- The license code the tenant enters (e.g., "ALBTIK-XXXX-XXXX-XXXX").
    license_key   TEXT NOT NULL UNIQUE
                  CONSTRAINT licenses_key_nonblank CHECK (btrim(license_key) <> ''),
    -- Hash of the license key for secure lookup without storing plaintext.
    key_hash      TEXT NOT NULL UNIQUE,
    -- Which company this license belongs to (one license per tenant).
    company_id    BIGINT REFERENCES companies(id) ON DELETE SET NULL,
    -- License tier: controls feature access levels.
    tier          TEXT NOT NULL DEFAULT 'standard'
                  CHECK (tier IN ('trial', 'standard', 'professional', 'enterprise')),
    -- When the license was activated.
    activated_at  TIMESTAMPTZ,
    -- When the license expires (NULL = perpetual).
    expires_at    TIMESTAMPTZ,
    -- Usage limits (0 = unlimited).
    max_users     INT NOT NULL DEFAULT 0,
    max_tasks     INT NOT NULL DEFAULT 0,
    -- Status.
    status        TEXT NOT NULL DEFAULT 'inactive'
                  CHECK (status IN ('inactive', 'active', 'expired', 'revoked')),
    -- Audit fields.
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- The tenant cannot activate an expired or revoked license.
    CONSTRAINT licenses_active_has_company CHECK (status <> 'active' OR company_id IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS idx_licenses_company ON licenses (company_id);
CREATE INDEX IF NOT EXISTS idx_licenses_status ON licenses (status);

-- 2. License audit log — records activation, renewal, and revocation events.
CREATE TABLE IF NOT EXISTS license_audit (
    id          BIGSERIAL PRIMARY KEY,
    license_id  BIGINT NOT NULL REFERENCES licenses(id) ON DELETE CASCADE,
    action      TEXT NOT NULL
                CHECK (action IN ('activated', 'renewed', 'revoked', 'expired', 'upgraded')),
    detail      TEXT,
    performed_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_license_audit_license ON license_audit (license_id);
