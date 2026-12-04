package rental

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type requester struct{ h http.Handler }

func (c requester) call(method, path, token string, data any) *httptest.ResponseRecorder {
	payload, _ := json.Marshal(data)
	q := httptest.NewRequest(method, path, bytes.NewReader(payload))
	q.Header.Set("Content-Type", "application/json")
	if token != "" {
		q.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, q)
	return w
}
func check(t *testing.T, w *httptest.ResponseRecorder, status int) Bag {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status %d want %d: %s", w.Code, status, w.Body.String())
	}
	v := Bag{}
	_ = json.Unmarshal(w.Body.Bytes(), &v)
	return v
}
func array(t *testing.T, w *httptest.ResponseRecorder) []Bag {
	t.Helper()
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	out := []Bag{}
	if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
		t.Fatal(e)
	}
	return out
}

const pass = "only-a-test-password"
const secret = "test-internal-token-more-than-24"

func login(t *testing.T, c requester, user string) string {
	t.Helper()
	return str(check(t, c.call("POST", "/api/login", "", Bag{"username": user, "password": pass}), 200)["access_token"])
}
func addUser(t *testing.T, c requester, user string) string {
	t.Helper()
	check(t, c.call("POST", "/api/register", "", Bag{"username": user, "password": pass}), 201)
	return login(t, c, user)
}
func makeServer(t *testing.T, c requester, token string) int {
	t.Helper()
	b := check(t, c.call("POST", "/api/admin/servers", token, Bag{"name": "南京 A100", "cpu": "32 核", "gpu": "A100", "memory": "128GB", "bandwidth": "10 GbE", "price_monthly": "1999.95", "stock": 1, "region": "南京", "vram_gb": 80}), 201)
	return int(b["id"].(float64))
}
func submitOrder(t *testing.T, c requester, token string, server int) int {
	t.Helper()
	row := check(t, c.call("POST", "/api/applications", token, Bag{"server_id": server, "customer_name": "测试", "contact": "demo@example.test", "usage_desc": "模型训练", "duration_months": 2}), 201)
	return int(row["id"].(float64))
}
func makeStore(t *testing.T, dsn string) *Store {
	t.Helper()
	s, e := Open(dsn, filepath.Join(t.TempDir(), "rental.sqlite3"))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.DB.Close() })
	return s
}
func testSystem(t *testing.T, dsn string) {
	s := makeStore(t, dsn)
	if e := s.Init(context.Background(), "admin", pass); e != nil {
		t.Fatal(e)
	}
	service := httptest.NewServer(NewReports(s, secret))
	defer service.Close()
	c := requester{NewAPI(s, service.URL, secret)}
	replica := s
	if dsn != "" {
		replica = makeStore(t, dsn)
	}
	clone := requester{NewAPI(replica, service.URL, secret)}
	admin := login(t, c, "admin")
	check(t, c.call("GET", "/api/admin/stats", "", nil), 401)
	x := addUser(t, c, "applicant-one")
	y := addUser(t, c, "applicant-two")
	check(t, c.call("GET", "/api/admin/stats", x, nil), 403)
	sr := makeServer(t, c, admin)
	aa := submitOrder(t, c, x, sr)
	bb := submitOrder(t, c, y, sr)
	ids := []int{aa, bb}
	clients := []requester{c, clone}
	var wg sync.WaitGroup
	got := [2]int{}
	results := [2]string{}
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v := clients[i].call("PUT", fmt.Sprintf("/api/admin/applications/%d", ids[i]), admin, Bag{"status": "Approved", "assigned_info": "利用内部流程交接"})
			got[i] = v.Code
			results[i] = v.Body.String()
		}()
	}
	wg.Wait()
	winner := 0
	if got[0] == 409 && got[1] == 200 {
		winner = 1
	} else if got[0] != 200 || got[1] != 409 {
		t.Fatal("concurrent approval", got, results)
	}
	we := []string{x, y}[winner]
	other := []string{y, x}[winner]
	app := ids[winner]
	item := array(t, c.call("GET", "/api/me/applications", we, nil))[0]
	if item["status"] != "Approved" || item["expires_at"] == nil {
		t.Fatal(item)
	}
	rpth := fmt.Sprintf("/api/me/applications/%d/renewals", app)
	check(t, c.call("GET", rpth, other, nil), 404)
	rr := check(t, c.call("POST", rpth, we, Bag{"months": 2, "expected_price_cents": item["renewal_price_cents"], "expected_expiry": item["expires_at"]}), 201)
	check(t, c.call("PUT", fmt.Sprintf("/api/admin/renewals/%.0f", rr["id"]), admin, Bag{"status": "Approved"}), 200)
	after := array(t, c.call("GET", "/api/me/applications", we, nil))[0]
	if str(after["expires_at"]) <= str(item["expires_at"]) {
		t.Fatal("renewal did not extend")
	}
	csv := c.call("GET", "/api/admin/reports/summary.csv", admin, nil)
	if csv.Code != 200 || !strings.Contains(csv.Body.String(), "approved,1") {
		t.Fatal(csv.Code, csv.Body.String())
	}
	check(t, c.call("GET", "/api/admin/reports/summary.csv", we, nil), 403)
	check(t, c.call("PUT", fmt.Sprintf("/api/admin/applications/%d", app), admin, Bag{"status": "Completed"}), 200)
	if v := array(t, c.call("GET", "/api/servers", "", nil))[0]["available"]; v != float64(1) {
		t.Fatal(v)
	}
	check(t, c.call("POST", "/api/logout", we, nil), 204)
	check(t, c.call("GET", "/api/me", we, nil), 401)
}
func TestSQLiteFlow(t *testing.T) { testSystem(t, "") }
func TestPostgresFlow(t *testing.T) {
	dsn := os.Getenv("RENTAL_TEST_DB_URL")
	if dsn == "" {
		t.Skip("isolated PostgreSQL DSN not supplied")
	}
	testSystem(t, dsn)
}
func TestMigrate(t *testing.T) {
	dsn := os.Getenv("RENTAL_MIGRATE_TEST_DB_URL")
	if dsn == "" {
		t.Skip("empty PostgreSQL destination not supplied")
	}
	src := filepath.Join(t.TempDir(), "one-three.sqlite3")
	s, e := Open("", src)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Init(context.Background(), "admin", pass); e != nil {
		t.Fatal(e)
	}
	older := requester{NewAPI(s, "", "")}
	h := login(t, older, "admin")
	sr := makeServer(t, older, h)
	user := addUser(t, older, "legacy-user")
	submitOrder(t, older, user, sr)
	s.DB.Close()
	dest := makeStore(t, dsn)
	if e = dest.Init(context.Background(), "", ""); e != nil {
		t.Fatal(e)
	}
	n, e := MigrateV13(context.Background(), src, dest)
	if e != nil || n["users"] != 2 || n["applications"] != 1 {
		t.Fatal(e, n)
	}
	c := requester{NewAPI(dest, "", "")}
	check(t, c.call("GET", "/api/me", user, nil), 401)
	h = login(t, c, "admin")
	if next := makeServer(t, c, h); next <= sr {
		t.Fatal("sequence not advanced", next)
	}
	if _, e = MigrateV13(context.Background(), src, dest); e == nil {
		t.Fatal("overwrote nonempty database")
	}
	if n := len(array(t, c.call("GET", "/api/servers", "", nil))); n != 2 {
		t.Fatal(n)
	}
}
func TestLeaseDates(t *testing.T) {
	if v := leaseExpiry("2024-01-31T03:30:00+00:00", 1); v != "2024-02-29T03:30:00+00:00" {
		t.Fatal(v)
	}
	if expiry := now(time.Date(2026, 12, 4, 1, 4, 5, 0, time.UTC)); expiry != "2026-12-04T01:04:05+00:00" {
		t.Fatal(expiry)
	}
}
