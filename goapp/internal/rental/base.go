package rental

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/scrypt"
)

const Version = "2.0.0"
const stamp = "2006-01-02T15:04:05+00:00"
const expirySQL = "(SELECT rr.new_expires_at FROM renewals rr WHERE rr.application_id=a.id AND rr.status='Approved' ORDER BY rr.id DESC LIMIT 1)"

type problem struct {
	code    int
	message string
}

func fail(code int, message string) { panic(problem{code, message}) }
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}
func ok(w http.ResponseWriter, v any) { write(w, 200, v) }
func protected(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		defer func() {
			if v := recover(); v != nil {
				switch e := v.(type) {
				case problem:
					write(w, e.code, Bag{"detail": e.message})
				case error:
					if unique(e) {
						write(w, 409, Bag{"detail": "记录已存在"})
						return
					}
					log.Printf("request failed on %s (%T)", r.URL.Path, e)
					write(w, 500, Bag{"detail": "服务暂时不可用"})
				default:
					log.Printf("request failed on %s (%T)", r.URL.Path, v)
					write(w, 500, Bag{"detail": "服务暂时不可用"})
				}
			}
		}()
		next.ServeHTTP(w, r)
	})
}
func body[T any](w http.ResponseWriter, r *http.Request) T {
	var v T
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 24*1024))
	d.DisallowUnknownFields()
	if d.Decode(&v) != nil {
		fail(422, "请检查输入格式或数值范围")
	}
	if err := d.Decode(new(any)); err != io.EOF {
		fail(422, "请求内容格式无效")
	}
	return v
}
func id(r *http.Request) int64 {
	n, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if e != nil || n < 1 {
		fail(404, "记录不存在")
	}
	return n
}
func limit(r *http.Request, k string, d, min, max int) int {
	s := r.URL.Query().Get(k)
	if s == "" {
		return d
	}
	n, e := strconv.Atoi(s)
	if e != nil || n < min || n > max {
		fail(422, "分页或参数超出范围")
	}
	return n
}
func choice(v string, choices ...string) string {
	for _, s := range choices {
		if s == v {
			return v
		}
	}
	fail(422, "不支持的状态")
	return ""
}
func text(v string, min, max int) string {
	v = strings.TrimSpace(v)
	n := utf8.RuneCountInString(v)
	if n < min || n > max {
		fail(422, "请检查文本长度")
	}
	return v
}

var names = regexp.MustCompile(`^[A-Za-z0-9_.-]{3,50}$`)

func validUser(v string) string {
	v = strings.TrimSpace(v)
	if !names.MatchString(v) {
		fail(422, "用户名格式不正确")
	}
	return v
}
func checkPassword(s string, min int) {
	n := utf8.RuneCountInString(s)
	if n < min || n > 128 {
		fail(422, "密码长度不符合要求")
	}
}
func salt(n int) []byte { b := make([]byte, n); _, e := rand.Read(b); must(e); return b }

var hashing = make(chan struct{}, 4)

func passwordHash(p string) string {
	hashing <- struct{}{}
	defer func() { <-hashing }()
	b := salt(16)
	k, e := scrypt.Key([]byte(p), b, 16384, 8, 2, 64)
	must(e)
	return hex.EncodeToString(b) + ":" + hex.EncodeToString(k)
}
func matches(p, s string) bool {
	hashing <- struct{}{}
	defer func() { <-hashing }()
	a, b, found := strings.Cut(s, ":")
	if !found {
		return false
	}
	h, e := hex.DecodeString(a)
	if e != nil || len(h) != 16 {
		return false
	}
	ref, e := hex.DecodeString(b)
	if e != nil || len(ref) != 64 {
		return false
	}
	k, e := scrypt.Key([]byte(p), h, 16384, 8, 2, 64)
	must(e)
	return subtle.ConstantTimeCompare(k, ref) == 1
}
func tokenHash(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
func now(t time.Time) string    { return t.UTC().Format(stamp) }
func leaseExpiry(value string, months int64) string {
	t, e := time.Parse(time.RFC3339, value)
	if e != nil || months < 1 || months > 36 {
		return ""
	}
	t = t.UTC()
	start := time.Date(t.Year(), t.Month(), 1, t.Hour(), t.Minute(), t.Second(), 0, time.UTC).AddDate(0, int(months), 0)
	last := start.AddDate(0, 1, -1).Day()
	day := t.Day()
	if day > last {
		day = last
	}
	return now(start.AddDate(0, 0, day-1))
}
func expiry(order Bag) string {
	if s := str(order["renewed_until"]); s != "" {
		return s
	}
	return leaseExpiry(str(order["decided_at"]), integer(order["duration_months"]))
}
func money(c int64) string { return fmt.Sprintf("%d.%02d", c/100, c%100) }

type attempt struct {
	start time.Time
	n     int
}
type limiter struct {
	mu      sync.Mutex
	entries map[string]attempt
}

func (l *limiter) check(w http.ResponseWriter, r *http.Request) {
	ip, _, e := net.SplitHostPort(r.RemoteAddr)
	if e != nil {
		ip = r.RemoteAddr
	}
	if os.Getenv("RENTAL_TRUST_EDGE") == "1" {
		if forwarded := net.ParseIP(r.Header.Get("X-Rental-Client-IP")); forwarded != nil {
			ip = forwarded.String()
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	t := time.Now()
	key := ip + r.URL.Path
	x := l.entries[key]
	if t.Sub(x.start) >= time.Minute {
		x = attempt{start: t}
	}
	if len(l.entries) >= 4096 {
		for k, a := range l.entries {
			if t.Sub(a.start) >= time.Minute {
				delete(l.entries, k)
			}
		}
	}
	if x.n >= 20 || (len(l.entries) >= 4096 && x.n == 0) {
		w.Header().Set("Retry-After", "60")
		fail(429, "操作过于频繁，请稍后重试")
	}
	x.n++
	l.entries[key] = x
}
func Serve(addr string, h http.Handler) error {
	s := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 75 * time.Second, MaxHeaderBytes: 32 << 10}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = s.Shutdown(c)
	}()
	err := s.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}
func Env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

type api struct {
	s                 *Store
	clock             func() time.Time
	dummy             string
	l                 limiter
	reportURL, secret string
}

func NewAPI(s *Store, reportURL, secret string) http.Handler {
	a := &api{s: s, clock: time.Now, dummy: passwordHash(base64.RawURLEncoding.EncodeToString(salt(24))), l: limiter{entries: map[string]attempt{}}, reportURL: reportURL, secret: secret}
	m := http.NewServeMux()
	m.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		if e := s.DB.PingContext(r.Context()); e != nil {
			fail(503, "数据库暂不可用")
		}
		ok(w, Bag{"version": Version, "status": "ok", "backend": "go"})
	})
	a.authRoutes(m)
	a.catalogRoutes(m)
	a.orderRoutes(m)
	a.timelineRoutes(m)
	a.noticeRoutes(m)
	a.renewalRoutes(m)
	a.reportRoutes(m)
	m.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { fail(404, "接口不存在") })
	return protected(m)
}
