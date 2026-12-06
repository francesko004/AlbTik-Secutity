package server

import (
	"context"
	"net/http"
	"strconv"
)

// TenantKey is the context key for the active tenant (company) ID.
type ctxTenantKey string

const ctxTenant ctxTenantKey = "tenant_company_id"

// tenantFromCtx returns the company_id stored in the request context, or 0
// when no tenant is selected (admin viewing all).
func tenantFromCtx(r *http.Request) int64 {
	if v, ok := r.Context().Value(ctxTenant).(int64); ok {
		return v
	}
	return 0
}

// withTenant stores a company_id in the context.
func withTenant(r *http.Request, companyID int64) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), ctxTenant, companyID))
}

// requireTenant is middleware that ensures a company_id is selected.
// Admins get companyID=0 (all access). Non-admins must have a company header
// or query param, and be a member of that company.
//
// The frontend passes X-Albtik-Company or ?company= to select the active
// tenant. An admin without the header sees everything; a non-admin without
// it sees only their own company (or gets 403 if in multiple companies).
func (s *Server) requireTenant(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := userFromCtx(r)
		if u.UserID == 0 {
			h.ServeHTTP(w, r) // No session — let requireAuth handle it.
			return
		}

		// Admins can see everything; tenant is optional.
		if u.Role == "admin" {
			// Check if admin wants to scope to a specific company.
			if cid := r.URL.Query().Get("company"); cid != "" {
				if id, err := strconv.ParseInt(cid, 10, 64); err == nil && id > 0 {
					h.ServeHTTP(w, withTenant(r, id))
					return
				}
			}
			if cid := r.Header.Get("X-Albtik-Company"); cid != "" {
				if id, err := strconv.ParseInt(cid, 10, 64); err == nil && id > 0 {
					h.ServeHTTP(w, withTenant(r, id))
					return
				}
			}
			h.ServeHTTP(w, r) // Admin sees all by default.
			return
		}

		// Non-admin: must have a company scope.
		cid := r.URL.Query().Get("company")
		if cid == "" {
			cid = r.Header.Get("X-Albtik-Company")
		}
		if cid == "" {
			// Try to auto-select: get the user's first company.
			if s.m.pg != nil {
				members, err := s.m.pg.GetUserCompanies(u.UserID)
				if err == nil && len(members) > 0 {
					h.ServeHTTP(w, withTenant(r, members[0].CompanyID))
					return
				}
			}
			writeErr(w, 403, "Company context required. Select a company or contact an admin.")
			return
		}
		companyID, err := strconv.ParseInt(cid, 10, 64)
		if err != nil || companyID <= 0 {
			writeErr(w, 400, "Invalid company id")
			return
		}

		// Verify the user is a member of this company.
		if s.m.pg != nil {
			isMember, _, err := s.m.pg.IsUserCompanyMember(u.UserID, companyID)
			if err != nil {
				writeErr(w, 503, "Data source unavailable")
				return
			}
			if !isMember {
				writeErr(w, 403, "You are not a member of this company")
				return
			}
		}

		h.ServeHTTP(w, withTenant(r, companyID))
	})
}

// tenantCompanyIDs returns the company IDs the current request can access.
// For admins without a tenant filter: nil (all). For scoped requests: the
// specific company ID.
func tenantCompanyIDs(r *http.Request) (all bool, ids []int64) {
	u := userFromCtx(r)
	if u.Role == "admin" {
		cid := tenantFromCtx(r)
		if cid > 0 {
			return false, []int64{cid}
		}
		return true, nil
	}
	cid := tenantFromCtx(r)
	if cid > 0 {
		return false, []int64{cid}
	}
	return false, nil
}
