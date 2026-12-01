-- Runtime settings editable from the admin panel (e.g. payment time).
CREATE TABLE settings (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX orders_created_idx ON orders (created_at DESC);
