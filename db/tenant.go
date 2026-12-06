package db

import (
	"fmt"
	"strings"
)

// TenantFilter represents an optional company scope for queries.
// When All is true, no filter is applied (admin sees everything).
// When IDs is non-empty, only those companies are included.
type TenantFilter struct {
	All bool
	IDs []int64
}

// TenantFilterAll means no scoping (admin sees everything).
func TenantFilterAll() TenantFilter { return TenantFilter{All: true} }

// TenantFilterOne scopes to a single company.
func TenantFilterOne(id int64) TenantFilter { return TenantFilter{IDs: []int64{id}} }

// Where returns a SQL WHERE clause and args for the tenant filter.
// Returns "TRUE" and no args when no filter is applied (admin view-all).
func (f TenantFilter) Where(column string) (clause string, args []any) {
	if f.All || len(f.IDs) == 0 {
		return "TRUE", nil
	}
	if len(f.IDs) == 1 {
		return fmt.Sprintf("%s = $1", column), []any{f.IDs[0]}
	}
	// Multiple IDs: use IN clause.
	placeholders := make([]string, len(f.IDs))
	args = make([]any, len(f.IDs))
	for i, id := range f.IDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}
	return fmt.Sprintf("%s IN (%s)", column, strings.Join(placeholders, ", ")), args
}
