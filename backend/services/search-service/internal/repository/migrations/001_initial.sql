CREATE TABLE IF NOT EXISTS search_index_snapshot (
    id SMALLINT PRIMARY KEY CHECK (id = 1),
    products JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
