-- Delivery data customers fill in their profile before the first order.
CREATE TABLE customer_profiles (
    customer_id BIGINT PRIMARY KEY,
    full_name   TEXT NOT NULL DEFAULT '',
    phone       TEXT NOT NULL DEFAULT '', -- +79991234567
    city        TEXT NOT NULL DEFAULT '',
    address     TEXT NOT NULL DEFAULT '', -- street and house
    apartment   TEXT NOT NULL DEFAULT '',
    postcode    TEXT NOT NULL DEFAULT '',
    comment     TEXT NOT NULL DEFAULT '', -- for the courier
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Every order keeps a copy of the delivery data it was placed with.
ALTER TABLE orders ADD COLUMN delivery JSONB;
