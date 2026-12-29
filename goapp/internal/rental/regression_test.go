package rental

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func regressions(t *testing.T, dsn string) {
	s := makeStore(t, dsn)
	if e := s.Init(context.Background(), "admin", pass); e != nil {
		t.Fatal(e)
	}
	c := requester{NewAPI(s, "", "")}
	admin := login(t, c, "admin")
	t.Run("unified-timeline", func(t *testing.T) { checkTimeline(t, s, c, admin) })
	t.Run("customer-notices", func(t *testing.T) { checkNotices(t, s, c, admin) })
	t.Run("order-hardware-snapshot", func(t *testing.T) { checkOrderHardware(t, s, c, admin) })
	t.Run("admin-order-csv", func(t *testing.T) { checkOrderExport(t, s, c, admin) })
	t.Run("expiry-queue-order", func(t *testing.T) { checkExpiryQueue(t, s, requester{NewAPI(s, "", "")}, admin) })
	t.Run("renewal-priority", func(t *testing.T) { checkRenewalQueue(t, s, requester{NewAPI(s, "", "")}, admin) })
	t.Run("pending-queue-fifo", func(t *testing.T) { checkPendingQueue(t, s, requester{NewAPI(s, "", "")}, admin) })
	t.Run("handover-private-key-guard", func(t *testing.T) {
		c := requester{NewAPI(s, "", "")}
		u := addUser(t, c, "regression-handover")
		server := makeServer(t, c, admin)
		n := submitOrder(t, c, u, server)
		route := fmt.Sprintf("/api/admin/applications/%d", n)
		for _, format := range []string{"OPENSSH", "RSA", "ENCRYPTED", ""} {
			label := "PRIVATE KEY"
			if format != "" {
				label = format + " " + label
			}
			info := "Test fixture only: -----BEGIN " + label + "-----"
			res := c.call("PUT", route, admin, Bag{"status": "Approved", "assigned_info": info})
			check(t, res, 422)
			if strings.Contains(res.Body.String(), info) {
				t.Fatal("rejected input echoed")
			}
		}
		q := s.Read(context.Background())
		row := q.one("SELECT status,assigned_info FROM applications WHERE id=?", n)
		if row["status"] != "Pending" || str(row["assigned_info"]) != "" || stockUsed(q, int64(server)) != 0 {
			t.Fatal("rejected delivery changed the order or stock")
		}
		if integer(q.one("SELECT COUNT(*) AS n FROM audit_events WHERE application_id=? AND to_status='Approved'", n)["n"]) != 0 {
			t.Fatal("rejected delivery wrote a successful audit event")
		}
		check(t, c.call("PUT", route, admin, Bag{"status": "Approved", "assigned_info": "Node N01; share via the approved channel."}), 200)
	})
	t.Run("account-password-sessions", func(t *testing.T) {
		u := addUser(t, c, "regression-account")
		oldSession := login(t, c, "REGRESSION-ACCOUNT")
		check(t, c.call("POST", "/api/register", "", Bag{"username": "REGRESSION-ACCOUNT", "password": pass}), 409)
		check(t, c.call("POST", "/api/login", "", Bag{"username": "regression-account", "password": "not-the-password"}), 401)
		check(t, c.call("PUT", "/api/me/password", u, Bag{"old_password": "wrong", "new_password": "new-test-pwd-2026"}), 400)
		check(t, c.call("PUT", "/api/me/password", u, Bag{"old_password": pass, "new_password": "new-test-pwd-2026"}), 200)
		for _, h := range []string{u, oldSession} {
			check(t, c.call("GET", "/api/me", h, nil), 401)
		}
		check(t, c.call("POST", "/api/login", "", Bag{"username": "regression-account", "password": pass}), 401)
		nw := check(t, c.call("POST", "/api/login", "", Bag{"username": "regression-account", "password": "new-test-pwd-2026"}), 200)
		check(t, c.call("POST", "/api/logout", str(nw["access_token"]), nil), 204)
		check(t, c.call("GET", "/api/me", str(nw["access_token"]), nil), 401)
	})
	t.Run("settings-catalog-stock", func(t *testing.T) {
		u := addUser(t, c, "regression-catalog")
		route := "/api/admin/settings"
		patch := Bag{"platform_name": "回归算力平台", "contact_info": "demo@example.test", "company_intro": "验收"}
		check(t, c.call("PUT", route, u, patch), 403)
		check(t, c.call("PUT", route, admin, patch), 200)
		if check(t, c.call("GET", "/api/settings", "", nil), 200)["platform_name"] != "回归算力平台" {
			t.Fatal("not persisted")
		}
		n := makeServer(t, c, admin)
		p := fmt.Sprintf("/api/admin/servers/%d", n)
		updated := Bag{"name": "已改价 A100", "cpu": "32C", "gpu": "A100", "memory": "128GB", "bandwidth": "10 GbE", "price_monthly": "2500", "stock": 2, "region": "苏州", "vram_gb": 80, "gpu_count": 2, "storage": "2 TB NVMe"}
		check(t, c.call("PUT", p, admin, updated), 200)
		if row := entryByID(t, array(t, c.call("GET", "/api/admin/servers", admin, nil)), n); row["region"] != "苏州" || row["price_monthly"] != "2500.00" {
			t.Fatal(row)
		}
		one := submitOrder(t, c, u, n)
		check(t, c.call("PUT", fmt.Sprintf("/api/admin/applications/%d", one), admin, Bag{"status": "Approved", "assigned_info": "验收交接"}), 200)
		two := submitOrder(t, c, u, n)
		check(t, c.call("PUT", fmt.Sprintf("/api/admin/applications/%d", two), admin, Bag{"status": "Approved", "assigned_info": "验收交接"}), 200)
		updated["stock"] = 1
		check(t, c.call("PUT", p, admin, updated), 409)
		check(t, c.call("PUT", p+"/availability?active=false", admin, nil), 200)
		for _, s := range array(t, c.call("GET", "/api/servers", "", nil)) {
			if s["id"] == float64(n) {
				t.Fatal("archived node still public")
			}
		}
		if entryByID(t, array(t, c.call("GET", "/api/me/applications", u, nil)), one)["server_name"] != "已改价 A100" {
			t.Fatal("historical name lost")
		}
		check(t, c.call("PUT", p+"/availability?active=true", admin, nil), 200)
		entryByID(t, array(t, c.call("GET", "/api/servers", "", nil)), n)
	})
	t.Run("form-cancel-rejection-and-pagination", func(t *testing.T) {
		u := addUser(t, c, "regression-orders")
		v := addUser(t, c, "regression-other")
		n := makeServer(t, c, admin)
		for _, payload := range []Bag{
			{"server_id": n, "customer_name": "示例", "contact": "demo@example.test", "usage_desc": "测试", "duration_months": 1.5},
			{"server_id": n, "customer_name": " ", "contact": "demo@example.test", "usage_desc": "测试", "duration_months": 1},
			{"server_id": n, "customer_name": "示例", "contact": "", "usage_desc": "测试", "duration_months": 1},
		} {
			check(t, c.call("POST", "/api/applications", u, payload), 422)
		}
		one := submitOrder(t, c, u, n)
		path := fmt.Sprintf("/api/me/applications/%d/cancel", one)
		check(t, c.call("POST", path, v, nil), 404)
		check(t, c.call("POST", path, u, nil), 200)
		check(t, c.call("POST", path, u, nil), 409)
		two := submitOrder(t, c, u, n)
		p := fmt.Sprintf("/api/admin/applications/%d", two)
		check(t, c.call("PUT", p, admin, Bag{"status": "Rejected"}), 422)
		check(t, c.call("PUT", p, admin, Bag{"status": "Rejected", "reason": "验收拒绝原因"}), 200)
		history := array(t, c.call("GET", p+"/history", admin, nil))
		if len(history) != 1 || history[0]["to_status"] != "Rejected" {
			t.Fatal(history)
		}
		check(t, c.call("GET", p+"/history", u, nil), 403)
		current := array(t, c.call("GET", "/api/me/applications?status=Rejected&limit=1", u, nil))
		if len(current) != 1 || current[0]["reason"] != "验收拒绝原因" {
			t.Fatal(current)
		}
		if len(array(t, c.call("GET", "/api/me/applications?limit=1&offset=2", u, nil))) != 0 {
			t.Fatal("pagination incorrect")
		}
		if len(array(t, c.call("GET", "/api/me/applications", v, nil))) != 0 {
			t.Fatal("cross-account records")
		}
	})
	t.Run("renewal-quotes-and-withdrawal", func(t *testing.T) {
		u := addUser(t, c, "regression-renewal")
		n := makeServer(t, c, admin)
		one := submitOrder(t, c, u, n)
		path := fmt.Sprintf("/api/admin/applications/%d", one)
		check(t, c.call("PUT", path, admin, Bag{"status": "Approved", "assigned_info": "验收交接"}), 200)
		row := entryByID(t, array(t, c.call("GET", "/api/me/applications", u, nil)), one)
		p := fmt.Sprintf("/api/me/applications/%d/renewals", one)
		check(t, c.call("POST", p, u, Bag{"months": 2, "expected_price_cents": 1, "expected_expiry": row["expires_at"]}), 409)
		quote := Bag{"months": 2, "expected_price_cents": row["renewal_price_cents"], "expected_expiry": row["expires_at"]}
		r := check(t, c.call("POST", p, u, quote), 201)
		check(t, c.call("POST", p, u, quote), 409)
		check(t, c.call("PUT", path, admin, Bag{"status": "Completed"}), 409)
		check(t, c.call("POST", fmt.Sprintf("/api/me/renewals/%.0f/cancel", r["id"]), u, nil), 200)
		r = check(t, c.call("POST", p, u, quote), 201)
		decision := fmt.Sprintf("/api/admin/renewals/%.0f", r["id"])
		check(t, c.call("GET", decision, "", nil), 401)
		check(t, c.call("GET", decision, u, nil), 403)
		check(t, c.call("GET", "/api/admin/renewals/999999999", admin, nil), 404)
		s.Write(context.Background(), func(q sessionDB) {
			for i := 0; i < 26; i++ {
				clone := q.one(`INSERT INTO applications(server_id,user_id,server_name,price_cents,customer_name,contact,usage_desc,duration_months,status,created_at,decided_at)
				 SELECT server_id,user_id,server_name,price_cents,customer_name,contact,usage_desc,duration_months,status,created_at,decided_at
				 FROM applications WHERE id=? RETURNING id`, one)
				q.exec("INSERT INTO renewals(application_id,months,price_cents,base_expires_at,requested_at) VALUES(?,?,?,?,?)", clone["id"], 1, row["renewal_price_cents"], row["expires_at"], row["expires_at"])
			}
		})
		first := array(t, c.call("GET", "/api/admin/renewals?limit=25", admin, nil))
		if len(first) != 25 || first[len(first)-1]["id"].(float64) <= r["id"].(float64) {
			t.Fatal("expected renewal outside first page")
		}
		exact := check(t, c.call("GET", decision, admin, nil), 200)
		if exact["id"] != r["id"] || exact["status"] != "Pending" || exact["quoted_total"] == "" {
			t.Fatal(exact)
		}
		check(t, c.call("PUT", decision, admin, Bag{"status": "Rejected"}), 422)
		check(t, c.call("PUT", decision, admin, Bag{"status": "Rejected", "reason": "验收拒绝"}), 200)
		check(t, c.call("PUT", decision, admin, Bag{"status": "Approved"}), 409)
		if v := check(t, c.call("GET", decision, admin, nil), 200); v["status"] != "Rejected" || v["reason"] != "验收拒绝" {
			t.Fatal(v)
		}
		records := array(t, c.call("GET", p, u, nil))
		if len(records) != 2 || records[0]["status"] != "Rejected" || records[1]["status"] != "Cancelled" {
			t.Fatal(records)
		}
		check(t, c.call("PUT", path, admin, Bag{"status": "Completed"}), 200)
		check(t, c.call("POST", p, u, quote), 409)
	})
	t.Run("report-service-failure-and-secret", func(t *testing.T) {
		service := httptest.NewServer(NewReports(s, secret))
		defer service.Close()
		response, err := http.Get(service.URL + "/internal/stats")
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != 403 {
			t.Fatal(response.StatusCode)
		}
		var down atomic.Bool
		var payload atomic.Value
		payload.Store("")
		down.Store(true)
		realReports := NewReports(s, secret)
		toggle := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if down.Load() {
				http.Error(w, "offline", 503)
				return
			}
			if body := payload.Load().(string); body != "" {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, body)
				return
			}
			realReports.ServeHTTP(w, r)
		}))
		defer toggle.Close()
		a := requester{NewAPI(s, toggle.URL, secret)}
		res := a.call("GET", "/api/admin/stats", admin, nil)
		v := check(t, res, 200)
		if v["total"] == nil || res.Header().Get("X-Rental-Report-Source") != "fallback" {
			t.Fatal("fallback dashboard unavailable or incorrectly identified")
		}
		check(t, a.call("GET", "/api/admin/reports/summary.csv", admin, nil), 503)
		// With no configured service, the same numeric API remains available.
		res = c.call("GET", "/api/admin/stats", admin, nil)
		check(t, res, 200)
		if res.Header().Get("X-Rental-Report-Source") != "unconfigured" {
			t.Fatal("missing unconfigured source")
		}
		// HTTP 200 alone does not mean the upstream report is valid.
		down.Store(false)
		const zeros = `{"total":0,"pending":0,"approved":0,"rejected":0,"cancelled":0,"completed":0,"due_soon":0,"expired":0,"pending_renewals":0}`
		for _, tc := range []struct{ name, body string }{
			{"null", strings.Replace(zeros, `"total":0`, `"total":null`, 1)},
			{"negative", strings.Replace(zeros, `"total":0`, `"total":-1`, 1)},
			{"missing", strings.Replace(zeros, `"total":0,`, "", 1)},
			{"string", strings.Replace(zeros, `"total":0`, `"total":"0"`, 1)},
			{"fraction", strings.Replace(zeros, `"total":0`, `"total":1.5`, 1)},
			{"overflow", strings.Replace(zeros, `"total":0`, `"total":9223372036854775808`, 1)},
			{"trailing-json", zeros + "{}"},
			{"oversized", zeros + strings.Repeat(" ", 8192)},
		} {
			t.Run(tc.name, func(t *testing.T) {
				payload.Store(tc.body)
				res := a.call("GET", "/api/admin/stats", admin, nil)
				got := check(t, res, 200)
				if res.Header().Get("X-Rental-Report-Source") != "fallback" {
					t.Fatal("invalid upstream response treated as healthy:", res.Body.String())
				}
				for _, key := range reportKeys {
					if got[key] != v[key] {
						t.Fatalf("fallback %s = %v, want %v", key, got[key], v[key])
					}
				}
				csv := a.call("GET", "/api/admin/reports/summary.csv", admin, nil)
				check(t, csv, 503)
				if csv.Header().Get("Content-Disposition") != "" {
					t.Fatal("invalid report returned a downloadable CSV")
				}
			})
		}
		payload.Store(zeros)
		res = a.call("GET", "/api/admin/stats", admin, nil)
		zeroStats := check(t, res, 200)
		if res.Header().Get("X-Rental-Report-Source") != "reports" {
			t.Fatal("valid all-zero report rejected")
		}
		for _, key := range reportKeys {
			if zeroStats[key] != float64(0) {
				t.Fatalf("expected numeric zero for %s: %v", key, zeroStats[key])
			}
		}
		zeroCSV := a.call("GET", "/api/admin/reports/summary.csv", admin, nil)
		check(t, zeroCSV, 200)
		for _, key := range reportKeys {
			if !strings.Contains(zeroCSV.Body.String(), key+",0\n") {
				t.Fatalf("valid zero not exported: %s", key)
			}
		}
		// Reconnect the exact same API instance to its read-only service.
		payload.Store("")
		res = a.call("GET", "/api/admin/stats", admin, nil)
		got := check(t, res, 200)
		if res.Header().Get("X-Rental-Report-Source") != "reports" || got["total"] != v["total"] {
			t.Fatal("recovered report mismatch", got)
		}
		check(t, a.call("GET", "/api/admin/reports/summary.csv", admin, nil), 200)
		user := addUser(t, a, "report-isolation")
		for _, token := range []string{"", user} {
			code := 401
			if token != "" {
				code = 403
			}
			res = a.call("GET", "/api/admin/stats", token, nil)
			check(t, res, code)
			if res.Header().Get("X-Rental-Report-Source") != "" {
				t.Fatal("anonymous/customer source disclosure")
			}
			check(t, a.call("GET", "/api/admin/reports/summary.csv", token, nil), code)
		}
	})
	t.Run("application-clock-filters", func(t *testing.T) {
		// seed isolated orders through the normal API; backdate in this disposable database only.
		u := addUser(t, c, "regression-deadline")
		machine := makeServer(t, c, admin)
		one := submitOrder(t, c, u, machine)
		p := fmt.Sprintf("/api/admin/applications/%d", one)
		check(t, c.call("PUT", p, admin, Bag{"status": "Approved", "assigned_info": "演示"}), 200)
		s.Write(context.Background(), func(q sessionDB) {
			q.exec("UPDATE applications SET decided_at=? WHERE id=?", now(time.Now().Add(-100*24*time.Hour)), one)
		})
		expired := array(t, c.call("GET", "/api/me/applications?rental_window=expired", u, nil))
		if len(expired) != 1 || expired[0]["lease_state"] != "expired" {
			t.Fatal(expired)
		}
		if entryByID(t, array(t, c.call("GET", "/api/servers", "", nil)), machine)["available"] != float64(0) {
			t.Fatal("expiry freed stock")
		}
	})
}

func entryByID(t *testing.T, rows []Bag, id int) Bag {
	t.Helper()
	for _, row := range rows {
		if row["id"] == float64(id) {
			return row
		}
	}
	t.Fatalf("record %d not found", id)
	return nil
}

func TestFullRegressionSQLite(t *testing.T) { regressions(t, "") }
func TestFullRegressionPostgres(t *testing.T) {
	dsn := os.Getenv("RENTAL_TEST_DB_URL")
	if dsn == "" {
		t.Skip("isolated PostgreSQL DSN not supplied")
	}
	regressions(t, dsn)
}
