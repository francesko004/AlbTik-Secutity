package server

import (
	"log"
	"net/http"
	"strconv"
	"time"
)

// requireLicense is middleware that ensures the company's license is active
// and within its usage limits. Applied to POST /api/users, POST /api/tasks,
// and any other resource-creation endpoint that counts against the license.
func (s *Server) requireLicense(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := userFromCtx(r)
		if u.Role == "admin" {
			// Admins are exempt from license limits.
			h.ServeHTTP(w, r)
			return
		}
		companyID := tenantFromCtx(r)
		if companyID == 0 {
			h.ServeHTTP(w, r) // No tenant context — let the handler decide.
			return
		}

		pg := s.pg(w)
		if pg == nil {
			h.ServeHTTP(w, r)
			return
		}

		info, err := pg.GetLicenseInfo(companyID)
		if err != nil {
			log.Printf("[license] enforcement check failed for company %d: %v", companyID, err)
			// Don't block on license check failure — log and allow.
			h.ServeHTTP(w, r)
			return
		}
		if info == nil {
			writeErr(w, 402, "No active license. Activate a license key to continue.")
			return
		}
		if info.Status != "active" {
			writeErr(w, 402, "License is not active ("+info.Status+"). Please renew your license.")
			return
		}
		if info.DaysLeft == 0 && info.ExpiresAt != "" {
			writeErr(w, 402, "License has expired. Please renew your license to continue.")
			return
		}

		// Check user limit on user creation.
		if r.URL.Path == "/api/users" && r.Method == "POST" && info.MaxUsers > 0 {
			users, err := pg.ListUsers()
			if err == nil && len(users) >= info.MaxUsers {
				writeErr(w, 402, "User limit reached. Your license allows "+strconv.Itoa(info.MaxUsers)+" users. Upgrade to add more.")
				return
			}
		}

		// Check task limit on task creation.
		if r.URL.Path == "/api/tasks" && r.Method == "POST" && info.MaxTasks > 0 {
			// Count active (non-archived) tasks for this company.
			var count int
			if err := pg.QueryRow(`SELECT count(*) FROM tasks WHERE company_id = $1 AND finished_at IS NULL`, companyID).Scan(&count); err == nil && count >= info.MaxTasks {
				writeErr(w, 402, "Active task limit reached. Your license allows "+strconv.Itoa(info.MaxTasks)+" concurrent tasks. Archive some to continue.")
				return
			}
		}

		// Warn about upcoming expiry.
		if info.DaysLeft > 0 && info.DaysLeft <= 30 {
			w.Header().Set("X-License-Expiry-Warning", "Your license expires in "+strconv.Itoa(info.DaysLeft)+" days")
		}

		h.ServeHTTP(w, r)
	})
}

// licenseExpiryCheck runs periodically and auto-expires overdue licenses.
func (s *Server) licenseExpiryCheck() {
	for {
		time.Sleep(1 * time.Hour)
		if s.m.pg != nil {
			if expired, err := s.m.pg.CheckLicenseExpiry(); err != nil {
				log.Printf("[license] expiry check failed: %v", err)
			} else if expired > 0 {
				log.Printf("[license] auto-expired %d licenses", expired)
			}
		}
	}
}
