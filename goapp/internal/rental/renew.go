package rental

import (
	"net/http"
	"strconv"
	"time"
)

type renewalInput struct {
	Months int64  `json:"months"`
	Price  int64  `json:"expected_price_cents"`
	Expiry string `json:"expected_expiry"`
	Note   string `json:"note"`
}

func renewalRows(q sessionDB, s string, args ...any) []Bag {
	rows := q.all(s, args...)
	for _, row := range rows {
		row["quoted_total"] = money(integer(row["price_cents"]) * integer(row["months"]))
	}
	return rows
}
func currentExpiry(q sessionDB, n int64) string {
	return str(q.one("SELECT "+effective+" AS expiry FROM applications a WHERE a.id=?", n)["expiry"])
}

// Use the original order's real current expiry, including prior approved
// extensions. Do not substitute the price-locked request's base expiry.
const renewalQueueExpiry = "renewal_queue_stamp(COALESCE(" + expirySQL + ",lease_expiry(COALESCE(renewal_queue_stamp(a.decided_at),''),a.duration_months)))"
const adminRenewalSelect = `SELECT r.*,a.server_name,a.customer_name,CASE WHEN r.status='Pending' AND a.status<>'Approved' THEN NULL ELSE ` + renewalQueueExpiry + ` END AS current_expires_at,u.username AS decided_by_username
  FROM renewals r JOIN applications a ON a.id=r.application_id LEFT JOIN users u ON u.id=r.decided_by`

func adminRenewalTiming(rows []Bag, t time.Time) []Bag {
	for _, row := range rows {
		if row["status"] != "Pending" {
			continue
		}
		row["waiting_seconds"] = pendingWaitSeconds(str(row["requested_at"]), t)
		row["current_lease_state"] = nil
		if expiry, err := time.Parse(stamp, str(row["current_expires_at"])); err == nil {
			state := "active"
			if !expiry.After(t) {
				state = "expired"
			} else if !expiry.After(t.Add(30 * 24 * time.Hour)) {
				state = "due_soon"
			}
			row["current_lease_state"] = state
		}
	}
	return rows
}

// Exact admin lookup is deliberately separate from the status queue. An
// original order can have several historical renewals, across all statuses.
func renewalLookup(r *http.Request) (string, int64) {
	q := r.URL.Query()
	var column string
	var value int64
	for _, field := range []struct{ key, column string }{{"application_id", "application_id"}, {"renewal_id", "id"}} {
		values, present := q[field.key]
		if !present {
			continue
		}
		if column != "" || len(values) != 1 || values[0] == "" {
			fail(422, "请选择一种有效的续租查询编号")
		}
		n, err := strconv.ParseInt(values[0], 10, 64)
		if err != nil || n < 1 || strconv.FormatInt(n, 10) != values[0] {
			fail(422, "请输入有效的正整数编号")
		}
		column, value = field.column, n
	}
	if column != "" && q.Has("status") {
		fail(422, "编号查询跨全部状态，请勿同时指定状态")
	}
	return column, value
}

