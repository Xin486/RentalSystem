package rental

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

var migrationTables = []struct{ table, cols string }{
	{"users", "id,username,password,role"},
	{"settings", "id,platform_name,copyright,bg_image,company_intro,enterprise_desc,contact_info"},
	{"servers", "id,name,cpu,gpu,memory,bandwidth,defense,price_cents,stock,active"},
	{"applications", "id,server_id,user_id,server_name,price_cents,customer_name,contact,usage_desc,duration_months,status,assigned_info,reason,created_at,decided_at,completed_at"},
	{"audit_events", "id,application_id,actor_id,from_status,to_status,created_at"},
	{"server_profiles", "server_id,region,storage,gpu_count,vram_gb,description"},
	{"renewals", "id,application_id,months,price_cents,base_expires_at,new_expires_at,status,note,reason,requested_at,decided_at,decided_by"},
}

// MigrateV13 copies a 1.3 SQLite snapshot into an initialized, empty PostgreSQL database.
// Password hashes are retained; session tokens deliberately are not migrated.
func MigrateV13(ctx context.Context, source string, dest *Store) (counts map[string]int64, err error) {
	if !dest.PG {
		return nil, fmt.Errorf("destination must be PostgreSQL")
	}
	defer func() {
		if p := recover(); p != nil {
			counts = nil
			err = fmt.Errorf("migration stopped: %v", p)
		}
	}()
	source, err = filepath.Abs(source)
	if err != nil {
		return nil, err
	}
	f, err := os.Stat(source)
	if err != nil {
		return nil, err
	}
	if !f.Mode().IsRegular() {
		return nil, fmt.Errorf("source must be a SQLite backup file")
	}
	u := url.URL{Scheme: "file", Path: source, RawQuery: "mode=ro"}
	src, err := sql.Open("sqlite3", u.String())
	if err != nil {
		return nil, err
	}
	defer src.Close()
	tx, err := src.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	sourceDB := sessionDB{ctx, tx, false}
	if str(sourceDB.one("PRAGMA quick_check")["quick_check"]) != "ok" {
		return nil, fmt.Errorf("SQLite quick_check failed")
	}
	counts = map[string]int64{}
	dest.Write(ctx, func(q sessionDB) {
		_ = q.all("SELECT pg_advisory_xact_lock(17944531)")
		q.exec("LOCK TABLE users,settings,servers,applications,audit_events,server_profiles,renewals IN EXCLUSIVE MODE")
		for _, x := range migrationTables {
			before := integer(q.one("SELECT count(*) AS n FROM " + x.table)["n"])
			if x.table != "settings" && before != 0 {
				panic(fmt.Errorf("destination %s is not empty", x.table))
			}
			fields := strings.Split(x.cols, ",")
			rows, e := tx.QueryContext(ctx, "SELECT "+x.cols+" FROM "+x.table)
			must(e)
			defer rows.Close()
			base := "INSERT INTO " + x.table + "(" + x.cols + ") VALUES(" + strings.TrimSuffix(strings.Repeat("?,", len(fields)), ",") + ")"
			if x.table == "settings" {
				parts := []string{}
				for _, f := range fields[1:] {
					parts = append(parts, f+"=excluded."+f)
				}
				base += " ON CONFLICT(id) DO UPDATE SET " + strings.Join(parts, ",")
			}
			for rows.Next() {
				vals := make([]any, len(fields))
				ptr := make([]any, len(fields))
				for i := range vals {
					ptr[i] = &vals[i]
				}
				must(rows.Scan(ptr...))
				q.exec(base, vals...)
				counts[x.table]++
			}
			must(rows.Err())
			_ = rows.Close()
			actual := integer(q.one("SELECT count(*) AS n FROM " + x.table)["n"])
			if actual != counts[x.table] {
				panic(fmt.Errorf("row count mismatch in %s", x.table))
			}
			if x.table != "settings" && x.table != "server_profiles" {
				_ = q.all("SELECT setval(pg_get_serial_sequence(?,'id'),COALESCE(max(id),1),count(*)>0) FROM "+x.table, x.table)
			}
		}
	})
	return counts, nil
}
