package server

import (
	"errors"
	"log"
	"net/http"
	"time"
)

// POST /api/license/activate — activates a license for the current user's company.
// Requires a valid session and company context.
func (s *Server) activateLicense(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	u := userFromCtx(r)
	if u.UserID == 0 {
		writeErr(w, 401, "Unauthorized")
		return
	}

	var req struct {
		LicenseKey string `json:"license_key"`
		CompanyID  int64  `json:"company_id"`
	}
	if err := decode(w, r, &req); err != nil {
		writeErr(w, 400, "Invalid request format")
		return
	}
	if req.LicenseKey == "" {
		writeErr(w, 400, "License key is required")
		return
	}
	if req.CompanyID == 0 {
		writeErr(w, 400, "Company ID is required")
		return
	}

	// Only admins or company owners can activate a license.
	if u.Role != "admin" {
		isMember, role, err := pg.IsUserCompanyMember(u.UserID, req.CompanyID)
		if err != nil {
			writeErr(w, 503, "Data source unavailable")
			return
		}
		if !isMember || role != "owner" {
			writeErr(w, 403, "Only company owners can activate a license")
			return
		}
	}

	license, err := pg.ActivateLicense(req.LicenseKey, req.CompanyID, u.UserID)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}

	log.Printf("[license] activated tier=%s for company=%d by user=%d", license.Tier, req.CompanyID, u.UserID)
	writeJSON(w, 200, map[string]any{"license": license})
}

// GET /api/license/status — returns the current license status for a company.
func (s *Server) licenseStatus(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}

	companyID := int64(0)
	if cid := r.URL.Query().Get("company"); cid != "" {
		if id, err := parseInt64(cid); err == nil {
			companyID = id
		}
	}
	u := userFromCtx(r)

	// Non-admins can only check their own company's license.
	if u.Role != "admin" && companyID > 0 {
		isMember, _, err := pg.IsUserCompanyMember(u.UserID, companyID)
		if err != nil {
			writeErr(w, 503, "Data source unavailable")
			return
		}
		if !isMember {
			writeErr(w, 403, "Not authorized")
			return
		}
	}

	if companyID == 0 {
		writeErr(w, 400, "company parameter is required")
		return
	}

	info, err := pg.GetLicenseInfo(companyID)
	if err != nil {
		writeErr(w, 500, "Failed to load license")
		return
	}
	writeJSON(w, 200, map[string]any{
		"licensed": info != nil && info.Status == "active",
		"license":  info,
	})
}

// POST /api/admin/licenses — create a new license key (vendor/admin).
func (s *Server) createLicense(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	var req struct {
		Tier     string `json:"tier"`
		MaxUsers int    `json:"max_users"`
		MaxTasks int    `json:"max_tasks"`
		ExpiryDays int  `json:"expiry_days"` // 0 = perpetual
	}
	if err := decode(w, r, &req); err != nil {
		writeErr(w, 400, "Invalid request format")
		return
	}
	if req.Tier == "" {
		req.Tier = "standard"
	}

	var expiresAt *time.Time
	if req.ExpiryDays > 0 {
		t := time.Now().AddDate(0, 0, req.ExpiryDays)
		expiresAt = &t
	}

	license, err := pg.CreateLicense(req.Tier, req.MaxUsers, req.MaxTasks, expiresAt)
	if err != nil {
		writeErr(w, 500, "Failed to create license: "+err.Error())
		return
	}

	log.Printf("[license] created tier=%s max_users=%d max_tasks=%d", req.Tier, req.MaxUsers, req.MaxTasks)
	writeJSON(w, 201, map[string]any{"license": license})
}

// GET /api/admin/licenses — list all licenses (admin only).
func (s *Server) listLicenses(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	// Auto-expire overdue licenses first.
	if expired, err := pg.CheckLicenseExpiry(); err != nil {
		log.Printf("[license] expiry check failed: %v", err)
	} else if expired > 0 {
		log.Printf("[license] auto-expired %d licenses", expired)
	}

	licenses, err := pg.ListLicenses()
	if err != nil {
		writeErr(w, 500, "Failed to list licenses")
		return
	}
	writeJSON(w, 200, map[string]any{"licenses": licenses})
}

// POST /api/admin/licenses/{id}/revoke — revoke a license (admin only).
func (s *Server) revokeLicense(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	id, ok := pathInt(r, "id")
	if !ok {
		writeErr(w, 400, "Invalid license id")
		return
	}
	u := userFromCtx(r)
	if err := pg.RevokeLicense(id, u.UserID); err != nil {
		writeErr(w, 500, "Failed to revoke license: "+err.Error())
		return
	}
	log.Printf("[license] revoked license %d by user %d", id, u.UserID)
	writeJSON(w, 200, map[string]any{"ok": true})
}

// parseInt64 is a helper for query param parsing.
func parseInt64(s string) (int64, error) {
	var n int64
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, errInvalidID
		}
		n = n*10 + int64(c-'0')
	}
	return n, nil
}

var errInvalidID = errors.New("invalid id")
