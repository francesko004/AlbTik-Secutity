package server

import (
	"log"
	"net/http"
	"strconv"

	"golang.org/x/crypto/bcrypt"

	"github.com/francesko004/AlbTik-Secutity/db"
)

// POST /api/auth/logout — revokes the current session.
func (s *Server) authLogout(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	// The JWT is stateless; logout is best-effort session revocation.
	// In the future, the jti claim can be used with user_sessions.
	// For now, the client clears its token.
	writeJSON(w, 200, map[string]any{"ok": true})
}

// GET /api/users — list all users. Admin only.
func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	users, err := pg.ListUsers()
	if err != nil {
		writeErr(w, 500, "Failed to list users: "+err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"users": users})
}

// POST /api/users — create a new user. Admin only.
func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	var req struct {
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
		Password    string `json:"password"`
		Role        string `json:"role"`
	}
	if err := decode(w, r, &req); err != nil {
		writeErr(w, 400, "Invalid request format")
		return
	}
	if req.Username == "" {
		writeErr(w, 400, "Username is required")
		return
	}
	if req.Password == "" {
		writeErr(w, 400, "Password is required")
		return
	}
	if req.Role == "" {
		req.Role = "operator"
	}
	if req.Role != "admin" && req.Role != "operator" && req.Role != "viewer" && req.Role != "auditor" {
		writeErr(w, 400, "Invalid role: must be admin, operator, viewer, or auditor")
		return
	}
	if msg := validatePassword(req.Password); msg != "" {
		writeErr(w, 400, msg)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, 500, "Password encryption failed")
		return
	}
	if req.DisplayName == "" {
		req.DisplayName = req.Username
	}
	u, err := pg.CreateUser(db.NewUser{
		Username:     req.Username,
		DisplayName:  req.DisplayName,
		PasswordHash: string(hash),
		Role:         req.Role,
		Source:       db.UserSourceLocal,
	})
	if err != nil {
		switch err {
		case db.ErrUsernameTaken:
			writeErr(w, 409, "A user with this username already exists")
		case db.ErrUserInvalid:
			writeErr(w, 400, err.Error())
		default:
			writeErr(w, 500, "Failed to create user: "+err.Error())
		}
		return
	}
	// Set role via raw SQL since CreateUser doesn't support roles yet.
	if req.Role != "operator" {
		if _, err := pg.Exec(`UPDATE users SET role = $1 WHERE id = $2`, req.Role, u.ID); err != nil {
			log.Printf("[users] failed to set role for user %d: %v", u.ID, err)
		}
	}
	writeJSON(w, 201, map[string]any{"user": u})
}

// PATCH /api/users/{id} — update user role or disable. Admin only.
func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	id, ok := pathInt(r, "id")
	if !ok {
		writeErr(w, 400, "Invalid user id")
		return
	}
	u := userFromCtx(r)
	if u.UserID == id {
		writeErr(w, 400, "Cannot modify your own account through this endpoint")
		return
	}
	var req struct {
		Role     *string `json:"role"`
		Disabled *bool   `json:"disabled"`
	}
	if err := decode(w, r, &req); err != nil {
		writeErr(w, 400, "Invalid request format")
		return
	}
	if req.Role != nil {
		role := *req.Role
		if role != "admin" && role != "operator" && role != "viewer" && role != "auditor" {
			writeErr(w, 400, "Invalid role: must be admin, operator, viewer, or auditor")
			return
		}
		if _, err := pg.Exec(`UPDATE users SET role = $1, updated_at = now() WHERE id = $2`, role, id); err != nil {
			writeErr(w, 500, "Failed to update user role")
			return
		}
	}
	if req.Disabled != nil && *req.Disabled {
		if ok, err := pg.DisableUser(id); err != nil {
			writeErr(w, 500, "Failed to disable user: "+err.Error())
			return
		} else if !ok {
			writeErr(w, 404, "User not found")
			return
		}
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// GET /api/users/me — returns the current session user. Authenticated.
func (s *Server) getCurrentUser(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r)
	if u.UserID == 0 {
		writeErr(w, 401, "Unauthorized")
		return
	}
	writeJSON(w, 200, map[string]any{
		"id":       strconv.FormatInt(u.UserID, 10),
		"username": u.Username,
		"role":     u.Role,
	})
}
