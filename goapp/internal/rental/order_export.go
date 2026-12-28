package rental

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const orderExportLimit = 5000

var orderCalendar = time.FixedZone("UTC+08:00", 8*60*60)

func orderDates(r *http.Request) (time.Time, time.Time) {
	parse := func(key string) time.Time {
		s := r.URL.Query().Get(key)
		if s == "" {
			return time.Time{}
		}
		d, err := time.ParseInLocation("2006-01-02", s, orderCalendar)
		if err != nil || d.Year() < 1 || d.Year() > 9998 || d.Format("2006-01-02") != s {
			fail(422, "申请日期格式无效")
		}
		return d
	}
	from, to := parse("created_from"), parse("created_to")
	if !from.IsZero() && !to.IsZero() && from.After(to) {
		fail(422, "开始日期不能晚于结束日期")
	}
	return from, to
}

func sheetText(s string) string {
	s = strings.NewReplacer("\r", " ", "\n", " ", "\t", " ").Replace(s)
	s = strings.TrimLeftFunc(s, func(c rune) bool { return unicode.IsSpace(c) || unicode.Is(unicode.Cf, c) || unicode.IsControl(c) })
	if s != "" && strings.ContainsRune("=+-@＝＋－＠", []rune(s)[0]) {
		return "'" + s
	}
	return s
}

func (a *api) exportOrders(w http.ResponseWriter, r *http.Request) {
	a.admin(r)
	where, args := orderFilters(r, 0, a.clock())
	args = append(args, orderExportLimit+1)
	rows := a.s.Read(r.Context()).all(`SELECT a.id,a.server_name,a.status,a.duration_months,a.price_cents,
a.created_at,a.decided_at,a.completed_at,CASE WHEN a.status='Approved' THEN `+effective+` END AS expires_at
FROM applications a WHERE `+where+" ORDER BY "+orderSequence(r, true)+" LIMIT ?", args...)
	if len(rows) > orderExportLimit {
		fail(422, "导出最多 5000 条，请缩小筛选范围")
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="rental-orders.csv"`)
	_, _ = w.Write([]byte("\xef\xbb\xbf"))
	c := csv.NewWriter(w)
	c.UseCRLF = true
	_ = c.Write([]string{"order_id", "model", "status", "term_months", "monthly_cny", "quoted_total_cny", "submitted_at_utc", "decided_at_utc", "expires_at_utc", "closed_at_utc"})
	for _, e := range rows {
		months, price := integer(e["duration_months"]), integer(e["price_cents"])
		_ = c.Write([]string{strconv.FormatInt(integer(e["id"]), 10), sheetText(str(e["server_name"])), str(e["status"]),
			strconv.FormatInt(months, 10), money(price), money(price * months),
			sheetText(str(e["created_at"])), sheetText(str(e["decided_at"])), sheetText(str(e["expires_at"])), sheetText(str(e["completed_at"]))})
	}
	c.Flush()
}
