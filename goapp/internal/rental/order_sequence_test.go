package rental

import (
	"context"
	"encoding/csv"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func checkExpiryQueue(t *testing.T, s *Store, c requester, admin string) {
	t.Helper()
	user := addUser(t, c, "expiry-queue-owner")
	other := addUser(t, c, "expiry-queue-other")
	node := makeServer(t, c, admin)
	ref := time.Now().UTC()
	var later, early, tie, cross, unknown, old, older int64
	s.Write(context.Background(), func(q sessionDB) {
		const created = "2002-01-02T02:00:00+00:00"
		ownerID := q.one("SELECT id FROM users WHERE username=?", "expiry-queue-owner")["id"]
		otherID := q.one("SELECT id FROM users WHERE username=?", "expiry-queue-other")["id"]
		mk := func(uid any, deadline, decided string) int64 {
			id := integer(q.one(`INSERT INTO applications(server_id,user_id,server_name,price_cents,customer_name,contact,usage_desc,duration_months,created_at,status,decided_at)
    VALUES(?,?,?,?,?,?,?,?,?,?,?) RETURNING id`, node, uid, "Expiry test", 1000, "Fixture", "fixture@example.test", "Fixture", 1, created, "Approved", decided)["id"])
			if deadline != "" {
				q.exec(`INSERT INTO renewals(application_id,months,price_cents,base_expires_at,new_expires_at,status,requested_at)
    VALUES(?,?,?,?,?,'Approved',?)`, id, 1, 1000, now(ref.Add(-48*time.Hour)), deadline, created)
			}
			return id
		}
		later = mk(ownerID, now(ref.Add(10*24*time.Hour)), created)
		early = mk(ownerID, now(ref.Add(3*24*time.Hour)), created)
		tie = mk(ownerID, now(ref.Add(3*24*time.Hour)), created)
		cross = mk(otherID, now(ref.Add(2*24*time.Hour)), created)
		older = mk(ownerID, "", now(ref.AddDate(0, -4, 0)))
		old = mk(ownerID, "", now(ref.AddDate(0, -3, 0)))
		unknown = mk(ownerID, "", "")
	})
	list := func(path, token string) []int64 {
		var ids []int64
		for _, row := range array(t, c.call("GET", path, token, nil)) {
			ids = append(ids, int64(row["id"].(float64)))
		}
		return ids
	}
	assert := func(got, want []int64) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Fatalf("ids: %v; want %v", got, want)
		}
	}
	mine := "/api/me/applications"
	ops := "/api/admin/applications?created_from=2002-01-02&created_to=2002-01-02"
	assert(list(mine+"?rental_window=due_soon", user), []int64{tie, early, later})
	assert(list(mine+"?rental_window=expired", user), []int64{older, old})
	assert(list(mine+"?rental_window=due_soon", other), []int64{cross})
	assert(list(mine, user), []int64{unknown, old, older, tie, early, later})
	assert(list(ops+"&rental_window=due_soon&limit=2", admin), []int64{cross, tie})
	assert(list(ops+"&rental_window=due_soon&limit=2&offset=2", admin), []int64{early, later})
	assert(list(ops+"&rental_window=expired", admin), []int64{older, old})
	r := c.call("GET", strings.Replace(ops, "applications?", "applications/export.csv?", 1)+"&rental_window=due_soon&limit=1", admin, nil)
	if r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(r.Body.String(), "\ufeff"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var exported []int64
	for _, row := range rows[1:] {
		n, e := strconv.ParseInt(row[0], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		exported = append(exported, n)
	}
	assert(exported, []int64{cross, tie, early, later})
	row := array(t, c.call("GET", fmt.Sprintf("%s?order_id=%d", mine, unknown), user, nil))[0]
	if row["expires_at"] != nil || row["lease_state"] != nil {
		t.Fatal("unknown expiry treated as known", row)
	}
}

func checkPendingQueue(t *testing.T, s *Store, c requester, admin string) {
	t.Helper()
	owner := addUser(t, c, "pending-fifo-owner")
	other := addUser(t, c, "pending-fifo-other")
	node := makeServer(t, c, admin)
	var ids []int64
	var secondAdmin string
	s.Write(context.Background(), func(q sessionDB) {
		ownerID := q.one("SELECT id FROM users WHERE username=?", "pending-fifo-owner")["id"]
		otherID := q.one("SELECT id FROM users WHERE username=?", "pending-fifo-other")["id"]
		q.exec("INSERT INTO users(username,password,role) SELECT ?,password,'admin' FROM users WHERE username='admin'", "pending-fifo-admin")
		for i := 0; i < 30; i++ {
			uid := ownerID
			if i%2 == 1 {
				uid = otherID
			}
			// Reverse timestamp groups, with two IDs sharing each timestamp.
			stamp := fmt.Sprintf("2003-01-02T02:%02d:00+00:00", (29-i)/2)
			id := integer(q.one(`INSERT INTO applications(server_id,user_id,server_name,price_cents,customer_name,contact,usage_desc,duration_months,created_at,status)
VALUES(?,?,?,?,?,?,?,?,?,'Pending') RETURNING id`, node, uid, "FIFO fixture", 1000, "Fixture", "fixture@example.test", "Fixture", 1, stamp)["id"])
			ids = append(ids, id)
		}
	})
	secondAdmin = login(t, c, "pending-fifo-admin")
	pending := "/api/admin/applications?status=Pending&created_from=2003-01-02&created_to=2003-01-02"
	mine := strings.Replace(pending, "/admin/", "/me/", 1)
	before := time.Now()
	var want []int64
	for i := 28; i >= 0; i -= 2 {
		want = append(want, ids[i], ids[i+1])
	}
	readIDs := func(path, token string, adminView bool) []int64 {
		t.Helper()
		var got []int64
		for _, row := range array(t, c.call("GET", path, token, nil)) {
			got = append(got, int64(row["id"].(float64)))
			wait, present := row["waiting_seconds"]
			if adminView {
				created, err := time.Parse(time.RFC3339, row["created_at"].(string))
				if err != nil || !present || wait.(float64) < before.Sub(created).Seconds()-1 || wait.(float64) > time.Since(created).Seconds()+1 {
					t.Fatal("invalid server-clock waiting time", row)
				}
			} else if present {
				t.Fatal("admin waiting metric leaked into customer response")
			}
		}
		return got
	}
	assertOrder := func(got, want []int64) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Fatalf("got %v want %v", got, want)
		}
	}
	assertOrder(readIDs(pending+"&limit=25", admin, true), want[:25])
	assertOrder(readIDs(pending+"&limit=25&offset=25", secondAdmin, true), want[25:])
	assertOrder(readIDs(pending+"&limit=100", secondAdmin, true), want)
	assertOrder(readIDs(fmt.Sprintf("%s&order_id=%d", pending, ids[3]), admin, true), []int64{ids[3]})
	var ownWant, otherWant []int64
	for i := 29; i >= 0; i-- {
		if i%2 == 0 {
			ownWant = append(ownWant, ids[i])
		} else {
			otherWant = append(otherWant, ids[i])
		}
	}
	assertOrder(readIDs(mine, owner, false), ownWant)
	assertOrder(readIDs(mine, other, false), otherWant)
	check(t, c.call("GET", pending, owner, nil), 403)
	check(t, c.call("GET", pending, "", nil), 401)
	export := strings.Replace(pending, "applications?", "applications/export.csv?", 1)
	check(t, c.call("GET", export, owner, nil), 403)
	res := c.call("GET", export+"&limit=1&offset=25", secondAdmin, nil)
	if res.Code != 200 {
		t.Fatal(res.Code, res.Body.String())
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(res.Body.String(), "\ufeff"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var got []int64
	for _, row := range rows[1:] {
		id, err := strconv.ParseInt(row[0], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, id)
	}
	assertOrder(got, want)
	// No view or export may change order state, inventory, or audit history.
	q := s.Read(context.Background())
	for _, id := range ids {
		if q.one("SELECT status FROM applications WHERE id=?", id)["status"] != "Pending" || integer(q.one("SELECT COUNT(*) AS n FROM audit_events WHERE application_id=?", id)["n"]) != 0 {
			t.Fatal("read changed order", id)
		}
	}
	if stockUsed(q, int64(node)) != 0 {
		t.Fatal("read reserved inventory")
	}
}

func TestPendingWaitSeconds(t *testing.T) {
	ref := time.Date(2026, 12, 28, 6, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		value string
		want  any
	}{
		{now(ref), int64(0)},
		{now(ref.Add(-59 * time.Second)), int64(59)},
		{now(ref.Add(-25 * time.Hour)), int64(90000)},
		{"2026-12-28T13:59:00+08:00", int64(60)},
		{"", nil}, {"invalid", nil}, {now(ref.Add(time.Second)), nil},
	} {
		if got := pendingWaitSeconds(tc.value, ref); got != tc.want {
			t.Fatalf("%q got %v want %v", tc.value, got, tc.want)
		}
	}
}
