CREATE TYPE place_category AS ENUM (
    'warteg', 'warung_makan', 'pkl', 'cafe', 'restoran',
    'fast_food', 'food_court', 'bakery', 'minuman', 'jajanan'
);

CREATE TABLE IF NOT EXISTS places (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name           VARCHAR(255) NOT NULL,
    slug           VARCHAR(255) UNIQUE NOT NULL,
    category       place_category NOT NULL,
    description    TEXT,
    address        TEXT        NOT NULL,
    city           VARCHAR(100) NOT NULL,
    province       VARCHAR(100),
    lat            DECIMAL(10, 8) NOT NULL,
    lng            DECIMAL(11, 8) NOT NULL,
    avg_rating     DECIMAL(3, 2) NOT NULL DEFAULT 0.00,
    total_checkins INT         NOT NULL DEFAULT 0,
    is_verified    BOOLEAN     NOT NULL DEFAULT FALSE,
    created_by     UUID        REFERENCES users(id) ON DELETE SET NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_places_slug     ON places(slug)     WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_places_city     ON places(city)     WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_places_category ON places(category) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_places_location ON places(lat, lng) WHERE deleted_at IS NULL;
