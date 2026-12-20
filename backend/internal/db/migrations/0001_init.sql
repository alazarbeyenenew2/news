-- Medicine Finder — full schema (all phases)

CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ---------------------------------------------------------------------------
-- Global settings (key/value, admin-editable)
-- ---------------------------------------------------------------------------
CREATE TABLE settings (
    key        text PRIMARY KEY,
    value      jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------------------
-- End users (people searching for medicine, via the user Mini App)
-- ---------------------------------------------------------------------------
CREATE TABLE app_users (
    id            uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    telegram_id   bigint UNIQUE NOT NULL,
    username      text,
    first_name    text,
    last_name     text,
    language_code text,
    photo_url     text,
    created_at    timestamptz NOT NULL DEFAULT now(),
    last_seen_at  timestamptz NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------------------
-- Admins (web panel, email + password)
-- ---------------------------------------------------------------------------
CREATE TABLE admins (
    id            uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    email         text UNIQUE NOT NULL,
    password_hash text NOT NULL,
    name          text,
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------------------
-- Pharmacies
-- ---------------------------------------------------------------------------
CREATE TYPE pharmacy_status AS ENUM ('pending', 'approved', 'rejected', 'suspended');

CREATE TABLE pharmacies (
    id                 uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_telegram_id  bigint NOT NULL,          -- pharmacy-bot account that owns it
    name               text NOT NULL,
    owner_name         text,
    phone              text,
    license_number     text,
    license_photo_url  text,
    storefront_photo_url text,
    location           geography(Point, 4326),
    address            text,
    opening_hours      jsonb,                    -- {"mon":{"open":"08:00","close":"20:00"}, ...}
    status             pharmacy_status NOT NULL DEFAULT 'pending',
    rejection_reason   text,
    -- Whether the pharmacy currently appears in user search. Driven by
    -- approval status AND subscription state (see subscriptions).
    is_listed          boolean NOT NULL DEFAULT false,
    flagged            boolean NOT NULL DEFAULT false, -- frequently-wrong-stock flag
    approved_at        timestamptz,
    approved_by        uuid REFERENCES admins(id),
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX pharmacies_location_gix ON pharmacies USING gist (location);
CREATE INDEX pharmacies_owner_idx    ON pharmacies (owner_telegram_id);
CREATE INDEX pharmacies_status_idx   ON pharmacies (status);

-- ---------------------------------------------------------------------------
-- Medicine catalog (brand + generic, Amharic + English)
-- ---------------------------------------------------------------------------
CREATE TABLE medicines (
    id             uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    generic_name   text NOT NULL,
    generic_name_am text,
    brand_name     text,
    brand_name_am  text,
    form           text,         -- tablet, capsule, syrup, injection, ...
    strength       text,         -- e.g. "500mg"
    -- Combined searchable text for trigram matching across languages/names.
    search_text    text GENERATED ALWAYS AS (
        lower(coalesce(generic_name,'') || ' ' || coalesce(generic_name_am,'') || ' ' ||
              coalesce(brand_name,'')   || ' ' || coalesce(brand_name_am,''))
    ) STORED,
    created_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX medicines_search_trgm ON medicines USING gin (search_text gin_trgm_ops);

-- ---------------------------------------------------------------------------
-- Products (a pharmacy's offering of a medicine)
-- ---------------------------------------------------------------------------
CREATE TABLE products (
    id           uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    pharmacy_id  uuid NOT NULL REFERENCES pharmacies(id) ON DELETE CASCADE,
    medicine_id  uuid REFERENCES medicines(id),
    custom_name  text,                 -- when not matched to the catalog
    price        numeric(12,2),
    currency     text NOT NULL DEFAULT 'ETB',
    photo_url    text,
    is_active    boolean NOT NULL DEFAULT true,  -- manual stock toggle by pharmacy
    auto_hidden  boolean NOT NULL DEFAULT false, -- hidden by verification flow
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CHECK (medicine_id IS NOT NULL OR custom_name IS NOT NULL)
);

CREATE UNIQUE INDEX products_unique_medicine
    ON products (pharmacy_id, medicine_id) WHERE medicine_id IS NOT NULL;
CREATE INDEX products_pharmacy_idx ON products (pharmacy_id);
CREATE INDEX products_medicine_idx ON products (medicine_id);

-- A product is visible in search when active, not auto-hidden, and its
-- pharmacy is listed. Convenience view for search queries.
CREATE VIEW visible_products AS
SELECT p.*
FROM products p
JOIN pharmacies ph ON ph.id = p.pharmacy_id
WHERE p.is_active AND NOT p.auto_hidden AND ph.is_listed;

-- ---------------------------------------------------------------------------
-- Stock verification (Section 6 of the plan)
-- ---------------------------------------------------------------------------
CREATE TYPE verification_status AS ENUM ('open', 'confirmed', 'out_of_stock', 'auto_hidden');

CREATE TABLE verifications (
    id            uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id    uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    status        verification_status NOT NULL DEFAULT 'open',
    report_count  int NOT NULL DEFAULT 0,   -- distinct reporters in this round
    opened_at     timestamptz NOT NULL DEFAULT now(),
    deadline_at   timestamptz NOT NULL,     -- auto-hide if unanswered by this time
    resolved_at   timestamptz
);
-- Only one open verification round per product at a time.
CREATE UNIQUE INDEX verifications_one_open
    ON verifications (product_id) WHERE status = 'open';

CREATE TABLE reports (
    id                   uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    verification_id      uuid NOT NULL REFERENCES verifications(id) ON DELETE CASCADE,
    product_id           uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    reporter_telegram_id bigint NOT NULL,
    created_at           timestamptz NOT NULL DEFAULT now()
);
-- One report per reporter per open verification round.
CREATE UNIQUE INDEX reports_unique_reporter
    ON reports (verification_id, reporter_telegram_id);

-- ---------------------------------------------------------------------------
-- Subscriptions & payments
-- ---------------------------------------------------------------------------
CREATE TYPE subscription_status AS ENUM ('trial', 'active', 'past_due', 'expired', 'canceled');

CREATE TABLE subscriptions (
    id                 uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    pharmacy_id        uuid NOT NULL UNIQUE REFERENCES pharmacies(id) ON DELETE CASCADE,
    status             subscription_status NOT NULL DEFAULT 'trial',
    trial_ends_at      timestamptz,
    current_period_end timestamptz,
    grace_until        timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now()
);

CREATE TYPE payment_status AS ENUM ('pending', 'success', 'failed');

CREATE TABLE payments (
    id           uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    pharmacy_id  uuid NOT NULL REFERENCES pharmacies(id) ON DELETE CASCADE,
    provider     text NOT NULL,            -- 'telebirr' | 'chapa'
    provider_ref text,
    amount       numeric(12,2) NOT NULL,
    currency     text NOT NULL DEFAULT 'ETB',
    status       payment_status NOT NULL DEFAULT 'pending',
    period_start timestamptz,
    period_end   timestamptz,
    receipt_url  text,
    paid_at      timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX payments_pharmacy_idx ON payments (pharmacy_id);

-- ---------------------------------------------------------------------------
-- Analytics: search logs
-- ---------------------------------------------------------------------------
CREATE TABLE search_logs (
    id                 uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    query_text         text NOT NULL,
    matched_medicine_id uuid REFERENCES medicines(id),
    telegram_id        bigint,
    lat                double precision,
    lng                double precision,
    results_count      int NOT NULL DEFAULT 0,
    created_at         timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX search_logs_created_idx ON search_logs (created_at);
CREATE INDEX search_logs_query_idx   ON search_logs (lower(query_text));
