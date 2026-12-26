package rental

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var reportKeys = []string{"total", "pending", "approved", "rejected", "cancelled", "completed", "due_soon", "expired", "pending_renewals"}

func NewReports(s *Store, secret string) http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if e := s.DB.PingContext(r.Context()); e != nil {
			fail(503, "database unavailable")
		}
		ok(w, Bag{"status": "ok", "service": "reports"})
	})
	m.HandleFunc("GET /internal/stats", func(w http.ResponseWriter, r *http.Request) {
		if len(secret) < 24 || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Internal-Token")), []byte(secret)) != 1 {
			fail(403, "禁止访问")
		}
		if s.PG {
			tx, err := s.DB.BeginTx(r.Context(), &sql.TxOptions{ReadOnly: true})
			must(err)
			defer tx.Rollback()
			v := adminStats(sessionDB{r.Context(), tx, true}, time.Now())
			must(tx.Commit())
			ok(w, v)
			return
		}
		ok(w, adminStats(s.Read(r.Context()), time.Now()))
	})
	return protected(m)
}
func (a *api) getReport(ctx context.Context) (map[string]int64, error) {
	rq, e := http.NewRequestWithContext(ctx, "GET", strings.TrimRight(a.reportURL, "/")+"/internal/stats", nil)
	if e != nil {
		return nil, e
	}
	rq.Header.Set("X-Internal-Token", a.secret)
	client := http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	rr, e := client.Do(rq)
	if e != nil {
		return nil, e
	}
	defer rr.Body.Close()
	if rr.StatusCode != 200 {
		return nil, http.ErrNotSupported
	}
	out := map[string]int64{}
	if e = json.NewDecoder(io.LimitReader(rr.Body, 8192)).Decode(&out); e != nil {
		return nil, e
	}
	for _, k := range reportKeys {
		if _, ok := out[k]; !ok {
			return nil, http.ErrNotSupported
		}
	}
	return out, nil
}
func (a *api) reportRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/admin/stats", func(w http.ResponseWriter, r *http.Request) {
		a.admin(r)
		if a.reportURL != "" {
			if report, e := a.getReport(r.Context()); e == nil {
				w.Header().Set("X-Rental-Report-Source", "reports")
				ok(w, report)
				return
			}
		}
		// Preserve the numeric JSON contract; explicitly identify fresh core-DB fallback.
		stats := adminStats(a.s.Read(r.Context()), a.clock())
		source := "fallback"
		if a.reportURL == "" {
			source = "unconfigured"
		}
		w.Header().Set("X-Rental-Report-Source", source)
		ok(w, stats)
	})
	m.HandleFunc("GET /api/admin/reports/summary.csv", func(w http.ResponseWriter, r *http.Request) {
		a.admin(r)
		if a.reportURL == "" {
			fail(503, "报表服务未配置")
		}
		report, e := a.getReport(r.Context())
		if e != nil {
			fail(503, "报表服务暂不可用")
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="rental-summary.csv"`)
		c := csv.NewWriter(w)
		_ = c.Write([]string{"metric", "count"})
		for _, k := range reportKeys {
			_ = c.Write([]string{k, strconv.FormatInt(report[k], 10)})
		}
		c.Flush()
	})
}
