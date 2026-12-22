CREATE UNIQUE INDEX IF NOT EXISTS idx_payments_order_idempotent
    ON payments(order_id) WHERE order_id <> '';

CREATE TABLE IF NOT EXISTS payment_refunds (
    payment_id TEXT NOT NULL REFERENCES payments(id),
    idempotency_key TEXT NOT NULL,
    amount_cents BIGINT NOT NULL CHECK (amount_cents > 0),
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (payment_id, idempotency_key)
);
