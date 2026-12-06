package db

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// License represents a row in the licenses table.
type License struct {
	ID          int64      `json:"id"`
	LicenseKey  string     `json:"license_key,omitempty"` // Only shown on activation.
	CompanyID   *int64     `json:"company_id,omitempty"`
	Tier        string     `json:"tier"`
	ActivatedAt *time.Time `json:"activated_at,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	MaxUsers    int        `json:"max_users"`
	MaxTasks    int        `json:"max_tasks"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// LicenseInfo is the public view of a license for the tenant dashboard.
type LicenseInfo struct {
	Tier      string `json:"tier"`
	Status    string `json:"status"`
	ExpiresAt string `json:"expires_at,omitempty"`
	MaxUsers  int    `json:"max_users"`
	MaxTasks  int    `json:"max_tasks"`
	DaysLeft  int    `json:"days_left"`
}

// hashLicenseKey returns a SHA-256 hex hash of the normalized license key.
func hashLicenseKey(key string) string {
	h := sha256.Sum256([]byte(strings.ToUpper(strings.TrimSpace(key))))
	return hex.EncodeToString(h[:])
}

// GenerateLicenseKey creates a new random license key in the format
// ALBTIK-XXXX-XXXX-XXXX using crypto/rand.
func GenerateLicenseKey() (string, error) {
	parts := make([]string, 4)
	for i := range parts {
		b := make([]byte, 2)
		if _, err := rand.Read(b); err != nil {
			return "", fmt.Errorf("generate license key: %w", err)
		}
		parts[i] = strings.ToUpper(hex.EncodeToString(b))
	}
	return fmt.Sprintf("ALBTIK-%s-%s-%s-%s", parts[0], parts[1], parts[2], parts[3]), nil
}

// CreateLicense inserts a new inactive license (vendor-side).
func (d *DB) CreateLicense(tier string, maxUsers, maxTasks int, expiresAt *time.Time) (*License, error) {
	key, err := GenerateLicenseKey()
	if err != nil {
		return nil, err
	}
	keyHash := hashLicenseKey(key)

	l := &License{}
	var exp sql.NullTime
	if expiresAt != nil {
		exp = sql.NullTime{Time: *expiresAt, Valid: true}
	}
	err = d.QueryRow(`
INSERT INTO licenses (license_key, key_hash, tier, max_users, max_tasks, expires_at, status)
VALUES ($1, $2, $3, $4, $5, $6, 'inactive')
RETURNING id, license_key, tier, max_users, max_tasks, status, expires_at, created_at, updated_at`,
		key, keyHash, tier, maxUsers, maxTasks, exp).Scan(
		&l.ID, &l.LicenseKey, &l.Tier, &l.MaxUsers, &l.MaxTasks,
		&l.Status, &l.ExpiresAt, &l.CreatedAt, &l.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return l, nil
}

// ActivateLicense validates and activates a license for a company.
func (d *DB) ActivateLicense(key string, companyID int64, activatedBy int64) (*License, error) {
	keyHash := hashLicenseKey(key)

	tx, err := d.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Find the license.
	var l License
	var exp sql.NullTime
	err = tx.QueryRow(`
SELECT id, tier, max_users, max_tasks, status, expires_at, company_id
  FROM licenses WHERE key_hash = $1 FOR UPDATE`, keyHash).Scan(
		&l.ID, &l.Tier, &l.MaxUsers, &l.MaxTasks, &l.Status, &exp, &l.CompanyID,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("invalid license key")
	}
	if err != nil {
		return nil, err
	}
	if exp.Valid {
		l.ExpiresAt = &exp.Time
	}

	// Validate license state.
	switch l.Status {
	case "active":
		if l.CompanyID != nil && *l.CompanyID == companyID {
			// Already activated for this company — return the existing license.
			l.LicenseKey = "" // Don't re-expose the key.
			return &l, tx.Commit()
		}
		return nil, fmt.Errorf("license key is already in use")
	case "expired":
		return nil, fmt.Errorf("license has expired")
	case "revoked":
		return nil, fmt.Errorf("license has been revoked")
	}

	// Check expiration.
	if l.ExpiresAt != nil && l.ExpiresAt.Before(time.Now()) {
		// Auto-expire and reject.
		_, _ = tx.Exec(`UPDATE licenses SET status = 'expired', updated_at = now() WHERE id = $1`, l.ID)
		return nil, fmt.Errorf("license has expired")
	}

	// Activate.
	now := time.Now()
	if _, err := tx.Exec(`
UPDATE licenses SET company_id = $1, status = 'active', activated_at = $2, updated_at = now()
WHERE id = $3`, companyID, now, l.ID); err != nil {
		return nil, err
	}

	// Log the activation.
	if _, err := tx.Exec(`
INSERT INTO license_audit (license_id, action, detail, performed_by)
VALUES ($1, 'activated', $2, $3)`, l.ID, fmt.Sprintf("Activated for company %d", companyID), activatedBy); err != nil {
		return nil, err
	}

	l.Status = "active"
	l.CompanyID = &companyID
	l.ActivatedAt = &now
	l.LicenseKey = "" // Don't re-expose the key.

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &l, nil
}

// GetLicenseForCompany returns the active license for a company, or nil.
func (d *DB) GetLicenseForCompany(companyID int64) (*License, error) {
	l := &License{}
	err := d.QueryRow(`
SELECT id, tier, max_users, max_tasks, status, activated_at, expires_at, created_at, updated_at
  FROM licenses WHERE company_id = $1 AND status = 'active'`, companyID).Scan(
		&l.ID, &l.Tier, &l.MaxUsers, &l.MaxTasks, &l.Status,
		&l.ActivatedAt, &l.ExpiresAt, &l.CreatedAt, &l.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return l, nil
}

// RevokeLicense revokes a license. Admin only.
func (d *DB) RevokeLicense(licenseID int64, performedBy int64) error {
	tx, err := d.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`UPDATE licenses SET status = 'revoked', company_id = NULL, updated_at = now() WHERE id = $1`, licenseID); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO license_audit (license_id, action, detail, performed_by) VALUES ($1, 'revoked', 'License revoked', $2)`, licenseID, performedBy); err != nil {
		return err
	}
	return tx.Commit()
}

// ListLicenses returns all licenses. Admin only.
func (d *DB) ListLicenses() ([]License, error) {
	rows, err := d.Query(`
SELECT id, tier, max_users, max_tasks, status, company_id, activated_at, expires_at, created_at, updated_at
  FROM licenses ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var licenses []License
	for rows.Next() {
		var l License
		var companyID sql.NullInt64
		if err := rows.Scan(&l.ID, &l.Tier, &l.MaxUsers, &l.MaxTasks, &l.Status,
			&companyID, &l.ActivatedAt, &l.ExpiresAt, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		if companyID.Valid {
			l.CompanyID = &companyID.Int64
		}
		licenses = append(licenses, l)
	}
	return licenses, rows.Err()
}

// CheckLicenseExpiry auto-expires licenses past their expiration date.
func (d *DB) CheckLicenseExpiry() (int64, error) {
	res, err := d.Exec(`
UPDATE licenses SET status = 'expired', updated_at = now()
WHERE status = 'active' AND expires_at IS NOT NULL AND expires_at <= now()`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// GetLicenseInfo returns a simplified license view for the tenant dashboard.
func (d *DB) GetLicenseInfo(companyID int64) (*LicenseInfo, error) {
	l, err := d.GetLicenseForCompany(companyID)
	if err != nil {
		return nil, err
	}
	if l == nil {
		return nil, nil
	}
	info := &LicenseInfo{
		Tier:     l.Tier,
		Status:   l.Status,
		MaxUsers: l.MaxUsers,
		MaxTasks: l.MaxTasks,
	}
	if l.ExpiresAt != nil {
		info.ExpiresAt = l.ExpiresAt.Format(time.RFC3339)
		info.DaysLeft = int(time.Until(*l.ExpiresAt).Hours() / 24)
		if info.DaysLeft < 0 {
			info.DaysLeft = 0
		}
	}
	return info, nil
}
