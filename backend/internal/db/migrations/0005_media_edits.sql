-- Uploaded media + limited post editing.

-- How many times an item may be edited before the owner must delete and repost.
ALTER TABLE items ADD COLUMN IF NOT EXISTS edit_count int NOT NULL DEFAULT 0;

-- Multiple gallery photos per shop, so users can recognise the storefront and
-- its location (the logo stays on shops.logo_url).
CREATE TABLE IF NOT EXISTS shop_photos (
    id         uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    shop_id    uuid NOT NULL REFERENCES shops(id) ON DELETE CASCADE,
    url        text NOT NULL,
    sort       int NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS shop_photos_shop_idx ON shop_photos(shop_id);
