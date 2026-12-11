package backend

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func sourceColumnCount(t *testing.T, s *Store, col string) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('sources') WHERE name = ?`, col).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// A brand-new database must initialise without error (regression: the sources
// migration used to run before the sources table was created).
func TestNewStoreFreshDatabase(t *testing.T) {
	s, err := NewStore(Config{StorePath: filepath.Join(t.TempDir(), "fresh.db")})
	if err != nil {
		t.Fatalf("NewStore on fresh database: %v", err)
	}
	t.Cleanup(func() {
		if err := s.db.Close(); err != nil {
			t.Errorf("close store: %v", err)
		}
	})
	if sourceColumnCount(t, s, "status") != 1 {
		t.Error("sources.status column missing")
	}
}

// A database whose sources table predates the status columns gets them added.
func TestNewStoreMigratesOldSourcesTable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE sources (
		id TEXT PRIMARY KEY, notebook_id TEXT NOT NULL, name TEXT NOT NULL, type TEXT NOT NULL,
		url TEXT, content TEXT, file_name TEXT, file_size INTEGER, chunk_count INTEGER DEFAULT 0,
		created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL, metadata TEXT)`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	s, err := NewStore(Config{StorePath: path})
	if err != nil {
		t.Fatalf("NewStore on old database: %v", err)
	}
	t.Cleanup(func() {
		if err := s.db.Close(); err != nil {
			t.Errorf("close store: %v", err)
		}
	})
	for _, col := range []string{"status", "progress", "error_msg"} {
		if sourceColumnCount(t, s, col) != 1 {
			t.Errorf("sources.%s column not added", col)
		}
	}
}
