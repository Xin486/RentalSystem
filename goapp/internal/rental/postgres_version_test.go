package rental

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// This test is opt-in: the shell harness creates a dedicated PostgreSQL 15
// instance, with no real data or tables. Never use the ordinary runtime DSN.
func TestUnsupportedPostgresLeavesSchemaUntouched(t *testing.T) {
	dsn := os.Getenv("RENTAL_VERSION_TEST_OLD_DSN")
	if dsn == "" {
		t.Skip("isolated PostgreSQL 15 not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	s, err := Open(dsn, "")
	if err != nil {
		t.Fatal(err)
	}
	defer s.DB.Close()
	var version int
	if err := s.DB.QueryRowContext(ctx, "SHOW server_version_num").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version < 150000 || version >= 160000 {
		t.Fatal("expected isolated PostgreSQL 15")
	}
	var tables int
	if err := s.DB.QueryRowContext(ctx, "SELECT count(*) FROM pg_tables WHERE schemaname='public'").Scan(&tables); err != nil || tables != 0 {
		t.Fatal("expected empty isolated database", err, tables)
	}
	if _, err := s.DB.ExecContext(ctx, "CREATE TABLE original_marker (value text)"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.ExecContext(ctx, "INSERT INTO original_marker VALUES ('keep')"); err != nil {
		t.Fatal(err)
	}
	if err := s.Init(ctx, "admin", "test-only-admin-password"); err == nil || !strings.Contains(err.Error(), "PostgreSQL 16 or newer is required (server_version_num=15") || !strings.Contains(err.Error(), "schema unchanged") {
		t.Fatalf("unexpected initialization result: %v", err)
	}
	if api := os.Getenv("RENTAL_VERSION_TEST_API"); api != "" {
		cmd := exec.CommandContext(ctx, api)
		cmd.Env = append(os.Environ(), "RENTAL_DATABASE_URL="+dsn, "RENTAL_ADMIN_PASSWORD=test-only-admin-password")
		out, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(out), "PostgreSQL 16 or newer is required (server_version_num=15") || !strings.Contains(string(out), "schema unchanged") {
			t.Fatalf("unexpected API startup: %v %s", err, out)
		}
	}
	var marker string
	if err := s.DB.QueryRowContext(ctx, "SELECT value FROM original_marker").Scan(&marker); err != nil || marker != "keep" {
		t.Fatal("existing table altered", err, marker)
	}
	if err := s.DB.QueryRowContext(ctx, "SELECT count(*) FROM pg_tables WHERE schemaname='public'").Scan(&tables); err != nil || tables != 1 {
		t.Fatal("unsupported database schema changed", err, tables)
	}
}
