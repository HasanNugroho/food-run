CREATE TYPE asset_type AS ENUM ('image', 'video');

CREATE TABLE IF NOT EXISTS assets (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    -- owner: exactly one of place_id or checkin_id must be set
    place_id      UUID        REFERENCES places(id)   ON DELETE CASCADE,
    checkin_id    UUID        REFERENCES checkins(id) ON DELETE CASCADE,
    uploaded_by   UUID        NOT NULL REFERENCES users(id),
    type          asset_type  NOT NULL,
    -- storage
    r2_key        TEXT        NOT NULL UNIQUE,
    bucket        TEXT        NOT NULL,
    is_public     BOOLEAN     NOT NULL DEFAULT FALSE,
    public_url    TEXT,
    -- file metadata
    mime_type     VARCHAR(100) NOT NULL,
    size_bytes    INT         NOT NULL,
    file_name     TEXT        NOT NULL,
    -- image-specific
    width         INT,
    height        INT,
    -- video-specific
    duration_s    INT,
    -- ordering
    is_primary    BOOLEAN     NOT NULL DEFAULT FALSE,
    sort_order    INT         NOT NULL DEFAULT 0,
    -- timestamps
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ
);

-- Exactly one of place_id or checkin_id must be set
ALTER TABLE assets ADD CONSTRAINT chk_asset_single_owner
    CHECK (
        (place_id IS NOT NULL AND checkin_id IS NULL) OR
        (place_id IS NULL   AND checkin_id IS NOT NULL)
    );

-- is_public = true requires public_url to be populated
ALTER TABLE assets ADD CONSTRAINT chk_public_url
    CHECK (is_public = FALSE OR public_url IS NOT NULL);

CREATE INDEX IF NOT EXISTS idx_assets_place_id    ON assets(place_id)    WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_assets_checkin_id  ON assets(checkin_id)  WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_assets_uploaded_by ON assets(uploaded_by) WHERE deleted_at IS NULL;
