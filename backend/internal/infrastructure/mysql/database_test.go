package mysql

import (
	"context"
	"strings"
	"testing"

	"github.com/yl1664907302/alertflow/backend/internal/config"
)

func TestOpenDatabaseRejectsUnsupportedDriver(t *testing.T) {
	_, err := OpenDatabase(context.Background(), config.DatabaseConfig{
		Driver:   "postgres",
		MySQLDSN: "root:secret@tcp(127.0.0.1:3306)/alertflow",
	})
	if err == nil {
		t.Fatal("OpenDatabase() error = nil, want unsupported driver error")
	}
	if !strings.Contains(err.Error(), "unsupported database driver") {
		t.Fatalf("OpenDatabase() error = %q", err)
	}
}

func TestOpenDatabaseRejectsEmptyDSN(t *testing.T) {
	_, err := OpenDatabase(context.Background(), config.DatabaseConfig{
		Driver: "mysql",
	})
	if err == nil {
		t.Fatal("OpenDatabase() error = nil, want missing dsn error")
	}
	if !strings.Contains(err.Error(), "mysql dsn is required") {
		t.Fatalf("OpenDatabase() error = %q", err)
	}
}
