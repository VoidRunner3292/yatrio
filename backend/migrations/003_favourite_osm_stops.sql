-- Persistent user-scoped OSM favourite bus stops

CREATE TABLE IF NOT EXISTS favourite_osm_stops (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    osm_id BIGINT NOT NULL,
    osm_type TEXT NOT NULL DEFAULT 'node',
    stop_name TEXT NOT NULL,
    stop_category TEXT NOT NULL DEFAULT 'bus_stop',
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    tags JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_favourite_osm_stops_user
    ON favourite_osm_stops(user_id, created_at DESC);

CREATE UNIQUE INDEX IF NOT EXISTS idx_favourite_osm_stops_unique
    ON favourite_osm_stops(user_id, osm_type, osm_id);
