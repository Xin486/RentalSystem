package rental

import (
	"context"
	"os"
	"testing"
)

func checkDuplicateApplication(t *testing.T, dsn string) {
	s := makeStore(t, dsn)
	if err := s.Init(context.Background(), "admin", pass); err != nil {
		t.Fatal(err)
	}
	c := requester{NewAPI(s, "", "")}
	admin := login(t, c, "admin")
	node := makeServer(t, c, admin)
	a := addUser(t, c, "duplicate-owner")
	b := addUser(t, c, "duplicate-other")
	first := submitOrder(t, c, a, node)
	input := Bag{"server_id": node, "customer_name": "Test", "contact": "test@example.test", "usage_desc": "test", "duration_months": 1}
	conflict := check(t, c.call("POST", "/api/applications", a, input), 409)
	if conflict["existing_order_id"] != float64(first) {
		t.Fatal(conflict)
	}
	second := check(t, c.call("POST", "/api/applications", b, input), 201)
	if second["id"] == float64(first) {
		t.Fatal("cross-account order")
	}
	rows := qcount(s, node)
	if rows != 2 {
		t.Fatal("duplicate created", rows)
	}
}
func qcount(s *Store, node int) int64 {
	return integer(s.Read(context.Background()).one("SELECT count(*) AS n FROM applications WHERE server_id=?", node)["n"])
}
func TestDuplicateApplicationSQLite(t *testing.T) { checkDuplicateApplication(t, "") }
func TestDuplicateApplicationPostgres(t *testing.T) {
	dsn := os.Getenv("RENTAL_TEST_DB_URL")
	if dsn == "" {
		t.Skip("isolated PostgreSQL not supplied")
	}
	checkDuplicateApplication(t, dsn)
}
