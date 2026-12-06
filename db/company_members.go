package db

import "database/sql"

// CompanyMember is a row in company_members.
type CompanyMember struct {
	ID        int64  `json:"id"`
	CompanyID int64  `json:"company_id"`
	UserID    int64  `json:"user_id"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}

// CompanyWithMembers extends Company with owner and member list.
type CompanyWithMembers struct {
	Company
	OwnerUserID   *int64           `json:"owner_user_id,omitempty"`
	Members       []CompanyMember  `json:"members,omitempty"`
	IsUserMember  bool             `json:"is_user_member"`
	UserRole      string           `json:"user_role,omitempty"`
}

// GetCompanyMembers returns all members of a company.
func (d *DB) GetCompanyMembers(companyID int64) ([]CompanyMember, error) {
	rows, err := d.Query(`
SELECT cm.id, cm.company_id, cm.user_id, cm.role,
       to_char(cm.created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
  FROM company_members cm
 WHERE cm.company_id = $1
 ORDER BY cm.role, cm.created_at`, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var members []CompanyMember
	for rows.Next() {
		var m CompanyMember
		if err := rows.Scan(&m.ID, &m.CompanyID, &m.UserID, &m.Role, &m.CreatedAt); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

// GetUserCompanies returns the companies a user belongs to.
func (d *DB) GetUserCompanies(userID int64) ([]CompanyMember, error) {
	rows, err := d.Query(`
SELECT cm.id, cm.company_id, cm.user_id, cm.role,
       to_char(cm.created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
  FROM company_members cm
 WHERE cm.user_id = $1
 ORDER BY cm.company_id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var members []CompanyMember
	for rows.Next() {
		var m CompanyMember
		if err := rows.Scan(&m.ID, &m.CompanyID, &m.UserID, &m.Role, &m.CreatedAt); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

// AddCompanyMember adds a user to a company with the given role.
func (d *DB) AddCompanyMember(companyID, userID int64, role string) error {
	_, err := d.Exec(`
INSERT INTO company_members (company_id, user_id, role)
VALUES ($1, $2, $3)
ON CONFLICT (company_id, user_id) DO UPDATE SET role = EXCLUDED.role`, companyID, userID, role)
	return err
}

// RemoveCompanyMember removes a user from a company.
func (d *DB) RemoveCompanyMember(companyID, userID int64) error {
	_, err := d.Exec(`DELETE FROM company_members WHERE company_id = $1 AND user_id = $2`, companyID, userID)
	return err
}

// IsUserCompanyMember checks if a user belongs to a company.
func (d *DB) IsUserCompanyMember(userID, companyID int64) (bool, string, error) {
	var role string
	err := d.QueryRow(`
SELECT role FROM company_members WHERE user_id = $1 AND company_id = $2`, userID, companyID).Scan(&role)
	if err == sql.ErrNoRows {
		return false, "", nil
	}
	if err != nil {
		return false, "", err
	}
	return true, role, nil
}

// GetCompanyOwnerID returns the owner_user_id for a company.
func (d *DB) GetCompanyOwnerID(companyID int64) (*int64, error) {
	var owner sql.NullInt64
	err := d.QueryRow(`SELECT owner_user_id FROM companies WHERE id = $1`, companyID).Scan(&owner)
	if err != nil {
		return nil, err
	}
	if owner.Valid {
		return &owner.Int64, nil
	}
	return nil, nil
}
