CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY, username TEXT NOT NULL COLLATE NOCASE UNIQUE,
    password TEXT NOT NULL, role TEXT NOT NULL CHECK(role IN ('admin','user'))
);
CREATE TABLE IF NOT EXISTS sessions (
    token_hash TEXT PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id),
    expires_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS sessions_expiry ON sessions(expires_at);
CREATE INDEX IF NOT EXISTS sessions_user ON sessions(user_id);
CREATE TABLE IF NOT EXISTS settings (
    id INTEGER PRIMARY KEY CHECK(id=1), platform_name TEXT NOT NULL,
    copyright TEXT NOT NULL DEFAULT '', bg_image TEXT NOT NULL DEFAULT '',
    company_intro TEXT NOT NULL DEFAULT '', enterprise_desc TEXT NOT NULL DEFAULT '',
    contact_info TEXT NOT NULL DEFAULT ''
);
INSERT INTO settings(id,platform_name) VALUES(1,'算力租赁管理平台') ON CONFLICT(id) DO NOTHING;
CREATE TABLE IF NOT EXISTS servers (
    id INTEGER PRIMARY KEY, name TEXT NOT NULL, cpu TEXT NOT NULL, gpu TEXT NOT NULL,
    memory TEXT NOT NULL, bandwidth TEXT NOT NULL, defense TEXT NOT NULL,
    price_cents INTEGER NOT NULL CHECK(price_cents>0),
    stock INTEGER NOT NULL CHECK(stock>0), active INTEGER NOT NULL DEFAULT 1 CHECK(active IN (0,1))
);
CREATE TABLE IF NOT EXISTS applications (
    id INTEGER PRIMARY KEY, server_id INTEGER NOT NULL REFERENCES servers(id),
    user_id INTEGER NOT NULL REFERENCES users(id), server_name TEXT NOT NULL,
    price_cents INTEGER NOT NULL CHECK(price_cents>0), customer_name TEXT NOT NULL,
    contact TEXT NOT NULL, usage_desc TEXT NOT NULL, duration_months INTEGER NOT NULL CHECK(duration_months BETWEEN 1 AND 36),
    status TEXT NOT NULL DEFAULT 'Pending' CHECK(status IN ('Pending','Approved','Rejected','Cancelled','Completed')),
    assigned_info TEXT NOT NULL DEFAULT '', reason TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL, decided_at TEXT, completed_at TEXT
);
CREATE INDEX IF NOT EXISTS apps_server_status ON applications(server_id,status);
CREATE INDEX IF NOT EXISTS apps_user ON applications(user_id,id DESC);
CREATE INDEX IF NOT EXISTS apps_status ON applications(status,id DESC);
CREATE TABLE IF NOT EXISTS audit_events (
    id INTEGER PRIMARY KEY, application_id INTEGER NOT NULL REFERENCES applications(id),
    actor_id INTEGER NOT NULL REFERENCES users(id), from_status TEXT NOT NULL,
    to_status TEXT NOT NULL, created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS audit_application ON audit_events(application_id,id);

-- Additive 1.2 catalog metadata; legacy server rows remain valid without a profile.
CREATE TABLE IF NOT EXISTS server_profiles (
    server_id INTEGER PRIMARY KEY REFERENCES servers(id) ON DELETE CASCADE,
    region TEXT NOT NULL DEFAULT '', storage TEXT NOT NULL DEFAULT '',
    gpu_count INTEGER CHECK(gpu_count BETWEEN 1 AND 32),
    vram_gb INTEGER CHECK(vram_gb BETWEEN 1 AND 2048),
    description TEXT NOT NULL DEFAULT ''
);

-- A renewal extends the existing application; it never allocates another node.
CREATE TABLE IF NOT EXISTS renewals (
    id INTEGER PRIMARY KEY,
    application_id INTEGER NOT NULL REFERENCES applications(id),
    months INTEGER NOT NULL CHECK(months BETWEEN 1 AND 12),
    price_cents INTEGER NOT NULL CHECK(price_cents>0),
    base_expires_at TEXT NOT NULL,
    new_expires_at TEXT,
    status TEXT NOT NULL DEFAULT 'Pending' CHECK(status IN ('Pending','Approved','Rejected','Cancelled')),
    note TEXT NOT NULL DEFAULT '',
    reason TEXT NOT NULL DEFAULT '',
    requested_at TEXT NOT NULL,
    decided_at TEXT,
    decided_by INTEGER REFERENCES users(id)
);
CREATE UNIQUE INDEX IF NOT EXISTS one_pending_per_application ON renewals(application_id) WHERE status='Pending';
CREATE INDEX IF NOT EXISTS renewal_history ON renewals(application_id,status,id DESC);
CREATE INDEX IF NOT EXISTS renewal_queue ON renewals(status,id DESC);

-- Per-customer acknowledgements for projected notices; no new business events or backfill.
CREATE TABLE IF NOT EXISTS notice_reads (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    source TEXT NOT NULL CHECK(source IN ('order','renewal')),
    event_id INTEGER NOT NULL,
    read_at TEXT NOT NULL,
    PRIMARY KEY(user_id,source,event_id)
);

-- Order-time configuration. Existing/imported applications deliberately have no snapshot.
CREATE TABLE IF NOT EXISTS application_specs (
    application_id INTEGER PRIMARY KEY REFERENCES applications(id) ON DELETE CASCADE,
    cpu TEXT NOT NULL, gpu TEXT NOT NULL, memory TEXT NOT NULL, bandwidth TEXT NOT NULL,
    region TEXT NOT NULL, storage TEXT NOT NULL, gpu_count INTEGER, vram_gb INTEGER
);
