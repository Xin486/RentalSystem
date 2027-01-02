package rental

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const effective = "NULLIF(COALESCE(" + expirySQL + ",lease_expiry(COALESCE(a.decided_at,''),a.duration_months)),'')"

// Match recognizable private-key headers only; do not guess at passwords or tokens.
var handoverPrivateKeyHeader = regexp.MustCompile(`-----BEGIN (?:[A-Z0-9]+ )*PRIVATE KEY-----`)

type orderInput struct {
	Server   int64  `json:"server_id"`
	Customer string `json:"customer_name"`
	Contact  string `json:"contact"`
	Usage    string `json:"usage_desc"`
	Months   int64  `json:"duration_months"`
}
type decision struct {
	Status string `json:"status"`
	Info   string `json:"assigned_info"`
	Reason string `json:"reason"`
}

func order(q sessionDB, id int64) Bag {
	row := q.lock("SELECT * FROM applications WHERE id=?", id)
	if row == nil {
		fail(404, "工单不存在")
	}
	return row
}
func audit(q sessionDB, id, actor int64, old, next, at string) {
	q.exec("INSERT INTO audit_events(application_id,actor_id,from_status,to_status,created_at) VALUES(?,?,?,?,?)", id, actor, old, next, at)
}
func orderFilters(r *http.Request, user int64, t time.Time) (string, []any) {
	conds := []string{"1=1"}
	args := []any{}
	if user != 0 {
		conds = append(conds, "a.user_id=?")
		args = append(args, user)
	}
	if raw := r.URL.Query().Get("order_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 || strconv.FormatInt(id, 10) != raw {
			fail(422, "请输入有效的正整数工单号")
		}
		conds = append(conds, "a.id=?")
		args = append(args, id)
	}
	if s := r.URL.Query().Get("status"); s != "" {
		conds = append(conds, "a.status=?")
		args = append(args, choice(s, "Pending", "Approved", "Rejected", "Cancelled", "Completed"))
	}
	start, cut := now(t), now(t.Add(30*24*time.Hour))
	if filter := choice(r.URL.Query().Get("rental_window"), "", "expired", "due_soon"); filter != "" {
		conds = append(conds, "a.status='Approved'")
		if filter == "expired" {
			conds = append(conds, effective+"<=?")
			args = append(args, start)
		}
		if filter == "due_soon" {
			conds = append(conds, effective+">?", effective+"<=?")
			args = append(args, start, cut)
		}
	}
	from, to := orderDates(r)
	if !from.IsZero() {
		conds = append(conds, "a.created_at>=?")
		args = append(args, now(from))
	}
	if !to.IsZero() {
		conds = append(conds, "a.created_at<?")
		args = append(args, now(to.AddDate(0, 0, 1)))
	}
	return strings.Join(conds, " AND "), args
}

// Deadline queues keep effective expiry priority. Only the admin pending
// queue is FIFO by recorded application time; other views retain ID order.
func orderSequence(r *http.Request, admin bool) string {
	switch r.URL.Query().Get("rental_window") {
	case "due_soon", "expired":
		return effective + " ASC, a.id DESC"
	default:
		if admin && r.URL.Query().Get("status") == "Pending" {
			return "a.created_at ASC, a.id ASC"
		}
		return "a.id DESC"
	}
}

// Waiting time is measured once per read using the API clock, not the
// operator's local clock. Unparseable or future times are unknown, not zero.
func pendingWaitSeconds(created string, t time.Time) any {
	start, err := time.Parse(time.RFC3339Nano, created)
	if err != nil || start.After(t) {
		return nil
	}
	return int64(t.Sub(start) / time.Second)
}

