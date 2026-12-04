package rental

import (
	"encoding/base64"
	"net/http"
	"strings"
	"time"
)

type identity struct {
	ID                int64
	Name, Role, Token string
}
type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
type passwordChange struct {
	Old string `json:"old_password"`
	New string `json:"new_password"`
}

func (a *api) user(r *http.Request) identity {
	scheme, raw, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	if !strings.EqualFold(scheme, "Bearer") || raw == "" || len(raw) > 128 {
		fail(401, "请先登录")
	}
	hashed := tokenHash(raw)
	row := a.s.Read(r.Context()).one("SELECT u.id,u.username,u.role FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=? AND s.expires_at>?", hashed, now(a.clock()))
	if row == nil {
		fail(401, "登录已失效，请重新登录")
	}
	return identity{integer(row["id"]), str(row["username"]), str(row["role"]), hashed}
}
func (u identity) public() Bag { return Bag{"id": u.ID, "username": u.Name, "role": u.Role} }
func (a *api) admin(r *http.Request) identity {
	u := a.user(r)
	if u.Role != "admin" {
		fail(403, "需要管理员权限")
	}
	return u
}
func (a *api) authRoutes(m *http.ServeMux) {
	m.HandleFunc("POST /api/register", func(w http.ResponseWriter, r *http.Request) {
		a.l.check(w, r)
		d := body[credentials](w, r)
		u := validUser(d.Username)
		checkPassword(d.Password, 10)
		hashed := passwordHash(d.Password)
		a.s.Write(r.Context(), func(q sessionDB) { q.exec("INSERT INTO users(username,password,role) VALUES(?,?,'user')", u, hashed) })
		write(w, 201, Bag{"message": "注册成功"})
	})
	m.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
		a.l.check(w, r)
		d := body[credentials](w, r)
		u := validUser(d.Username)
		checkPassword(d.Password, 1)
		row := a.s.Read(r.Context()).one("SELECT id,username,role,password FROM users WHERE lower(username)=lower(?)", u)
		hash := a.dummy
		if row != nil {
			hash = str(row["password"])
		}
		if !matches(d.Password, hash) || row == nil {
			fail(401, "账号或密码错误")
		}
		raw := base64.RawURLEncoding.EncodeToString(salt(32))
		checked := a.clock()
		a.s.Write(r.Context(), func(q sessionDB) {
			current := q.lock("SELECT password FROM users WHERE id=?", row["id"])
			if current == nil || str(current["password"]) != hash {
				fail(401, "账号或密码错误")
			}
			q.exec("DELETE FROM sessions WHERE expires_at<=?", now(checked))
			q.exec("INSERT INTO sessions(token_hash,user_id,expires_at) VALUES(?,?,?)", tokenHash(raw), row["id"], now(checked.Add(12*time.Hour)))
		})
		delete(row, "password")
		ok(w, Bag{"user": row, "access_token": raw})
	})
	m.HandleFunc("GET /api/me", func(w http.ResponseWriter, r *http.Request) { ok(w, a.user(r).public()) })
	m.HandleFunc("POST /api/logout", func(w http.ResponseWriter, r *http.Request) {
		u := a.user(r)
		a.s.Write(r.Context(), func(q sessionDB) { q.exec("DELETE FROM sessions WHERE token_hash=?", u.Token) })
		w.WriteHeader(204)
	})
	m.HandleFunc("PUT /api/me/password", func(w http.ResponseWriter, r *http.Request) {
		u := a.user(r)
		d := body[passwordChange](w, r)
		checkPassword(d.Old, 1)
		checkPassword(d.New, 10)
		if d.Old == d.New {
			fail(400, "新密码不能和原密码相同")
		}
		previous := str(a.s.Read(r.Context()).one("SELECT password FROM users WHERE id=?", u.ID)["password"])
		if !matches(d.Old, previous) {
			fail(400, "原密码错误")
		}
		replacement := passwordHash(d.New)
		a.s.Write(r.Context(), func(q sessionDB) {
			if q.exec("UPDATE users SET password=? WHERE id=? AND password=?", replacement, u.ID, previous) != 1 {
				fail(409, "密码已被更新，请重新登录")
			}
			q.exec("DELETE FROM sessions WHERE user_id=?", u.ID)
		})
		ok(w, Bag{"message": "密码已更新，请重新登录"})
	})
}
