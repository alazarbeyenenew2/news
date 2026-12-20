-- Clothing Rental Platform — schema

CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Admin-editable key/value settings.
CREATE TABLE settings (
    key        text PRIMARY KEY,
    value      jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- Customers (people renting clothes, via the Mini App).
CREATE TABLE app_users (
    id            uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    telegram_id   bigint UNIQUE NOT NULL,
    username      text,
    first_name    text,
    last_name     text,
    language_code text,
    photo_url     text,
    phone         text,
    created_at    timestamptz NOT NULL DEFAULT now(),
    last_seen_at  timestamptz NOT NULL DEFAULT now()
);

-- Platform admins (web panel).
CREATE TABLE admins (
    id            uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    email         text UNIQUE NOT NULL,
    password_hash text NOT NULL,
    name          text,
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- Shops / renters.
CREATE TYPE shop_status AS ENUM ('pending', 'approved', 'rejected', 'suspended');

CREATE TABLE shops (
    id                  uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_telegram_id   bigint NOT NULL,
    name                text NOT NULL,
    owner_name          text,
    phone               text,
    location            geography(Point, 4326),
    address             text,
    logo_url            text,
    banner_url          text,
    rating              numeric(3,2) NOT NULL DEFAULT 0,
    rating_count        int NOT NULL DEFAULT 0,
    status              shop_status NOT NULL DEFAULT 'pending',
    verified            boolean NOT NULL DEFAULT false,
    commission_rate     numeric(5,2),
    -- Optional email/password login for seeded/test shops (renters normally
    -- authenticate through Telegram).
    login_email         text,
    login_password_hash text,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX shops_location_gix ON shops USING gist (location);
CREATE INDEX shops_owner_idx    ON shops (owner_telegram_id);
CREATE INDEX shops_status_idx   ON shops (status);
CREATE UNIQUE INDEX shops_login_email_uidx
    ON shops (lower(login_email)) WHERE login_email IS NOT NULL;

-- Clothing categories (admin-managed).
CREATE TABLE categories (
    id         uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    name       text NOT NULL,
    name_am    text,
    slug       text UNIQUE NOT NULL,
    icon       text,
    sort       int NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Rentable items.
CREATE TYPE item_status AS ENUM
    ('available', 'reserved', 'rented', 'cleaning', 'repair', 'hidden');

CREATE TABLE items (
    id            uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    shop_id       uuid NOT NULL REFERENCES shops(id) ON DELETE CASCADE,
    category_id   uuid REFERENCES categories(id),
    name          text NOT NULL,
    name_am       text,
    description   text,
    occasion      text,
    color         text,
    fabric        text,
    condition     text,
    size          text,
    measurements  jsonb,                      -- {"chest":..,"waist":..,"hips":..,"length":..}
    price_per_day numeric(12,2),
    deposit       numeric(12,2),
    currency      text NOT NULL DEFAULT 'ETB',
    status        item_status NOT NULL DEFAULT 'available',
    rating        numeric(3,2) NOT NULL DEFAULT 0,
    rating_count  int NOT NULL DEFAULT 0,
    rent_count    int NOT NULL DEFAULT 0,
    featured      boolean NOT NULL DEFAULT false,
    search_text   text GENERATED ALWAYS AS (
        lower(coalesce(name,'') || ' ' || coalesce(name_am,'') || ' ' ||
              coalesce(occasion,'') || ' ' || coalesce(color,'') || ' ' || coalesce(fabric,''))
    ) STORED,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX items_shop_idx     ON items (shop_id);
CREATE INDEX items_category_idx ON items (category_id);
CREATE INDEX items_status_idx   ON items (status);
CREATE INDEX items_search_trgm  ON items USING gin (search_text gin_trgm_ops);

CREATE TABLE item_photos (
    id      uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    item_id uuid NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    url     text NOT NULL,
    sort    int NOT NULL DEFAULT 0
);
CREATE INDEX item_photos_item_idx ON item_photos (item_id);

-- Wishlist (customer ⇆ item).
CREATE TABLE wishlists (
    user_id    uuid NOT NULL REFERENCES app_users(id) ON DELETE CASCADE,
    item_id    uuid NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, item_id)
);

-- Reviews for items (and their shops).
CREATE TABLE reviews (
    id          uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    item_id     uuid REFERENCES items(id) ON DELETE CASCADE,
    shop_id     uuid REFERENCES shops(id) ON DELETE CASCADE,
    user_id     uuid REFERENCES app_users(id) ON DELETE SET NULL,
    author_name text,
    rating      int NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment     text,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX reviews_item_idx ON reviews (item_id);

-- Bookings (schema in place for Phase 1 continuation).
CREATE TYPE booking_status AS ENUM
    ('pending', 'confirmed', 'picked_up', 'returned', 'cancelled');

CREATE TABLE bookings (
    id          uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    item_id     uuid NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    shop_id     uuid NOT NULL REFERENCES shops(id) ON DELETE CASCADE,
    user_id     uuid NOT NULL REFERENCES app_users(id) ON DELETE CASCADE,
    start_date  date NOT NULL,
    end_date    date NOT NULL,
    rental_fee  numeric(12,2),
    deposit     numeric(12,2),
    service_fee numeric(12,2),
    status      booking_status NOT NULL DEFAULT 'pending',
    created_at  timestamptz NOT NULL DEFAULT now(),
    CHECK (end_date >= start_date)
);
CREATE INDEX bookings_item_idx ON bookings (item_id);
CREATE INDEX bookings_user_idx ON bookings (user_id);

-- Home banners (seasonal campaigns).
CREATE TABLE banners (
    id        uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    title     text,
    image_url text NOT NULL,
    link      text,
    active    boolean NOT NULL DEFAULT true,
    sort      int NOT NULL DEFAULT 0
);
