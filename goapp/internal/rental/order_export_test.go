package rental

import (
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"testing"
)

func checkOrderExport(t *testing.T, s *Store, c requester, admin string) {
	t.Helper()
	owner := addUser(t, c, "export-owner")
	path := "/api/admin/applications/export.csv"
	check(t, c.call("GET", path, "", nil), 401)
	check(t, c.call("GET", path, owner, nil), 403)
	for _, qs := range []string{"?created_from=2026-02-30", "?created_from=2026-12-09&created_to=2025-12-08", "?rental_window=bad"} {
		check(t, c.call("GET", path+qs, admin, nil), 422)
	}
	node := makeServer(t, c, admin)
	order := submitOrder(t, c, owner, node)
	s.Write(context.Background(), func(q sessionDB) {
		name := "\ufeff \t=1+1, 模拟机型"
		q.exec("UPDATE applications SET server_name=?,created_at=?,contact=?,usage_desc=?,assigned_info=? WHERE id=?", name, "2025-12-07T16:00:00+00:00", "PRIVATE-CONTACT", "PRIVATE-NOTE", "PRIVATE-HANDOVER", order)
		base := q.one("SELECT user_id FROM applications WHERE id=?", order)["user_id"]
		for i := 0; i < 30; i++ {
			q.exec(`INSERT INTO applications(server_id,user_id,server_name,price_cents,customer_name,contact,usage_desc,duration_months,created_at,status)
			VALUES(?,?,?,?,?,?,?,?,?,?)`, node, base, fmt.Sprintf("节点 %02d", i), 199995, "PRIVATE-APPLICANT", "PRIVATE-CONTACT", "PRIVATE-NOTE", 2, "2025-12-08T15:59:59+00:00", "Pending")
		}
		q.exec("UPDATE applications SET status='Approved',decided_at=? WHERE id=?", "2025-10-01T10:00:00+00:00", order)
	})
	q := "status=Pending&created_from=2025-12-08&created_to=2025-12-08"
	page := array(t, c.call("GET", "/api/admin/applications?limit=25&"+q, admin, nil))
	if len(page) != 25 {
		t.Fatal("incorrect list page size")
	}
	exact := fmt.Sprintf("?order_id=%d", order)
	otherUser := addUser(t, c, "export-other")
	if got := array(t, c.call("GET", "/api/me/applications"+exact, owner, nil)); len(got) != 1 || got[0]["id"] != float64(order) {
		t.Fatal("owner exact order lookup failed")
	}
	if got := array(t, c.call("GET", "/api/me/applications"+exact, otherUser, nil)); len(got) != 0 {
		t.Fatal("another account's order was visible")
	}
	check(t, c.call("GET", path+"?order_id=0", admin, nil), 422)
	single := c.call("GET", path+exact, admin, nil)
	if single.Code != 200 || strings.Count(single.Body.String(), "\r\n") != 2 {
		t.Fatal("exact CSV filter failed")
	}
	response := c.call("GET", path+"?limit=1&offset=10&"+q, admin, nil)
	if response.Code != 200 || !strings.Contains(response.Header().Get("Content-Disposition"), "rental-orders.csv") {
		t.Fatal(response.Code, response.Body.String())
	}
	raw := response.Body.String()
	if !strings.HasPrefix(raw, "\ufeff") || strings.Contains(raw, "PRIVATE-") {
		t.Fatal(raw)
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(raw, "\ufeff"))).ReadAll()
	if err != nil || len(rows) != 31 {
		t.Fatal("did not export all matching pages", len(rows), err)
	}
	if rows[1][2] != "Pending" || rows[1][5] != "3999.90" {
		t.Fatal(rows[1])
	}
	for _, other := range []struct {
		query string
		count int
	}{{"status=Approved&created_from=2025-12-08&created_to=2025-12-08&rental_window=expired", 2}, {"created_from=2025-12-07&created_to=2025-12-07", 1}} {
		r := c.call("GET", path+"?"+other.query, admin, nil)
		if r.Code != 200 {
			t.Fatal(r.Code, r.Body.String())
		}
		set, e := csv.NewReader(strings.NewReader(strings.TrimPrefix(r.Body.String(), "\ufeff"))).ReadAll()
		if e != nil || len(set) != other.count {
			t.Fatal(set, e)
		}
		if len(set) > 1 && set[1][1] != "'=1+1, 模拟机型" {
			t.Fatal("unsafe spreadsheet cell", set[1][1])
		}
	}
}