func (a *api) renewalRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/me/applications/{id}/renewals", func(w http.ResponseWriter, r *http.Request) {
		u := a.user(r)
		n := id(r)
		q := a.s.Read(r.Context())
		if q.one("SELECT id FROM applications WHERE id=? AND user_id=?", n, u.ID) == nil {
			fail(404, "工单不存在")
		}
		ok(w, renewalRows(q, "SELECT * FROM renewals WHERE application_id=? ORDER BY id DESC LIMIT ? OFFSET ?", n, limit(r, "limit", 25, 1, 100), limit(r, "offset", 0, 0, 1000000)))
	})
	m.HandleFunc("POST /api/me/applications/{id}/renewals", func(w http.ResponseWriter, r *http.Request) {
		u := a.user(r)
		n := id(r)
		d := body[renewalInput](w, r)
		note := text(d.Note, 0, 500)
		if d.Months < 1 || d.Months > 12 || d.Price < 1 || d.Expiry == "" {
			fail(422, "请确认续租时长和报价")
		}
		var result any
		a.s.Write(r.Context(), func(q sessionDB) {
			row := q.lock("SELECT * FROM applications WHERE id=? AND user_id=?", n, u.ID)
			if row == nil {
				fail(404, "工单不存在")
			}
			s := q.lock("SELECT active,price_cents FROM servers WHERE id=?", row["server_id"])
			until := currentExpiry(q, n)
			if row["status"] != "Approved" || integer(s["active"]) != 1 || until == "" {
				fail(409, "当前不能续租，请联系管理员")
			}
			if d.Price != integer(s["price_cents"]) || d.Expiry != until {
				fail(409, "价格或到期时间已更新，请刷新后重新确认")
			}
			if q.one("SELECT id FROM renewals WHERE application_id=? AND status='Pending'", n) != nil {
				fail(409, "已有一笔待审批的续租申请")
			}
			result = q.one("INSERT INTO renewals(application_id,months,price_cents,base_expires_at,note,requested_at) VALUES(?,?,?,?,?,?) RETURNING id", n, d.Months, d.Price, until, note, now(a.clock()))["id"]
		})
		write(w, 201, Bag{"id": result, "message": "续租申请已提交"})
	})
	m.HandleFunc("POST /api/me/renewals/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		u := a.user(r)
		n := id(r)
		a.s.Write(r.Context(), func(q sessionDB) {
			ref := q.one("SELECT r.application_id FROM renewals r JOIN applications a ON a.id=r.application_id WHERE r.id=? AND a.user_id=?", n, u.ID)
			if ref == nil {
				fail(404, "续租申请不存在")
			}
			_ = order(q, integer(ref["application_id"]))
			if q.exec("UPDATE renewals SET status='Cancelled',decided_at=?,decided_by=? WHERE id=? AND status='Pending'", now(a.clock()), u.ID, n) == 0 {
				fail(409, "只有待审批的续租可撤回")
			}
		})
		ok(w, Bag{"message": "续租申请已撤回"})
	})
	m.HandleFunc("GET /api/admin/renewals", func(w http.ResponseWriter, r *http.Request) {
		a.admin(r)
		column, number := renewalLookup(r)
		q := a.s.Read(r.Context())
		if column != "" {
			// column is selected from the fixed allowlist above, never user SQL.
			rows := renewalRows(q, "SELECT * FROM ("+adminRenewalSelect+" WHERE r."+column+"=?) AS lookup ORDER BY id DESC LIMIT ? OFFSET ?", number, limit(r, "limit", 25, 1, 100), limit(r, "offset", 0, 0, 1000000))
			ok(w, adminRenewalTiming(rows, a.clock()))
			return
		}
		s := r.URL.Query().Get("status")
		if s == "" {
			s = "Pending"
		}
		choice(s, "Pending", "Approved", "Rejected", "Cancelled")
		sequence := "id DESC"
		if s == "Pending" {
			sequence = "current_expires_at ASC NULLS LAST, renewal_queue_stamp(requested_at) ASC NULLS LAST, id ASC"
		}
		rows := renewalRows(q, "SELECT * FROM ("+adminRenewalSelect+" WHERE r.status=?) AS queue ORDER BY "+sequence+" LIMIT ? OFFSET ?", s, limit(r, "limit", 25, 1, 100), limit(r, "offset", 0, 0, 1000000))
		ok(w, adminRenewalTiming(rows, a.clock()))
	})
	m.HandleFunc("GET /api/admin/renewals/{id}", func(w http.ResponseWriter, r *http.Request) {
		a.admin(r)
		rows := renewalRows(a.s.Read(r.Context()), adminRenewalSelect+" WHERE r.id=?", id(r))
		if len(rows) == 0 {
			fail(404, "续租申请不存在")
		}
		ok(w, adminRenewalTiming(rows, a.clock())[0])
	})
	m.HandleFunc("PUT /api/admin/renewals/{id}", func(w http.ResponseWriter, r *http.Request) {
		u := a.admin(r)
		n := id(r)
		d := body[decision](w, r)
		choice(d.Status, "Approved", "Rejected")
		reason := text(d.Reason, 0, 500)
		var newDate any
		a.s.Write(r.Context(), func(q sessionDB) {
			ref := q.one("SELECT application_id FROM renewals WHERE id=?", n)
			if ref == nil {
				fail(404, "续租申请不存在")
			}
			appID := integer(ref["application_id"])
			row := order(q, appID)
			rr := q.lock("SELECT * FROM renewals WHERE id=?", n)
			if rr["status"] != "Pending" {
				fail(409, "只有待审批的续租可处理")
			}
			at := now(a.clock())
			if d.Status == "Approved" {
				server := q.lock("SELECT active FROM servers WHERE id=?", row["server_id"])
				until := currentExpiry(q, appID)
				if row["status"] != "Approved" || integer(server["active"]) != 1 || until == "" {
					fail(409, "节点已下架或原工单不能续租；可拒绝该申请")
				}
				if at > until {
					until = at
				}
				newDate = leaseExpiry(until, integer(rr["months"]))
				reason = ""
			} else if reason == "" {
				fail(422, "请填写拒绝原因")
			}
			q.exec("UPDATE renewals SET status=?,new_expires_at=?,reason=?,decided_at=?,decided_by=? WHERE id=?", d.Status, newDate, reason, at, u.ID, n)
		})
		ok(w, Bag{"message": "续租已处理", "new_expires_at": newDate})
	})
}
