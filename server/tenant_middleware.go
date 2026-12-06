package server

import (
	"net/http"
	"strconv"
)

// tenantQueryFilter returns any SQL WHERE clause and args for tenant scoping
// extracted from the request. Admins with no filter get (all=true).
// Non-admins get their company membership automatically.
func (s *Server) tenantQueryFilter(r *http.Request) (all bool, ids []int64) {
	return tenantCompanyIDs(r)
}

// autoScopeTenant is middleware that adds the ?company=N query param for
// non-admin users, so existing company-aware handlers (listTasks, listAssets,
// etc.) automatically scope to the user's company without changes.
// Runs after requireAuth so userFromCtx is populated.
func (s *Server) autoScopeTenant(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := userFromCtx(r)
		if u.UserID == 0 || u.Role == "admin" {
			h.ServeHTTP(w, r)
			return
		}
		// Only auto-scope read endpoints. Mutations go through requireTenant.
		if r.Method != "GET" && r.Method != "HEAD" {
			h.ServeHTTP(w, r)
			return
		}
		// If company param is already set, use it.
		if r.URL.Query().Get("company") != "" {
			h.ServeHTTP(w, r)
			return
		}
		// Auto-select the user's first company.
		pg := s.pg(w)
		if pg == nil {
			h.ServeHTTP(w, r)
			return
		}
		members, err := pg.GetUserCompanies(u.UserID)
		if err != nil || len(members) == 0 {
			h.ServeHTTP(w, r)
			return
		}
		// Add ?company=N to the URL.
		q := r.URL.Query()
		q.Set("company", strconv.FormatInt(members[0].CompanyID, 10))
		r.URL.RawQuery = q.Encode()
		h.ServeHTTP(w, r)
	})
}
