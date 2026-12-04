// testdb creates a fixed set of databases in the disposable local test cluster.
package main

import (
	"database/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"log"
	"os"
)

func main() {
	dsn := os.Getenv("RENTAL_TEST_ADMIN_DSN")
	if dsn == "" {
		log.Fatal("missing isolated test DSN")
	}
	c, e := sql.Open("pgx", dsn)
	if e != nil {
		log.Fatal(e)
	}
	defer c.Close()
	for _, db := range []string{"flow", "migration", "web"} {
		if _, e = c.Exec("CREATE DATABASE " + db); e != nil {
			log.Fatal(e)
		}
	}
}
