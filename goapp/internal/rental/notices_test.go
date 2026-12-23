package rental

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func checkNotices(t *testing.T, s *Store, c requester, admin string) {
	t.Helper()
	customer := addUser(t, c, "notices-owner")
	another := addUser(t, c, "notices-other")
	id := makeServer(t, c, admin)
	one := submitOrder(t, c, customer, id)
	two := submitOrder(t, c, another, id)
	noticePath := "/api/me/notices"
	read := func(token string) ([]Bag, int) {
		t.Helper()
		res := c.call("GET", noticePath, token, nil)
		if res.Code != 200 {
			t.Fatal(res.Code, res.Body.String())
		}
		for _, field := range []string{"private-marker", "assigned_info", "actor", "demo@example.test", "reason", "note", "customer_name"} {
			if strings.Contains(res.Body.String(), field) {
				t.Fatal("notice leaked unrelated data", field)
			}
		}
		var out struct {
			Items  []Bag `json:"items"`
			Unread int   `json:"unread"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out.Items, out.Unread
	}
	check(t, c.call("GET", noticePath, "", nil), 401)
	check(t, c.call("GET", noticePath, admin, nil), 403)
	if rows, unread := read(customer); len(rows) != 0 || unread != 0 {
		t.Fatal("pending applications should not notify", rows)
	}
	check(t, c.call("PUT", fmt.Sprintf("/api/admin/applications/%d", one), admin, Bag{"status": "Approved", "assigned_info": "private-marker: handoff"}), 200)
	check(t, c.call("PUT", fmt.Sprintf("/api/admin/applications/%d", two), admin, Bag{"status": "Rejected", "reason": "private-marker: rejection"}), 200)
	items, unread := read(customer)
	if len(items) != 1 || unread != 1 || items[0]["status"] != "Approved" || items[0]["application_id"] != float64(one) {
		t.Fatal(items, unread)
	}
	path := fmt.Sprintf("%s/order/%.0f/read", noticePath, items[0]["event_id"])
	check(t, c.call("POST", path, another, nil), 404)
	check(t, c.call("POST", path, admin, nil), 403)
	for i := 0; i < 2; i++ {
		check(t, c.call("POST", path, customer, nil), 204)
	}
	rows, unread := read(login(t, c, "notices-owner"))
	if len(rows) != 1 || unread != 0 || rows[0]["read_at"] == "" {
		t.Fatal("acknowledgement not preserved", rows, unread)
	}
	others, unread := read(another)
	if len(others) != 1 || unread != 1 || others[0]["status"] != "Rejected" || others[0]["application_id"] != float64(two) {
		t.Fatal(others, unread)
	}
	row := entryByID(t, array(t, c.call("GET", "/api/me/applications", customer, nil)), one)
	renewal := check(t, c.call("POST", fmt.Sprintf("/api/me/applications/%d/renewals", one), customer,
		Bag{"months": 2, "expected_expiry": row["expires_at"], "expected_price_cents": row["renewal_price_cents"], "note": "private-marker: renewal"}), 201)
	check(t, c.call("PUT", fmt.Sprintf("/api/admin/renewals/%.0f", renewal["id"]), admin, Bag{"status": "Approved"}), 200)
	rows, unread = read(customer)
	if len(rows) != 2 || unread != 1 {
		t.Fatal(rows, unread)
	}
	for _, n := range rows {
		if n["source"] == "renewal" && (n["status"] != "Approved" || n["read_at"] != "" || n["event_id"] != renewal["id"]) {
			t.Fatal(n)
		}
	}
	for replay := 0; replay < 2; replay++ {
		rt, cnt := read(customer)
		if len(rt) != 2 || cnt != 1 {
			t.Fatal("read should not create events", rt)
		}
	}

	// Exact keys, not a time range: a newly arrived renewal stays unread.
	batch := noticePath + "/read-batch"
	orderKey := Bag{"source": "order", "event_id": items[0]["event_id"]}
	renewalKey := Bag{"source": "renewal", "event_id": renewal["id"]}
	otherKey := Bag{"source": "order", "event_id": others[0]["event_id"]}
	request := func(keys ...Bag) Bag { return Bag{"items": keys} }
	check(t, c.call("POST", batch, "", request(orderKey)), 401)
	check(t, c.call("POST", batch, admin, request(orderKey)), 403)
	check(t, c.call("POST", batch, customer, request()), 422)
	check(t, c.call("POST", batch, customer, request(Bag{"source": "unknown", "event_id": 1})), 422)
	check(t, c.call("POST", batch, customer, request(Bag{"source": "order", "event_id": 0})), 422)
	check(t, c.call("POST", batch, customer, request(make([]Bag, 51)...)), 422)
	check(t, c.call("POST", batch, customer, request(orderKey)), 204)
	if _, cnt := read(customer); cnt != 1 {
		t.Fatal("new decision was marked accidentally")
	}
	check(t, c.call("POST", batch, customer, request(renewalKey, otherKey)), 404)
	check(t, c.call("POST", batch, customer, request(renewalKey, Bag{"source": "renewal", "event_id": int64(1 << 40)})), 404)
	if _, cnt := read(customer); cnt != 1 {
		t.Fatal("failed batch partially committed")
	}
	if _, cnt := read(another); cnt != 1 {
		t.Fatal("other customer changed")
	}
	check(t, c.call("POST", batch, customer, request(orderKey, renewalKey, renewalKey)), 204)
	done, cnt := read(customer)
	if cnt != 0 {
		t.Fatal(done)
	}
	check(t, c.call("POST", batch, customer, request(renewalKey)), 204)
	again, cnt := read(customer)
	if cnt != 0 || again[0]["read_at"] != done[0]["read_at"] {
		t.Fatal("ack replay changed timestamp")
	}
	old := now(time.Now().Add(-31 * 24 * time.Hour))
	s.Write(context.Background(), func(q sessionDB) {
		q.exec("UPDATE audit_events SET created_at=? WHERE application_id=?", old, two)
	})
	if rt, cnt := read(another); len(rt) != 0 || cnt != 0 {
		t.Fatal("period should exclude events older than 30 days", rt)
	}
	check(t, c.call("POST", fmt.Sprintf("%s/order/%.0f/read", noticePath, others[0]["event_id"]), another, nil), 404)
}
