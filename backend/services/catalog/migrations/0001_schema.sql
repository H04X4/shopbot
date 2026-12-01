CREATE TABLE categories (
    id    BIGSERIAL PRIMARY KEY,
    slug  TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    icon  TEXT NOT NULL DEFAULT '',
    sort  INT  NOT NULL DEFAULT 0
);

CREATE TABLE products (
    id          BIGSERIAL PRIMARY KEY,
    category_id BIGINT  NOT NULL REFERENCES categories (id),
    name        TEXT    NOT NULL,
    subtitle    TEXT    NOT NULL DEFAULT '',
    description TEXT    NOT NULL DEFAULT '',
    price       BIGINT  NOT NULL CHECK (price >= 0), -- kopecks
    old_price   BIGINT  NOT NULL DEFAULT 0,
    icon        TEXT    NOT NULL DEFAULT '', -- icon key for the Mini App when there is no image
    image_url   TEXT    NOT NULL DEFAULT '',
    gradient    TEXT[]  NOT NULL DEFAULT '{}',
    badge       TEXT    NOT NULL DEFAULT '',
    in_stock    BOOLEAN NOT NULL DEFAULT TRUE,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    sort        INT     NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX products_category_idx ON products (category_id) WHERE is_active;
