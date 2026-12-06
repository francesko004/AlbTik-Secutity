package server

import (
	"log"
	"os"
)

// shouldRemoveDemoAccounts reports whether demo accounts should be purged.
// Demo accounts are only kept when ALBTIK_DEMO_ACCOUNTS=1 is explicitly set.
func shouldRemoveDemoAccounts() bool {
	return os.Getenv("ALBTIK_DEMO_ACCOUNTS") != "1"
}

// removeDemoAccounts deletes the seeded demo accounts when the demo flag is off.
// Runs once at startup after migrations.
func (s *Server) removeDemoAccounts() {
	if !shouldRemoveDemoAccounts() {
		log.Printf("[demo] ALBTIK_DEMO_ACCOUNTS=1 set — demo accounts kept")
		return
	}
	pg := s.m.pg
	if pg == nil {
		return
	}
	res, err := pg.Exec(`DELETE FROM users WHERE username IN ('admin', 'operator', 'viewer', 'auditor') AND is_break_glass = false`)
	if err != nil {
		log.Printf("[demo] failed to remove demo accounts: %v", err)
		return
	}
	if n, _ := res.RowsAffected(); n > 0 {
		log.Printf("[demo] removed %d demo accounts (set ALBTIK_DEMO_ACCOUNTS=1 to keep them)", n)
	}
}
