package rental

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/mattn/go-sqlite3"
)

//go:embed schema_sqlite.sql
var schemaSQLite string

//go:embed schema_pg.sql
var schemaPG string

type Bag map[string]any
type runner interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}
type Store struct {
	DB *sql.DB
	PG bool
}
type sessionDB struct {
	ctx context.Context
	r   runner
	pg  bool
}

func init() {
	sql.Register("rental-sqlite", &sqlite3.SQLiteDriver{ConnectHook: func(c *sqlite3.SQLiteConn) error {
		if err := c.RegisterFunc("lease_expiry", func(v string, n int64) any {
			if t := leaseExpiry(v, n); t != "" {
				return t
			}
			return nil
		}, true); err != nil {
			return err
		}
		return c.RegisterFunc("renewal_queue_stamp", func(raw any) any {
			v, ok := raw.(string)
			if !ok {
				return nil
			}
			if t, err := time.Parse(stamp, v); err == nil && now(t) == v && t.Year() > 0 {
				return v
			}
			return nil
		}, true)
	}})
}

func Open(dsn, path string) (*Store, error) {
	var db *sql.DB
	var err error
	pg := dsn != ""
	if pg {
		db, err = sql.Open("pgx", dsn)
	} else {
		if path == "" {
			path = "data/rental.sqlite3"
		}
		path, err = filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return nil, err
		}
		f, e := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
		if e != nil {
			return nil, e
		}
		_ = f.Close()
		u := url.URL{Scheme: "file", Path: path, RawQuery: "_foreign_keys=on&_journal_mode=WAL&_busy_timeout=8000&_txlock=immediate"}
		db, err = sql.Open("rental-sqlite", u.String())
	}
	if err != nil {
		return nil, err
	}
	if pg {
		db.SetMaxOpenConns(12)
		db.SetMaxIdleConns(6)
		db.SetConnMaxLifetime(30 * time.Minute)
	} else {
		db.SetMaxOpenConns(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err = db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db, pg}, nil
}

// The renewal queue uses pg_input_is_valid, introduced in PostgreSQL 16.
const minPostgresVersion = 160000

func (s *Store) Init(ctx context.Context, name, password string) (err error) {
	if s.PG {
		var version int
		// Check before opening the schema transaction; an old server must not be
		// partially initialized or acquire the application migration lock.
		if err := s.DB.QueryRowContext(ctx, "SHOW server_version_num").Scan(&version); err != nil {
			return fmt.Errorf("cannot verify PostgreSQL server version: %w", err)
		}
		if version < minPostgresVersion {
			return fmt.Errorf("PostgreSQL 16 or newer is required (server_version_num=%d); schema unchanged", version)
		}
	}
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("initialize database: %v", x)
		}
	}()
	s.Write(ctx, func(q sessionDB) {
		if s.PG {
			_ = q.all("SELECT pg_advisory_xact_lock(17944531)")
		}
		script := schemaSQLite
		if s.PG {
			script = schemaPG
		}
		var cleaned []string
		for _, line := range strings.Split(script, "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), "--") {
				cleaned = append(cleaned, line)
			}
		}
		for _, line := range strings.Split(strings.Join(cleaned, "\n"), ";") {
			if strings.TrimSpace(line) != "" {
				q.exec(line)
			}
		}
		if password == "" || q.one("SELECT id FROM users WHERE role='admin' LIMIT 1") != nil {
			return
		}
		if name == "" {
			name = "admin"
		}
		validUser(name)
		checkPassword(password, 10)
		q.exec("INSERT INTO users(username,password,role) VALUES(?,?,'admin')", name, passwordHash(password))
	})
	return nil
}
func (s *Store) Read(ctx context.Context) sessionDB { return sessionDB{ctx, s.DB, s.PG} }
func (s *Store) Write(ctx context.Context, f func(sessionDB)) {
	tx, err := s.DB.BeginTx(ctx, nil)
	must(err)
	defer tx.Rollback()
	f(sessionDB{ctx, tx, s.PG})
	must(tx.Commit())
}
func (q sessionDB) bind(s string) string {
	if !q.pg || !strings.Contains(s, "?") {
		return s
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		if r == '?' {
			n++
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(n))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
func (q sessionDB) exec(s string, args ...any) int64 {
	r, err := q.r.ExecContext(q.ctx, q.bind(s), args...)
	must(err)
	n, err := r.RowsAffected()
	must(err)
	return n
}
func (q sessionDB) all(s string, args ...any) []Bag {
	rows, err := q.r.QueryContext(q.ctx, q.bind(s), args...)
	must(err)
	defer rows.Close()
	cols, err := rows.Columns()
	must(err)
	out := make([]Bag, 0)
	for rows.Next() {
		vals := make([]any, len(cols))
		ptr := make([]any, len(cols))
		for i := range ptr {
			ptr[i] = &vals[i]
		}
		must(rows.Scan(ptr...))
		m := Bag{}
		for i, k := range cols {
			if v, ok := vals[i].([]byte); ok {
				m[k] = string(v)
			} else {
				m[k] = vals[i]
			}
		}
		out = append(out, m)
	}
	must(rows.Err())
	return out
}
func (q sessionDB) one(s string, args ...any) Bag {
	a := q.all(s, args...)
	if len(a) == 0 {
		return nil
	}
	return a[0]
}
func (q sessionDB) lock(s string, args ...any) Bag {
	if q.pg {
		s += " FOR UPDATE"
	}
	return q.one(s, args...)
}
func integer(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int32:
		return int64(n)
	case int:
		return int64(n)
	}
	return 0
}
func str(v any) string { s, _ := v.(string); return s }
func unique(err error) bool {
	var p *pgconn.PgError
	if errors.As(err, &p) {
		return p.Code == "23505"
	}
	var s sqlite3.Error
	return errors.As(err, &s) && (s.ExtendedCode == sqlite3.ErrConstraintUnique || s.ExtendedCode == sqlite3.ErrConstraintPrimaryKey)
}
func must(err error) {
	if err != nil {
		panic(err)
	}
}