func (a *api) listOrders(r *http.Request, user int64) []Bag {
	q := a.s.Read(r.Context())
	t := a.clock()
	start, cut := now(t), now(t.Add(30*24*time.Hour))
	where, args := orderFilters(r, user, t)
	args = append(args, limit(r, "limit", 25, 1, 100), limit(r, "offset", 0, 0, 1000000))
	rows := q.all(`SELECT a.*,CASE WHEN a.status='Approved' THEN `+effective+` END AS expires_at,
  (SELECT r.id FROM renewals r WHERE r.application_id=a.id AND r.status='Pending') AS pending_renewal_id,
  (SELECT count(*) FROM renewals r WHERE r.application_id=a.id) AS renewal_count,
  CASE WHEN a.status='Approved' AND s.active=1 THEN s.price_cents END AS renewal_price_cents,
  `+hardwareColumns+`
  FROM applications a JOIN servers s ON s.id=a.server_id LEFT JOIN application_specs h ON h.application_id=a.id WHERE `+where+" ORDER BY "+orderSequence(r, user == 0)+" LIMIT ? OFFSET ?", args...)
	for _, v := range rows {
		exposeHardware(v)
		v["quoted_total"] = money(integer(v["price_cents"]) * integer(v["duration_months"]))
		v["lease_state"] = nil
		if user == 0 && v["status"] == "Pending" {
			v["waiting_seconds"] = pendingWaitSeconds(str(v["created_at"]), t)
		}
		if v["status"] == "Approved" {
			if ends := str(v["expires_at"]); ends != "" {
				state := "active"
				if ends <= start {
					state = "expired"
				} else if ends <= cut {
					state = "due_soon"
				}
				v["lease_state"] = state
			}
		} else {
			v["assigned_info"] = ""
		}
	}
	return rows
}
func adminStats(q sessionDB, t time.Time) Bag {
	start, cut := now(t), now(t.Add(30*24*time.Hour))
	v := q.one(`SELECT count(*) AS total,
 COALESCE(sum(CASE WHEN status='Pending' THEN 1 ELSE 0 END),0) AS pending,
 COALESCE(sum(CASE WHEN status='Approved' THEN 1 ELSE 0 END),0) AS approved,
 COALESCE(sum(CASE WHEN status='Rejected' THEN 1 ELSE 0 END),0) AS rejected,
 COALESCE(sum(CASE WHEN status='Cancelled' THEN 1 ELSE 0 END),0) AS cancelled,
 COALESCE(sum(CASE WHEN status='Completed' THEN 1 ELSE 0 END),0) AS completed,
 COALESCE(sum(CASE WHEN status='Approved' AND expiry<=? THEN 1 ELSE 0 END),0) AS expired,
 COALESCE(sum(CASE WHEN status='Approved' AND expiry>? AND expiry<=? THEN 1 ELSE 0 END),0) AS due_soon,
 (SELECT count(*) FROM renewals WHERE status='Pending') AS pending_renewals
 FROM (SELECT a.status,CASE WHEN a.status='Approved' THEN `+effective+` END AS expiry FROM applications a) stats`, start, start, cut)
	return v
}
func (a *api) orderRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/admin/applications/export.csv", a.exportOrders)
	m.HandleFunc("POST /api/applications", func(w http.ResponseWriter, r *http.Request) {
		user := a.user(r)
		d := body[orderInput](w, r)
		if d.Months < 1 || d.Months > 36 {
			fail(422, "租期必须为 1–36 个月")
		}
		customer, contact, usage := text(d.Customer, 1, 100), text(d.Contact, 1, 100), text(d.Usage, 1, 2000)
		var n any
		var existing int64
		a.s.Write(r.Context(), func(q sessionDB) {
			server := q.lock("SELECT id,name,price_cents,active FROM servers WHERE id=?", d.Server)
			if server == nil || integer(server["active"]) != 1 {
				fail(404, "节点不存在或已下架")
			}
			if pending := q.one("SELECT id FROM applications WHERE server_id=? AND user_id=? AND status='Pending'", d.Server, user.ID); pending != nil {
				existing = integer(pending["id"])
				return
			}
			n = q.one(`INSERT INTO applications(server_id,user_id,server_name,price_cents,customer_name,contact,usage_desc,duration_months,created_at)
   VALUES(?,?,?,?,?,?,?,?,?) RETURNING id`, d.Server, user.ID, server["name"], server["price_cents"], customer, contact, usage, d.Months, now(a.clock()))["id"]
			snapshotHardware(q, n, d.Server)
		})
		if existing != 0 {
			write(w, 409, Bag{"detail": "此机型已有一条待审批申请", "existing_order_id": existing})
			return
		}
		write(w, 201, Bag{"id": n, "message": "申请已提交"})
	})
	m.HandleFunc("GET /api/me/applications", func(w http.ResponseWriter, r *http.Request) { u := a.user(r); ok(w, a.listOrders(r, u.ID)) })
	m.HandleFunc("POST /api/me/applications/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		u := a.user(r)
		n := id(r)
		a.s.Write(r.Context(), func(q sessionDB) {
			row := q.lock("SELECT status FROM applications WHERE id=? AND user_id=?", n, u.ID)
			if row == nil {
				fail(404, "工单不存在")
			}
			if row["status"] != "Pending" {
				fail(409, "只有待审批申请可以撤回")
			}
			at := now(a.clock())
			q.exec("UPDATE applications SET status='Cancelled',decided_at=? WHERE id=?", at, n)
			audit(q, n, u.ID, "Pending", "Cancelled", at)
		})
		ok(w, Bag{"message": "申请已撤回"})
	})
	m.HandleFunc("GET /api/admin/applications", func(w http.ResponseWriter, r *http.Request) { a.admin(r); ok(w, a.listOrders(r, 0)) })
	m.HandleFunc("GET /api/admin/applications/{id}/history", func(w http.ResponseWriter, r *http.Request) {
		a.admin(r)
		q := a.s.Read(r.Context())
		n := id(r)
		if q.one("SELECT id FROM applications WHERE id=?", n) == nil {
			fail(404, "工单不存在")
		}
		ok(w, q.all("SELECT e.id,u.username AS actor,e.from_status,e.to_status,e.created_at FROM audit_events e JOIN users u ON u.id=e.actor_id WHERE e.application_id=? ORDER BY e.id", n))
	})
	m.HandleFunc("PUT /api/admin/applications/{id}", func(w http.ResponseWriter, r *http.Request) {
		admin := a.admin(r)
		n := id(r)
		d := body[decision](w, r)
		next := choice(d.Status, "Approved", "Rejected", "Completed")
		at := now(a.clock())
		info, reason := text(d.Info, 0, 2000), text(d.Reason, 0, 1000)
		a.s.Write(r.Context(), func(q sessionDB) {
			row := order(q, n)
			old := str(row["status"])
			serverID := integer(row["server_id"])
			if next == "Completed" {
				if old != "Approved" {
					fail(409, "只有已交付工单可以结单")
				}
				if q.one("SELECT id FROM renewals WHERE application_id=? AND status='Pending'", n) != nil {
					fail(409, "此工单有待处理的续租申请，请先处理再结单")
				}
				_ = q.lock("SELECT id FROM servers WHERE id=?", serverID)
				q.exec("UPDATE applications SET status='Completed',assigned_info='',completed_at=? WHERE id=?", at, n)
			} else {
				if old != "Pending" {
					fail(409, "只有待审批工单可以处理")
				}
				if next == "Approved" {
					if info == "" {
						fail(422, "请填写交付说明")
					}
					if handoverPrivateKeyHeader.MatchString(info) {
						fail(422, "交付说明含有私钥标记，请移除后通过安全渠道交接。")
					}
					reason = ""
					s := q.lock("SELECT stock,active FROM servers WHERE id=?", serverID)
					if integer(s["active"]) != 1 || stockUsed(q, serverID) >= integer(s["stock"]) {
						fail(409, "节点已下架或可交付库存不足")
					}
				} else {
					if reason == "" {
						fail(422, "请填写拒绝原因")
					}
					info = ""
				}
				q.exec("UPDATE applications SET status=?,assigned_info=?,reason=?,decided_at=? WHERE id=?", next, info, reason, at, n)
			}
			audit(q, n, admin.ID, old, next, at)
		})
		ok(w, Bag{"message": "工单状态已更新"})
	})
}
