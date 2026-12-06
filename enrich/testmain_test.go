package enrich

import (
	"os"
	"testing"

	"github.com/francesko004/AlbTik-Secutity/db"
)

func TestMain(m *testing.M) {
	db.SuffixTestDatabase("enrich")
	os.Exit(m.Run())
}
