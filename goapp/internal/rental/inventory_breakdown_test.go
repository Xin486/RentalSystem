package rental

import (
	"context"
	"fmt"
	"os"
	"testing"
)

func checkInventoryBreakdown(t *testing.T, dsn string) {
	s := makeStore(t, dsn)
	if err := s.Init(context.Background(), "admin", pass); err != nil {
		t.Fatal(err)
	}
	c := requester{NewAPI(s, "", "")}
	admin := login(t, c, "admin")
	node := makeServer(t, c, admin)
	a := addUser(t, c, "breakdown-a")
	b := addUser(t, c, "breakdown-b")
	first := submitOrder(t, c, a, node)
	submitOrder(t, c, b, node)
	check(t, c.call("PUT", fmt.Sprintf("/api/admin/applications/%d", first), admin, Bag{"status": "Approved", "assigned_info": "test"}), 200)
	read := func(path, token string) Bag {
		for _, r := range array(t, c.call("GET", path, token, nil)) {
			if r["id"] == float64(node) {
				return r
			}
		}
		t.Fatal("node missing")
		return nil
	}
	row := read("/api/admin/servers", admin)
	if row["occupied"] != float64(1) || row["pending_requests"] != float64(1) || row["available"] != float64(0) {
		t.Fatal(row)
	}
	public := read("/api/servers", "")
	for _, key := range []string{"occupied", "pending_requests"} {
		if _, ok := public[key]; ok {
			t.Fatal("private aggregate exposed", key)
		}
	}
	check(t, c.call("GET", "/api/admin/servers", a, nil), 403)
	check(t, c.call("GET", "/api/admin/servers", "", nil), 401)
	// Reading the breakdown cannot reserve or release anything.
	if stockUsed(s.Read(context.Background()), node) != 1 {
		t.Fatal("read changed inventory")
	}
}
func TestInventoryBreakdownSQLite(t *testing.T) { checkInventoryBreakdown(t, "") }
func TestInventoryBreakdownPostgres(t *testing.T) {
	dsn := os.Getenv("RENTAL_TEST_DB_URL")
	if dsn == "" {
		t.Skip("isolated PostgreSQL not supplied")
	}
	checkInventoryBreakdown(t, dsn)
}
