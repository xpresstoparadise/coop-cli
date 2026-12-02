package server

import (
	"path/filepath"
	"testing"
)

// Opening an existing database again must not fail on added columns.
func TestReopen(t *testing.T) {
	p := filepath.Join(t.TempDir(), "coop.db")
	for i := 0; i < 2; i++ {
		s, err := Open(p, "")
		if err != nil {
			t.Fatal(i, err)
		}
		s.Close()
	}
}
