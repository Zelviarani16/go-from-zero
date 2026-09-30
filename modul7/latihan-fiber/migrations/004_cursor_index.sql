-- Urutan column dan arah index HARUS sama dengan ORDER BY pada query.
CREATE INDEX IF NOT EXISTS users_created_at_id_desc_idx
    ON users (created_at DESC, id DESC);