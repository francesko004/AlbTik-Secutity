package server

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/francesko004/AlbTik-Secutity/db"
)

// GET /api/company-members — list companies the current user belongs to.
// Returns companies with the user's role in each.
func (s *Server) listMyCompanies(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	u := userFromCtx(r)
	if u.UserID == 0 {
		writeErr(w, 401, "Unauthorized")
		return
	}
	// Admins see all companies; non-admins see only their memberships.
	var companies []db.Company
	if u.Role == "admin" {
		var err error
		companies, err = pg.ListCompaniesSimple()
		if err != nil {
			writeErr(w, 500, "Failed to list companies")
			return
		}
	} else {
		members, err := pg.GetUserCompanies(u.UserID)
		if err != nil {
			writeErr(w, 500, "Failed to list company memberships")
			return
		}
		companyIDs := make([]int64, len(members))
		for i, m := range members {
			companyIDs[i] = m.CompanyID
		}
		companies, err = pg.GetCompaniesByIDs(companyIDs)
		if err != nil {
			writeErr(w, 500, "Failed to list companies")
			return
		}
	}

	// Build response with membership info.
	type companyEntry struct {
		db.Company
		Role    string `json:"role"`
		IsOwner bool   `json:"is_owner"`
	}
	entries := make([]companyEntry, 0, len(companies))
	for _, c := range companies {
		entry := companyEntry{Company: c}
		if u.Role == "admin" {
			entry.Role = "admin"
			entry.IsOwner = true
		} else {
			isMember, role, _ := pg.IsUserCompanyMember(u.UserID, c.ID)
			if isMember {
				entry.Role = role
				entry.IsOwner = role == "owner"
			}
		}
		entries = append(entries, entry)
	}
	writeJSON(w, 200, map[string]any{"companies": entries})
}

// GET /api/companies/{id}/members — list members of a company.
// Admin or company member only.
func (s *Server) listCompanyMembers(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	id, ok := pathInt(r, "id")
	if !ok {
		writeErr(w, 400, "Invalid company id")
		return
	}
	u := userFromCtx(r)
	if u.Role != "admin" {
		isMember, _, err := pg.IsUserCompanyMember(u.UserID, id)
		if err != nil {
			writeErr(w, 503, "Data source unavailable")
			return
		}
		if !isMember {
			writeErr(w, 403, "Not authorized to view this company's members")
			return
		}
	}

	members, err := pg.GetCompanyMembers(id)
	if err != nil {
		writeErr(w, 500, "Failed to list members")
		return
	}

	// Enrich with usernames.
	type memberEntry struct {
		db.CompanyMember
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
	}
	entries := make([]memberEntry, 0, len(members))
	for _, m := range members {
		entry := memberEntry{CompanyMember: m}
		if user, err := pg.GetUserByID(m.UserID); err == nil && user != nil {
			entry.Username = user.Username
			entry.DisplayName = user.DisplayName
		}
		entries = append(entries, entry)
	}

	// Get owner info.
	ownerID, _ := pg.GetCompanyOwnerID(id)

	writeJSON(w, 200, map[string]any{
		"members":   entries,
		"owner_id":  ownerID,
	})
}

// POST /api/companies/{id}/members — add a member to a company.
// Admin or company owner only.
func (s *Server) addCompanyMember(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	companyID, ok := pathInt(r, "id")
	if !ok {
		writeErr(w, 400, "Invalid company id")
		return
	}
	u := userFromCtx(r)
	if u.Role != "admin" {
		// Check if user is the company owner.
		isMember, role, err := pg.IsUserCompanyMember(u.UserID, companyID)
		if err != nil {
			writeErr(w, 503, "Data source unavailable")
			return
		}
		if !isMember || role != "owner" {
			writeErr(w, 403, "Only company owners can add members")
			return
		}
	}

	var req struct {
		UserID   int64  `json:"user_id"`
		Username string `json:"username"`
		Role     string `json:"role"`
	}
	if err := decode(w, r, &req); err != nil {
		writeErr(w, 400, "Invalid request format")
		return
	}
	if req.Role == "" {
		req.Role = "member"
	}
	if req.Role != "owner" && req.Role != "admin" && req.Role != "member" && req.Role != "viewer" {
		writeErr(w, 400, "Invalid role: owner, admin, member, or viewer")
		return
	}

	// Resolve user by username if user_id not given.
	targetUserID := req.UserID
	if targetUserID == 0 && req.Username != "" {
		user, err := pg.GetUserByUsername(strings.TrimSpace(req.Username))
		if err != nil {
			writeErr(w, 503, "Data source unavailable")
			return
		}
		if user == nil {
			writeErr(w, 404, "User not found")
			return
		}
		targetUserID = user.ID
	}
	if targetUserID == 0 {
		writeErr(w, 400, "user_id or username is required")
		return
	}

	if err := pg.AddCompanyMember(companyID, targetUserID, req.Role); err != nil {
		log.Printf("[members] failed to add member: %v", err)
		writeErr(w, 500, "Failed to add member")
		return
	}

	writeJSON(w, 200, map[string]any{"ok": true})
}

// DELETE /api/companies/{id}/members/{userId} — remove a member from a company.
// Admin or company owner only.
func (s *Server) removeCompanyMember(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	companyID, ok := pathInt(r, "id")
	if !ok {
		writeErr(w, 400, "Invalid company id")
		return
	}
	userID, err := strconv.ParseInt(r.PathValue("userId"), 10, 64)
	if err != nil {
		writeErr(w, 400, "Invalid user id")
		return
	}

	u := userFromCtx(r)
	if u.UserID == userID {
		writeErr(w, 400, "Cannot remove yourself")
		return
	}
	if u.Role != "admin" {
		isMember, role, err := pg.IsUserCompanyMember(u.UserID, companyID)
		if err != nil {
			writeErr(w, 503, "Data source unavailable")
			return
		}
		if !isMember || role != "owner" {
			writeErr(w, 403, "Only company owners can remove members")
			return
		}
	}

	if err := pg.RemoveCompanyMember(companyID, userID); err != nil {
		writeErr(w, 500, "Failed to remove member")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}
