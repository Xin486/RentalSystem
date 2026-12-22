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
