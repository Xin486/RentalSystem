package rental

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

type timelineFixturePage struct {
	Events []Bag `json:"events"`
	More   bool  `json:"has_more"`
}

func checkTimeline(t *testing.T, s *Store, c requester, admin string) {
	t.Helper()
	owner := addUser(t, c, "timeline-owner")
	other := addUser(t, c, "timeline-other")
	n := makeServer(t, c, admin)
	app := submitOrder(t, c, owner, n)
	root := fmt.Sprintf("/api/me/applications/%d", app)
	ops := fmt.Sprintf("/api/admin/applications/%d", app)
	mine := root + "/timeline"
	theirs := ops + "/timeline"
	read := func(p, token string) timelineFixturePage {
		t.Helper()
		r := c.call("GET", p, token, nil)
		check(t, r, 200)
		var data timelineFixturePage
		if e := json.Unmarshal(r.Body.Bytes(), &data); e != nil {
			t.Fatal(e)
		}
		return data
	}
	expect := func(list []Bag, values ...string) {
		t.Helper()
		var got []string
		for _, e := range list {
			got = append(got, str(e["kind"])+":"+str(e["status"]))
		}
		if strings.Join(got, ",") != strings.Join(values, ",") {
			t.Fatalf("timeline = %v, want %v", got, values)
		}
	}
	check(t, c.call("GET", mine, "", nil), 401)
	check(t, c.call("GET", mine, other, nil), 404)
	check(t, c.call("GET", theirs, owner, nil), 403)
	check(t, c.call("GET", "/api/admin/applications/999999999/timeline", admin, nil), 404)
	check(t, c.call("GET", mine+"?limit=51", owner, nil), 422)
	expect(read(mine, owner).Events, "order_submitted:Pending")
	check(t, c.call("PUT", ops, admin, Bag{"status": "Approved", "assigned_info": "private-delivery-marker"}), 200)
	row := entryByID(t, array(t, c.call("GET", "/api/me/applications", owner, nil)), app)
	renew := func(note string) string {
		value := check(t, c.call("POST", root+"/renewals", owner, Bag{"months": 2, "expected_expiry": row["expires_at"], "expected_price_cents": row["renewal_price_cents"], "note": note}), 201)
		return fmt.Sprintf("%.0f", value["id"])
	}
	// All three kinds of renewal decisions must remain visible after closing the original order.
	first := renew("private-note-marker")
	check(t, c.call("PUT", "/api/admin/renewals/"+first, admin, Bag{"status": "Rejected", "reason": "时间冲突"}), 200)
	second := renew("")
	check(t, c.call("POST", "/api/me/renewals/"+second+"/cancel", owner, nil), 200)
	third := renew("")
	check(t, c.call("PUT", "/api/admin/renewals/"+third, admin, Bag{"status": "Approved"}), 200)
	check(t, c.call("PUT", ops, admin, Bag{"status": "Completed"}), 200)
	s.Write(context.Background(), func(q sessionDB) {
		// Seconds are the stored precision. Exercise equal timestamps and older imported orders
		// that recorded a decision timestamp but did not have a matching audit row.
		at := "2026-11-01T08:00:00+00:00"
		q.exec("UPDATE applications SET created_at=?,decided_at=?,completed_at=? WHERE id=?", at, at, at, app)
		q.exec("UPDATE audit_events SET created_at=? WHERE application_id=?", at, app)
		q.exec("DELETE FROM audit_events WHERE application_id=? AND to_status='Approved'", app)
		q.exec("UPDATE renewals SET requested_at=?,decided_at=? WHERE application_id=?", at, at, app)
	})

	firstPage := read(mine+"?limit=3", owner)
	if !firstPage.More {
		t.Fatal("missing following page")
	}
	expect(firstPage.Events, "order_decision:Completed", "renewal_decision:Approved", "renewal_requested:Pending")
	if firstPage.Events[1]["new_expires_at"] == "" || firstPage.Events[2]["quoted_total"] != "3999.90" {
		t.Fatal(firstPage.Events)
	}
	lastPage := read(mine+"?limit=6&offset=3", owner)
	expect(lastPage.Events, "renewal_decision:Cancelled", "renewal_requested:Pending", "renewal_decision:Rejected",
		"renewal_requested:Pending", "order_decision:Approved", "order_submitted:Pending")
	if lastPage.More || lastPage.Events[2]["reason"] != "时间冲突" {
		t.Fatal(lastPage)
	}
	for _, row := range append(firstPage.Events, lastPage.Events...) {
		if _, exists := row["actor"]; exists {
			t.Fatal("staff account leaked to customer")
		}
	}
	for _, route := range []struct{ p, tok string }{{mine, owner}, {theirs, admin}} {
		res := c.call("GET", route.p, route.tok, nil)
		for _, unexpected := range []string{"private-delivery-marker", "private-note-marker", "demo@example.test", "assigned_info", "contact", "usage_desc"} {
			if strings.Contains(res.Body.String(), unexpected) {
				t.Fatalf("timeline exposes %s", unexpected)
			}
		}
	}
	adm := read(theirs, admin)
	if adm.Events[0]["actor"] != "admin" || adm.Events[7]["actor"] != "" {
		t.Fatal("admin audit actor missing or inferred for a legacy event", adm.Events)
	}
	rejected := submitOrder(t, c, owner, n)
	path := fmt.Sprintf("/api/admin/applications/%d", rejected)
	check(t, c.call("PUT", path, admin, Bag{"status": "Rejected", "reason": "暂无交付计划"}), 200)
	view := read(fmt.Sprintf("/api/me/applications/%d/timeline", rejected), owner)
	expect(view.Events, "order_decision:Rejected", "order_submitted:Pending")
	if view.Events[0]["reason"] != "暂无交付计划" {
		t.Fatal(view.Events)
	}
}
