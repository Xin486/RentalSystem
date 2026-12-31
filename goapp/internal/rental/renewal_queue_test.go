package rental

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"
)

func checkRenewalQueue(t *testing.T, s *Store, c requester, admin string) {
	t.Helper()
	owner := addUser(t, c, "renewal-priority-owner")
	other := addUser(t, c, "renewal-priority-other")
	server := makeServer(t, c, admin)
	ref := time.Now().UTC().Truncate(time.Second)
	type fixture struct {
		id, app, history         int64
		expiry, state, requested string
	}
	var seeds []fixture
	s.Write(context.Background(), func(q sessionDB) {
		q.exec("INSERT INTO users(username,password,role) SELECT ?,password,'admin' FROM users WHERE username='admin'", "renewal-priority-admin")
		u := q.one("SELECT id FROM users WHERE username=?", "renewal-priority-owner")["id"]
		otherID := q.one("SELECT id FROM users WHERE username=?", "renewal-priority-other")["id"]
		for i := 0; i < 30; i++ {
			who := u
			if i%2 == 1 {
				who = otherID
			}
			// Insertion opposes actual expiry and request-time ordering. The
			// locked base date is intentionally not the current expiry.
			until := now(ref.Add(time.Duration(55-(i/3)*8) * 24 * time.Hour))
			request := now(ref.Add(-time.Duration(i%3/2+2) * time.Hour))
			state := "active"
			if until <= now(ref) {
				state = "expired"
			} else if until <= now(ref.Add(30*24*time.Hour)) {
				state = "due_soon"
			}
			if i == 0 {
				until = ""
				state = ""
			}
			if i == 1 {
				until = "2026-02-30T12:00:00+00:00"
				state = ""
			}
			if i == 2 {
				request = now(ref.Add(time.Hour))
			}
			decided := now(ref.AddDate(0, -3, 0))
			if i == 0 {
				decided = ""
			}
			app := integer(q.one(`INSERT INTO applications(server_id,user_id,server_name,price_cents,customer_name,contact,usage_desc,duration_months,created_at,status,decided_at)
    VALUES(?,?,?,?,?,?,?,?,?,?,?) RETURNING id`, server, who, "Renewal priority test", 1000, "Fixture", "fixture@example.test", "Fixture", 1, now(ref.AddDate(0, -4, 0)), "Approved", decided)["id"])
			var history int64
			if until != "" {
				history = integer(q.one(`INSERT INTO renewals(application_id,months,price_cents,base_expires_at,new_expires_at,status,requested_at)
      VALUES(?,?,?,?,?,'Approved',?) RETURNING id`, app, 1, 1000, now(ref.AddDate(0, -2, 0)), until, now(ref.AddDate(0, -2, 0)))["id"])
			}
			id := integer(q.one(`INSERT INTO renewals(application_id,months,price_cents,base_expires_at,requested_at)
      VALUES(?,?,?,?,?) RETURNING id`, app, 2, 1000, now(ref.AddDate(0, 0, -1)), request)["id"])
			if state == "" {
				until = ""
			}
			seeds = append(seeds, fixture{id, app, history, until, state, request})
		}
	})
	t.Cleanup(func() {
		s.Write(context.Background(), func(q sessionDB) {
			for _, f := range seeds {
				q.exec("DELETE FROM renewals WHERE application_id=?", f.app)
				q.exec("DELETE FROM applications WHERE id=?", f.app)
			}
		})
	})
	// One original order has more than a page of historical requests.
	s.Write(context.Background(), func(q sessionDB) {
		for i := 0; i < 28; i++ {
			q.exec("INSERT INTO renewals(application_id,months,price_cents,base_expires_at,requested_at,status) VALUES(?,1,1000,?,?,'Cancelled')", seeds[2].app, now(ref), now(ref))
		}
	})
	second := login(t, c, "renewal-priority-admin")
	// Stable pending priority across pages, known dates first, then request
	// time and renewal ID. Historical and customer ordering remain unchanged.
	want := slices.Clone(seeds)
	slices.SortFunc(want, func(a, b fixture) int {
		if a.expiry == "" && b.expiry != "" {
			return 1
		}
		if b.expiry == "" && a.expiry != "" {
			return -1
		}
		if a.expiry < b.expiry {
			return -1
		}
		if a.expiry > b.expiry {
			return 1
		}
		if a.requested < b.requested {
			return -1
		}
		if a.requested > b.requested {
			return 1
		}
		if a.id < b.id {
			return -1
		}
		if a.id > b.id {
			return 1
		}
		return 0
	})
	byID := map[int64]fixture{}
	for _, f := range seeds {
		byID[f.id] = f
	}
	path := "/api/admin/renewals?status=Pending"
	q := s.Read(context.Background())
	before := q.all("SELECT * FROM renewals ORDER BY id")
	stock := q.one("SELECT stock FROM servers WHERE id=?", server)
	for _, token := range []string{admin, second} {
		var got []int64
		for off := 0; ; off += 25 {
			rows := array(t, c.call("GET", fmt.Sprintf("%s&limit=25&offset=%d", path, off), token, nil))
			for _, row := range rows {
				id := int64(row["id"].(float64))
				f, yes := byID[id]
				if !yes {
					continue
				}
				got = append(got, id)
				if str(row["current_expires_at"]) != f.expiry || str(row["current_lease_state"]) != f.state {
					t.Fatalf("bad expiry/state on %d: %v want %v/%v", id, row, f.expiry, f.state)
				}
				if f.expiry == "" && (row["current_expires_at"] != nil || row["current_lease_state"] != nil) {
					t.Fatal("unknown not null", row)
				}
				if f.requested > now(ref) {
					if row["waiting_seconds"] != nil {
						t.Fatal("future wait", row)
					}
				} else {
					n, ok := row["waiting_seconds"].(float64)
					if !ok || n < 7200 || n > 10860 {
						t.Fatal("waiting time not server measured", row)
					}
				}
				if row["base_expires_at"] != now(ref.AddDate(0, 0, -1)) || row["quoted_total"] != "20.00" {
					t.Fatal("locked quote changed", row)
				}
				detail := check(t, c.call("GET", fmt.Sprintf("/api/admin/renewals/%d", id), token, nil), 200)
				for _, k := range []string{"current_expires_at", "current_lease_state", "base_expires_at", "quoted_total", "requested_at"} {
					if detail[k] != row[k] {
						t.Fatal("detail differs", k, row, detail)
					}
				}
			}
			if len(rows) < 25 {
				break
			}
		}
		var expected []int64
		for _, f := range want {
			expected = append(expected, f.id)
		}
		if !slices.Equal(got, expected) {
			t.Fatalf("priority got %v want %v", got, expected)
		}
	}
	for _, token := range []string{"", owner, other} {
		status := 403
		if token == "" {
			status = 401
		}
		check(t, c.call("GET", path, token, nil), status)
		check(t, c.call("GET", fmt.Sprintf("/api/admin/renewals/%d", seeds[0].id), token, nil), status)
	}
	rows := array(t, c.call("GET", fmt.Sprintf("/api/me/applications/%d/renewals?offset=28", seeds[2].app), owner, nil))
	if len(rows) != 2 || rows[0]["id"] != float64(seeds[2].id) || rows[1]["id"] != float64(seeds[2].history) {
		t.Fatal("customer history sequence", rows)
	}
	for _, r := range rows {
		if _, ok := r["waiting_seconds"]; ok {
			t.Fatal("admin metadata leak", r)
		}
	}
	check(t, c.call("GET", fmt.Sprintf("/api/me/applications/%d/renewals", seeds[2].app), other, nil), 404)
	// Exact lookup includes all statuses, with stable pagination and no writes.
	for _, token := range []string{admin, second} {
		path := fmt.Sprintf("/api/admin/renewals?application_id=%d", seeds[2].app)
		first := array(t, c.call("GET", path+"&limit=25", token, nil))
		next := array(t, c.call("GET", path+"&limit=25&offset=25", token, nil))
		if len(first) != 25 || len(next) != 5 {
			t.Fatal("lookup pagination", len(first), len(next))
		}
		seen := map[any]bool{}
		for _, row := range append(first, next...) {
			if row["application_id"] != float64(seeds[2].app) || seen[row["id"]] {
				t.Fatal("wrong or duplicate lookup", row)
			}
			seen[row["id"]] = true
		}
		if !seen[float64(seeds[2].id)] || !seen[float64(seeds[2].history)] {
			t.Fatal("cross-status results missing")
		}
		one := array(t, c.call("GET", fmt.Sprintf("/api/admin/renewals?renewal_id=%d", seeds[2].id), token, nil))
		if len(one) != 1 || one[0]["id"] != float64(seeds[2].id) {
			t.Fatal("renewal lookup", one)
		}
		empty := array(t, c.call("GET", "/api/admin/renewals?renewal_id=9223372036854775807", token, nil))
		if len(empty) != 0 {
			t.Fatal("unexpected match")
		}
		for _, query := range []string{"application_id=0", "renewal_id=-1", "renewal_id=abc", "renewal_id=9223372036854775808", "renewal_id=1&renewal_id=2", "application_id=1&renewal_id=2", "renewal_id=1&status=Pending", "application_id="} {
			check(t, c.call("GET", "/api/admin/renewals?"+query, token, nil), 422)
		}
	}
	for _, token := range []string{"", owner, other} {
		status := 403
		if token == "" {
			status = 401
		}
		check(t, c.call("GET", fmt.Sprintf("/api/admin/renewals?application_id=%d", seeds[2].app), token, nil), status)
		check(t, c.call("GET", fmt.Sprintf("/api/admin/renewals?renewal_id=%d", seeds[2].id), token, nil), status)
	}
	var prior int64 = 1 << 62
	for _, r := range array(t, c.call("GET", "/api/admin/renewals?status=Approved&limit=100", admin, nil)) {
		if id := int64(r["id"].(float64)); id >= prior {
			t.Fatal("history order")
		} else {
			prior = id
		}
		if _, ok := r["waiting_seconds"]; ok {
			t.Fatal("historical wait leaked", r)
		}
	}
	if !reflect.DeepEqual(before, q.all("SELECT * FROM renewals ORDER BY id")) || !reflect.DeepEqual(stock, q.one("SELECT stock FROM servers WHERE id=?", server)) {
		t.Fatal("read mutated renewal or stock")
	}
}
