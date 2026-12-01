-- Photo gallery, characteristics and import source.
ALTER TABLE products ADD COLUMN images TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE products ADD COLUMN specs  JSONB  NOT NULL DEFAULT '[]';
ALTER TABLE products ADD COLUMN brand  TEXT   NOT NULL DEFAULT '';
ALTER TABLE products ADD COLUMN source TEXT   NOT NULL DEFAULT '';

UPDATE products SET images = ARRAY[image_url] WHERE image_url <> '';

-- An imported product can be added only once.
CREATE UNIQUE INDEX products_source_idx ON products (source) WHERE source <> '';
