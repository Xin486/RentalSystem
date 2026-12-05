package rental

import "net/http"

// Project the existing records rather than duplicating writes or backfilling invented events.
// Explicit columns exclude contact information, delivery instructions, and free-form renewal notes.
const timelineSQL = `
WITH app AS (SELECT id,status,created_at,decided_at,completed_at,reason FROM applications WHERE id=?),
events AS (
 SELECT 'order_submitted' AS kind, a.id AS source_id, 'Pending' AS status, a.created_at AS at,
        '' AS actor, '' AS reason, 0 AS months, 0 AS price_cents, '' AS new_expires_at, 0 AS stage, 0 AS step
 FROM app a
 UNION ALL
 SELECT 'order_decision', e.id, e.to_status, e.created_at, COALESCE(u.username,''),
        CASE WHEN e.to_status='Rejected' THEN a.reason ELSE '' END, 0, 0, '',
        CASE WHEN e.to_status='Completed' THEN 3 ELSE 1 END, 1
 FROM app a JOIN audit_events e ON e.application_id=a.id LEFT JOIN users u ON u.id=e.actor_id
 WHERE e.to_status IN ('Approved','Rejected','Cancelled','Completed')
 UNION ALL
 SELECT 'order_decision', a.id, CASE WHEN a.status='Completed' THEN 'Approved' ELSE a.status END,
        a.decided_at, '', CASE WHEN a.status='Rejected' THEN a.reason ELSE '' END, 0, 0, '', 1, 0
 FROM app a
 WHERE a.status IN ('Approved','Completed','Rejected','Cancelled') AND COALESCE(a.decided_at,'')<>''
   AND NOT EXISTS (SELECT 1 FROM audit_events e WHERE e.application_id=a.id AND e.to_status=
                    CASE WHEN a.status='Completed' THEN 'Approved' ELSE a.status END)
 UNION ALL
 SELECT 'order_decision', a.id, 'Completed', a.completed_at, '', '', 0, 0, '', 3, 0
 FROM app a
 WHERE a.status='Completed' AND COALESCE(a.completed_at,'')<>''
   AND NOT EXISTS (SELECT 1 FROM audit_events e WHERE e.application_id=a.id AND e.to_status='Completed')
 UNION ALL
 SELECT 'renewal_requested', r.id, 'Pending', r.requested_at, '', '', r.months, r.price_cents, '', 2, 0
 FROM app a JOIN renewals r ON r.application_id=a.id
 UNION ALL
 SELECT 'renewal_decision', r.id, r.status, r.decided_at, COALESCE(u.username,''),
        CASE WHEN r.status='Rejected' THEN r.reason ELSE '' END, 0, 0, COALESCE(r.new_expires_at,''), 2, 1
 FROM app a JOIN renewals r ON r.application_id=a.id LEFT JOIN users u ON u.id=r.decided_by
 WHERE r.status IN ('Approved','Rejected','Cancelled') AND COALESCE(r.decided_at,'')<>''
)
SELECT kind, source_id, status, at, CASE WHEN CAST(? AS INTEGER)=1 THEN actor ELSE '' END AS actor,
       reason, months, price_cents, new_expires_at
FROM events ORDER BY at DESC,stage DESC,source_id DESC,step DESC LIMIT ? OFFSET ?`

func (a *api) timeline(w http.ResponseWriter, r *http.Request, owner int64, admin int) {
	n := id(r)
	q := a.s.Read(r.Context())
	if admin == 1 {
		if q.one("SELECT id FROM applications WHERE id=?", n) == nil {
			fail(404, "工单不存在")
		}
	} else if q.one("SELECT id FROM applications WHERE id=? AND user_id=?", n, owner) == nil {
		fail(404, "工单不存在")
	}
	size, offset := limit(r, "limit", 20, 1, 50), limit(r, "offset", 0, 0, 1000000)
	events := q.all(timelineSQL, n, admin, size+1, offset)
	more := len(events) > size
	if more {
		events = events[:size]
	}
	for _, e := range events {
		if e["kind"] == "renewal_requested" {
			e["quoted_total"] = money(integer(e["price_cents"]) * integer(e["months"]))
		}
		delete(e, "price_cents")
		if admin == 0 {
			delete(e, "actor")
		}
	}
	ok(w, Bag{"events": events, "has_more": more})
}

func (a *api) timelineRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/me/applications/{id}/timeline", func(w http.ResponseWriter, r *http.Request) {
		u := a.user(r)
		a.timeline(w, r, u.ID, 0)
	})
	m.HandleFunc("GET /api/admin/applications/{id}/timeline", func(w http.ResponseWriter, r *http.Request) {
		a.admin(r)
		a.timeline(w, r, 0, 1)
	})
}
