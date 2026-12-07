package rental

import (
	"net/http"
	"time"
)

// Read-only projection of decisions already written by the order and renewal transactions.
const customerNoticeEvents = `
WITH my_orders AS (
 SELECT id,server_name FROM applications WHERE user_id=?
), notice_events AS (
 SELECT 'order' AS source,e.id AS event_id,a.id AS application_id,a.server_name,e.to_status AS status,e.created_at AS at
 FROM my_orders a JOIN audit_events e ON e.application_id=a.id
 WHERE e.to_status IN ('Approved','Rejected') AND e.created_at>=?
 UNION ALL
 SELECT 'renewal',r.id,a.id,a.server_name,r.status,r.decided_at
 FROM my_orders a JOIN renewals r ON r.application_id=a.id
 WHERE r.status IN ('Approved','Rejected') AND r.decided_at>=?
)`

const noticeDays = 30
const noticeLimit = 50

func (a *api) noticeRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/me/notices", func(w http.ResponseWriter, r *http.Request) {
		u := a.user(r)
		if u.Role != "user" {
			fail(403, "站内通知仅供客户查看")
		}
		cut := now(a.clock().Add(-noticeDays * 24 * time.Hour))
		items := a.s.Read(r.Context()).all(customerNoticeEvents+`
SELECT e.*, COALESCE(s.read_at,'') AS read_at
FROM notice_events e LEFT JOIN notice_reads s
ON s.user_id=? AND s.source=e.source AND s.event_id=e.event_id
ORDER BY e.at DESC,e.source DESC,e.event_id DESC LIMIT ?`, u.ID, cut, cut, u.ID, noticeLimit)
		count := 0
		for _, e := range items {
			if e["read_at"] == "" {
				count++
			}
		}
		ok(w, Bag{"items": items, "unread": count})
	})
	m.HandleFunc("POST /api/me/notices/{source}/{id}/read", func(w http.ResponseWriter, r *http.Request) {
		u := a.user(r)
		if u.Role != "user" {
			fail(403, "站内通知仅供客户查看")
		}
		src := choice(r.PathValue("source"), "order", "renewal")
		n := id(r)
		t := a.clock()
		cut := now(t.Add(-noticeDays * 24 * time.Hour))
		a.s.Write(r.Context(), func(q sessionDB) {
			if q.one(customerNoticeEvents+" SELECT event_id FROM notice_events WHERE source=? AND event_id=?", u.ID, cut, cut, src, n) == nil {
				fail(404, "通知不存在")
			}
			q.exec("INSERT INTO notice_reads(user_id,source,event_id,read_at) VALUES(?,?,?,?) ON CONFLICT(user_id,source,event_id) DO NOTHING", u.ID, src, n, now(t))
		})
		w.WriteHeader(http.StatusNoContent)
	})
}
