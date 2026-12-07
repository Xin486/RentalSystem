package rental

// Hardware fields are copied while the application holds the same server lock as catalog edits.
func snapshotHardware(q sessionDB, application any, server int64) {
	q.exec(`INSERT INTO application_specs(application_id,cpu,gpu,memory,bandwidth,region,storage,gpu_count,vram_gb)
SELECT ?,s.cpu,s.gpu,s.memory,s.bandwidth,COALESCE(p.region,''),COALESCE(p.storage,''),p.gpu_count,p.vram_gb
FROM servers s LEFT JOIN server_profiles p ON p.server_id=s.id WHERE s.id=?`, application, server)
}

const hardwareColumns = `h.application_id AS h_id,h.cpu AS h_cpu,h.gpu AS h_gpu,
  h.memory AS h_memory,h.bandwidth AS h_bandwidth,h.region AS h_region,h.storage AS h_storage,
  h.gpu_count AS h_gpu_count,h.vram_gb AS h_vram_gb`

func exposeHardware(row Bag) {
	available := row["h_id"] != nil
	delete(row, "h_id")
	values := Bag{}
	for _, key := range []string{"cpu", "gpu", "memory", "bandwidth", "region", "storage", "gpu_count", "vram_gb"} {
		v := row["h_"+key]
		delete(row, "h_"+key)
		if available && v != nil && v != "" {
			values[key] = v
		}
	}
	if available {
		row["hardware_snapshot"] = values
	}
}
