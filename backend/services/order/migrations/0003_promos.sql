-- Promo codes and their use in orders.
CREATE TABLE promos (
    id               BIGSERIAL PRIMARY KEY,
    code             TEXT    NOT NULL UNIQUE, -- upper case
    title            TEXT    NOT NULL DEFAULT '',
    kind             TEXT    NOT NULL CHECK (kind IN ('percent', 'fixed')),
    value            BIGINT  NOT NULL,           -- percent or kopecks
    max_discount     BIGINT  NOT NULL DEFAULT 0, -- kopecks, 0 = no cap
    min_order        BIGINT  NOT NULL DEFAULT 0, -- kopecks
    first_order_only BOOLEAN NOT NULL DEFAULT FALSE,
    max_uses         INT     NOT NULL DEFAULT 0, -- 0 = unlimited
    per_customer     INT     NOT NULL DEFAULT 1, -- 0 = unlimited
    starts_at        TIMESTAMPTZ,
    expires_at       TIMESTAMPTZ,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    show_in_shop     BOOLEAN NOT NULL DEFAULT FALSE,
    batch            TEXT    NOT NULL DEFAULT '', -- codes generated together
    created_by       BIGINT  NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX promos_batch_idx ON promos (batch) WHERE batch <> '';

-- One row per order placed with a promo; released when the order is
-- cancelled or not paid in time, so the code can be used again.
CREATE TABLE promo_redemptions (
    order_id    BIGINT PRIMARY KEY REFERENCES orders (id) ON DELETE CASCADE,
    promo_id    BIGINT NOT NULL REFERENCES promos (id),
    customer_id BIGINT NOT NULL,
    discount    BIGINT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    released_at TIMESTAMPTZ
);
CREATE INDEX promo_redemptions_promo_idx ON promo_redemptions (promo_id) WHERE released_at IS NULL;
CREATE INDEX promo_redemptions_customer_idx ON promo_redemptions (customer_id, promo_id) WHERE released_at IS NULL;

ALTER TABLE orders ADD COLUMN subtotal   BIGINT NOT NULL DEFAULT 0;
ALTER TABLE orders ADD COLUMN discount   BIGINT NOT NULL DEFAULT 0;
ALTER TABLE orders ADD COLUMN promo_code TEXT   NOT NULL DEFAULT '';
UPDATE orders SET subtotal = total;
