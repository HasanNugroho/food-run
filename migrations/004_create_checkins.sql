CREATE TABLE IF NOT EXISTS checkins (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users(id)  ON DELETE CASCADE,
    place_id   UUID        NOT NULL REFERENCES places(id) ON DELETE CASCADE,
    rating     SMALLINT    CHECK (rating BETWEEN 1 AND 5),
    review     TEXT,
    points     INT         NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_checkins_user_id  ON checkins(user_id)  WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_checkins_place_id ON checkins(place_id) WHERE deleted_at IS NULL;
