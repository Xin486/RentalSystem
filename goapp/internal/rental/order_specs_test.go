package rental

import (
	"context"
	"fmt"
	"reflect"
	"testing"
)

func checkOrderHardware(t *testing.T, s *Store, c requester, admin string) {
	t.Helper()
	owner := addUser(t, c, "snapshot-owner")
	other := addUser(t, c, "snapshot-other")
	server := Bag{"name": "原训练节点", "cpu": "32 核 EPYC", "gpu": "A100", "gpu_count": 2, "vram_gb": 80, "memory": "256 GB", "storage": "2 TB NVMe", "bandwidth": "25 GbE", "region": "南京", "description": "不应进入工单快照", "price_monthly": "6200", "stock": 1}
	product := int(check(t, c.call("POST", "/api/admin/servers", admin, server), 201)["id"].(float64))
	first := submitOrder(t, c, owner, product)
	legacy := submitOrder(t, c, other, product)
	s.Write(context.Background(), func(q sessionDB) { q.exec("DELETE FROM application_specs WHERE application_id=?", legacy) })
	check(t, c.call("POST", fmt.Sprintf("/api/me/applications/%d/cancel", first), owner, nil), 200)
	server["name"] = "新训练节点"
	server["cpu"] = "64 核 EPYC"
	server["gpu"] = "H100"
	server["gpu_count"] = 4
	server["vram_gb"] = 96
	server["memory"] = "512 GB"
	server["storage"] = "4 TB NVMe"
	server["bandwidth"] = "100 GbE"
	server["region"] = "苏州"
	server["price_monthly"] = "9999"
	productPath := fmt.Sprintf("/api/admin/servers/%d", product)
	check(t, c.call("PUT", productPath, admin, server), 200)
	second := submitOrder(t, c, owner, product)
	check(t, c.call("PUT", productPath+"/availability?active=false", admin, nil), 200)
	me := array(t, c.call("GET", "/api/me/applications", owner, nil))
	a := entryByID(t, me, first)
	want := map[string]any{"cpu": "32 核 EPYC", "gpu": "A100", "gpu_count": float64(2), "vram_gb": float64(80), "memory": "256 GB", "storage": "2 TB NVMe", "bandwidth": "25 GbE", "region": "南京"}
	if a["server_name"] != "原训练节点" || a["quoted_total"] != "12400.00" || !reflect.DeepEqual(a["hardware_snapshot"], want) {
		t.Fatal(a)
	}
	b := entryByID(t, me, second)
	if got, ok := b["hardware_snapshot"].(map[string]any); !ok || got["gpu"] != "H100" || got["region"] != "苏州" || b["quoted_total"] != "19998.00" {
		t.Fatal(b)
	}
	for _, modes := range []struct{ path, token string }{{"/api/me/applications", other}, {"/api/admin/applications", admin}} {
		list := array(t, c.call("GET", modes.path, modes.token, nil))
		if _, exists := entryByID(t, list, legacy)["hardware_snapshot"]; exists {
			t.Fatal("invented legacy configuration")
		}
		if modes.token == other && len(list) != 1 {
			t.Fatal("order ownership not enforced")
		}
	}
	// CPU-only catalogs may not have optional storage/GPU fields.
	cpu := Bag{"name": "纯CPU", "cpu": "16 核", "memory": "64 GB", "bandwidth": "1GbE", "price_monthly": "700", "stock": 1}
	id := int(check(t, c.call("POST", "/api/admin/servers", admin, cpu), 201)["id"].(float64))
	cpuOrder := submitOrder(t, c, owner, id)
	got := entryByID(t, array(t, c.call("GET", "/api/me/applications", owner, nil)), cpuOrder)["hardware_snapshot"]
	if !reflect.DeepEqual(got, map[string]any{"cpu": "16 核", "memory": "64 GB", "bandwidth": "1GbE"}) {
		t.Fatal(got)
	}
}
