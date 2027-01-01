package rental

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

type settingsInput struct {
	Name       string `json:"platform_name"`
	Copyright  string `json:"copyright"`
	Image      string `json:"bg_image"`
	Intro      string `json:"company_intro"`
	Enterprise string `json:"enterprise_desc"`
	Contact    string `json:"contact_info"`
}
type serverInput struct {
	Name        string          `json:"name"`
	CPU         string          `json:"cpu"`
	GPU         string          `json:"gpu"`
	Memory      string          `json:"memory"`
	Bandwidth   string          `json:"bandwidth"`
	Defense     string          `json:"defense"`
	Price       json.RawMessage `json:"price_monthly"`
	Stock       int64           `json:"stock"`
	Region      string          `json:"region"`
	Storage     string          `json:"storage"`
	GPUCount    *int64          `json:"gpu_count"`
	VRAM        *int64          `json:"vram_gb"`
	Description string          `json:"description"`
}

var decimal = regexp.MustCompile(`^[0-9]{1,8}(\.[0-9]{1,2})?$`)

func cents(raw json.RawMessage) int64 {
	v := string(raw)
	if strings.HasPrefix(v, "\"") {
		if json.Unmarshal(raw, &v) != nil {
			fail(422, "月租格式错误")
		}
	}
	if !decimal.MatchString(v) {
		fail(422, "月租最多八位整数和两位小数")
	}
	n, f, _ := strings.Cut(v, ".")
	j, _ := strconv.ParseInt(n, 10, 64)
	k, _ := strconv.ParseInt((f + "00")[:2], 10, 64)
	c := j*100 + k
	if c < 1 {
		fail(422, "月租必须大于零")
	}
	return c
}
func (d serverInput) args() []any {
	if d.Stock < 1 || d.Stock > 10000 {
		fail(422, "库存必须为 1–10000")
	}
	if d.GPUCount != nil && (*d.GPUCount < 1 || *d.GPUCount > 32) {
		fail(422, "GPU 卡数超出范围")
	}
	if d.VRAM != nil && (*d.VRAM < 1 || *d.VRAM > 2048) {
		fail(422, "显存超出范围")
	}
	gpu := text(d.GPU, 0, 100)
	if gpu == "" && (d.VRAM != nil || d.GPUCount != nil) {
		fail(422, "填写卡数或显存前，请先填写 GPU 型号")
	}
	return []any{text(d.Name, 1, 100), text(d.CPU, 1, 100), gpu, text(d.Memory, 1, 100), text(d.Bandwidth, 1, 100), text(d.Defense, 0, 50), cents(d.Price), d.Stock}
}
func (d serverInput) profile(q sessionDB, id any) {
	q.exec(`INSERT INTO server_profiles(server_id,region,storage,gpu_count,vram_gb,description)
 VALUES(?,?,?,?,?,?) ON CONFLICT(server_id) DO UPDATE SET region=excluded.region,storage=excluded.storage,
 gpu_count=excluded.gpu_count,vram_gb=excluded.vram_gb,description=excluded.description`,
		id, text(d.Region, 0, 60), text(d.Storage, 0, 100), d.GPUCount, d.VRAM, text(d.Description, 0, 1000))
}
func stockUsed(q sessionDB, id any) int64 {
	return integer(q.one("SELECT count(*) AS n FROM applications WHERE server_id=? AND status='Approved'", id)["n"])
}
func catalog(q sessionDB, all bool) []Bag {
	where := ""
	if !all {
		where = " WHERE s.active=1"
	}
	extra := ""
	if all {
		// Pending applications are demand, not reservations. Only administrators
		// see this aggregate; no customer or order details are exposed.
		extra = `,(SELECT count(*) FROM applications a WHERE a.server_id=s.id AND a.status='Approved') AS occupied,
		 (SELECT count(*) FROM applications a WHERE a.server_id=s.id AND a.status='Pending') AS pending_requests`
	}
	rows := q.all(`SELECT s.*,coalesce(p.region,'') AS region,coalesce(p.storage,'') AS storage,p.gpu_count,p.vram_gb,
 coalesce(p.description,'') AS description,s.stock-(SELECT count(*) FROM applications a
 WHERE a.server_id=s.id AND a.status='Approved') AS available` + extra + ` FROM servers s
 LEFT JOIN server_profiles p ON p.server_id=s.id` + where + " ORDER BY s.id DESC")
	for _, row := range rows {
		row["price_monthly"] = money(integer(row["price_cents"]))
	}
	return rows
}
func (a *api) catalogRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/settings", func(w http.ResponseWriter, r *http.Request) {
		ok(w, a.s.Read(r.Context()).one("SELECT * FROM settings WHERE id=1"))
	})
	m.HandleFunc("PUT /api/admin/settings", func(w http.ResponseWriter, r *http.Request) {
		a.admin(r)
		d := body[settingsInput](w, r)
		a.s.Write(r.Context(), func(q sessionDB) {
			q.exec(
				"UPDATE settings SET platform_name=?,copyright=?,bg_image=?,company_intro=?,enterprise_desc=?,contact_info=? WHERE id=1",
				text(d.Name, 1, 100), text(d.Copyright, 0, 255), text(d.Image, 0, 2048), text(d.Intro, 0, 4000), text(d.Enterprise, 0, 4000), text(d.Contact, 0, 1000))
		})
		ok(w, Bag{"message": "平台设置已更新"})
	})
	m.HandleFunc("GET /api/servers", func(w http.ResponseWriter, r *http.Request) { ok(w, catalog(a.s.Read(r.Context()), false)) })
	m.HandleFunc("GET /api/admin/servers", func(w http.ResponseWriter, r *http.Request) { a.admin(r); ok(w, catalog(a.s.Read(r.Context()), true)) })
	m.HandleFunc("POST /api/admin/servers", func(w http.ResponseWriter, r *http.Request) {
		a.admin(r)
		d := body[serverInput](w, r)
		var n any
		a.s.Write(r.Context(), func(q sessionDB) {
			n = q.one("INSERT INTO servers(name,cpu,gpu,memory,bandwidth,defense,price_cents,stock) VALUES(?,?,?,?,?,?,?,?) RETURNING id", d.args()...)["id"]
			d.profile(q, n)
		})
		write(w, 201, Bag{"id": n})
	})
	m.HandleFunc("PUT /api/admin/servers/{id}", func(w http.ResponseWriter, r *http.Request) {
		a.admin(r)
		n := id(r)
		d := body[serverInput](w, r)
		args := d.args()
		a.s.Write(r.Context(), func(q sessionDB) {
			if q.lock("SELECT id FROM servers WHERE id=?", n) == nil {
				fail(404, "节点不存在")
			}
			if d.Stock < stockUsed(q, n) {
				fail(409, "总库存不能低于已交付数量")
			}
			q.exec("UPDATE servers SET name=?,cpu=?,gpu=?,memory=?,bandwidth=?,defense=?,price_cents=?,stock=? WHERE id=?", append(args, n)...)
			d.profile(q, n)
		})
		ok(w, Bag{"message": "节点已更新"})
	})
	m.HandleFunc("PUT /api/admin/servers/{id}/availability", func(w http.ResponseWriter, r *http.Request) {
		a.admin(r)
		n := id(r)
		var active int
		if choice(r.URL.Query().Get("active"), "true", "false") == "true" {
			active = 1
		}
		a.s.Write(r.Context(), func(q sessionDB) {
			if q.exec("UPDATE servers SET active=? WHERE id=?", active, n) == 0 {
				fail(404, "节点不存在")
			}
		})
		ok(w, Bag{"message": "节点状态已更新"})
	})
}
