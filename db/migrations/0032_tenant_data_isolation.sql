-- 0032_tenant_data_isolation: Add company_id foreign keys to core tables
-- for tenant-scoped data isolation. Existing rows are assigned to the first
-- company (lowest id), or a new default company is created.

-- 1. Ensure at least one company exists for existing data.
INSERT INTO companies (name, nkey)
SELECT 'Default', 'default'
 WHERE NOT EXISTS (SELECT 1 FROM companies);

-- 2. Add company_id columns (nullable initially, then backfilled).

ALTER TABLE tasks ADD COLUMN IF NOT EXISTS company_id BIGINT
    REFERENCES companies(id) ON DELETE SET NULL;

ALTER TABLE findings ADD COLUMN IF NOT EXISTS company_id BIGINT
    REFERENCES companies(id) ON DELETE SET NULL;

ALTER TABLE assets ADD COLUMN IF NOT EXISTS company_id BIGINT
    REFERENCES companies(id) ON DELETE SET NULL;

-- traffic_evidence_snapshots is the main captured traffic evidence table.
ALTER TABLE traffic_evidence_snapshots ADD COLUMN IF NOT EXISTS company_id BIGINT
    REFERENCES companies(id) ON DELETE SET NULL;

-- 3. Backfill: assign existing rows to the first company.
DO $$
DECLARE
    default_id BIGINT;
BEGIN
    SELECT id INTO default_id FROM companies ORDER BY id LIMIT 1;
    IF default_id IS NOT NULL THEN
        UPDATE tasks                     SET company_id = default_id WHERE company_id IS NULL;
        UPDATE findings                  SET company_id = default_id WHERE company_id IS NULL;
        UPDATE assets                    SET company_id = default_id WHERE company_id IS NULL;
        UPDATE traffic_evidence_snapshots SET company_id = default_id WHERE company_id IS NULL;
    END IF;
END $$;

-- 4. Create indexes for tenant-scoped queries.
CREATE INDEX IF NOT EXISTS idx_tasks_company ON tasks (company_id);
CREATE INDEX IF NOT EXISTS idx_findings_company ON findings (company_id);
CREATE INDEX IF NOT EXISTS idx_assets_company ON assets (company_id);
CREATE INDEX IF NOT EXISTS idx_traffic_evidence_company ON traffic_evidence_snapshots (company_id);
