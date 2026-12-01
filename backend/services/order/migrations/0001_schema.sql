CREATE TABLE orders (
    id                   BIGSERIAL PRIMARY KEY,
    code                 TEXT   NOT NULL UNIQUE,
    customer_id          BIGINT NOT NULL,
    customer_username    TEXT   NOT NULL DEFAULT '',
    customer_first_name  TEXT   NOT NULL DEFAULT '',
    customer_last_name   TEXT   NOT NULL DEFAULT '',
    customer_language    TEXT   NOT NULL DEFAULT '',
    total                BIGINT NOT NULL CHECK (total >= 0), -- kopecks
    currency             TEXT   NOT NULL DEFAULT 'RUB',
    status               TEXT   NOT NULL,
    comment              TEXT   NOT NULL DEFAULT '',
    requisites           TEXT   NOT NULL DEFAULT '',
    payment_deadline     TIMESTAMPTZ,
    receipt_file_id      TEXT   NOT NULL DEFAULT '',
    receipt_file_name    TEXT   NOT NULL DEFAULT '',
    receipt_submitted_at TIMESTAMPTZ,
    cancel_reason        TEXT   NOT NULL DEFAULT '',
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX orders_customer_idx ON orders (customer_id, created_at DESC);
CREATE INDEX orders_payment_deadline_idx ON orders (payment_deadline) WHERE status = 'awaiting_payment';

CREATE TABLE order_items (
    order_id   BIGINT NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    position   INT    NOT NULL,
    product_id BIGINT NOT NULL,
    name       TEXT   NOT NULL,
    icon       TEXT   NOT NULL DEFAULT '',
    image_url  TEXT   NOT NULL DEFAULT '',
    gradient   TEXT[] NOT NULL DEFAULT '{}',
    price      BIGINT NOT NULL,
    quantity   INT    NOT NULL CHECK (quantity > 0),
    subtotal   BIGINT NOT NULL,
    PRIMARY KEY (order_id, position)
);

CREATE TABLE order_status_history (
    id         BIGSERIAL PRIMARY KEY,
    order_id   BIGINT NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    status     TEXT   NOT NULL,
    actor      TEXT   NOT NULL,
    note       TEXT   NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX order_status_history_order_idx ON order_status_history (order_id, id);

-- Transactional outbox: events are written in the same transaction as the
-- state change and relayed to NATS JetStream by a background worker.
CREATE TABLE outbox (
    id           BIGSERIAL PRIMARY KEY,
    event_id     UUID  NOT NULL UNIQUE,
    subject      TEXT  NOT NULL,
    payload      JSONB NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ,
    attempts     INT  NOT NULL DEFAULT 0,
    last_error   TEXT NOT NULL DEFAULT ''
);

CREATE INDEX outbox_unpublished_idx ON outbox (id) WHERE published_at IS NULL;
