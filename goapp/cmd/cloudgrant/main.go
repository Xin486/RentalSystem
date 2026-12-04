// cloudgrant provisions a narrow service account in the already initialized PostgreSQL database.
package main

import (
	"database/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"log"
	"os"
	"regexp"
)

func main() {
	secret := os.Getenv("RENTAL_REPORT_DB_PASSWORD")
	if !regexp.MustCompile(`^[0-9a-f]{48,96}$`).MatchString(secret) {
		log.Fatal("invalid report password")
	}
	db, e := sql.Open("pgx", os.Getenv("RENTAL_DATABASE_URL"))
	if e != nil {
		log.Fatal("database unavailable")
	}
	defer db.Close()
	tx, e := db.Begin()
	if e != nil {
		log.Fatal("cannot start role transaction")
	}
	defer tx.Rollback()
	var exists bool
	if e = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='rental_report')").Scan(&exists); e != nil {
		log.Fatal("cannot inspect role")
	}
	step := "CREATE ROLE rental_report LOGIN PASSWORD "
	if exists {
		step = "ALTER ROLE rental_report LOGIN PASSWORD "
	}
	if _, e = tx.Exec(step + "'" + secret + "'"); e != nil {
		log.Fatal("cannot initialize report credentials")
	}
	for _, query := range []string{
		"ALTER ROLE rental_report SET default_transaction_read_only = on",
		"GRANT USAGE ON SCHEMA public TO rental_report",
		"GRANT SELECT ON applications, renewals TO rental_report",
	} {
		if _, e = tx.Exec(query); e != nil {
			log.Fatal("cannot grant read-only reporting access")
		}
	}
	if e = tx.Commit(); e != nil {
		log.Fatal("cannot apply reporting permissions")
	}
}
